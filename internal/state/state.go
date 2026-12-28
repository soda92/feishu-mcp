// Package state persists the local Feishu mention inbox in SQLite.
package state

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type Mention struct {
	MessageID      string `json:"message_id"`
	ChatID         string `json:"chat_id"`
	ThreadID       string `json:"thread_id"`
	RootID         string `json:"root_id"`
	SenderOpenID   string `json:"sender_open_id"`
	SenderName     string `json:"sender_name"`
	CreateTime     string `json:"create_time"`
	CreateTimeMs   int64  `json:"create_time_ms"`
	TextPreview    string `json:"text_preview"`
	TextMD         string `json:"text"`
	RawJSON        string `json:"-"`
	FetchedAt      string `json:"fetched_at"`
	ReadAt         string `json:"read_at,omitempty"`
	RepliedAt      string `json:"replied_at,omitempty"`
	Status         string `json:"status"`
	ReplyMessageID string `json:"reply_message_id,omitempty"`
	Note           string `json:"note,omitempty"`
	UpdatedAt      string `json:"updated_at"`
}

type Cursor struct {
	Key             string `json:"key"`
	CursorTime      string `json:"cursor_time"`
	CursorMessageID string `json:"cursor_message_id"`
	UpdatedAt       string `json:"updated_at"`
}

type Store struct {
	DB   *sql.DB
	Path string
}

const schema = `
CREATE TABLE IF NOT EXISTS feishu_mentions (
  message_id TEXT PRIMARY KEY,
  chat_id TEXT NOT NULL,
  thread_id TEXT NOT NULL DEFAULT '',
  root_id TEXT NOT NULL DEFAULT '',
  sender_open_id TEXT NOT NULL DEFAULT '',
  sender_name TEXT NOT NULL DEFAULT '',
  create_time TEXT NOT NULL DEFAULT '',
  create_time_ms INTEGER NOT NULL DEFAULT 0,
  text_preview TEXT NOT NULL DEFAULT '',
  text_md TEXT NOT NULL DEFAULT '',
  raw_json TEXT NOT NULL DEFAULT '',
  fetched_at TEXT NOT NULL,
  read_at TEXT NOT NULL DEFAULT '',
  replied_at TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'unread',
  reply_message_id TEXT NOT NULL DEFAULT '',
  note TEXT NOT NULL DEFAULT '',
  updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_feishu_mentions_status_time
  ON feishu_mentions(status, create_time_ms);
CREATE INDEX IF NOT EXISTS idx_feishu_mentions_chat_status
  ON feishu_mentions(chat_id, status);
CREATE TABLE IF NOT EXISTS feishu_cursors (
  key TEXT PRIMARY KEY,
  cursor_time TEXT NOT NULL DEFAULT '',
  cursor_message_id TEXT NOT NULL DEFAULT '',
  updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS feishu_outbound_actions (
  idempotency_key TEXT PRIMARY KEY,
  action TEXT NOT NULL,
  target_message_id TEXT NOT NULL DEFAULT '',
  result_message_id TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);
`

func Open(path string) (*Store, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("state db path 不能为空")
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("创建状态目录失败: %w", err)
	}
	dsn := path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开状态库失败: %w", err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("初始化状态库失败: %w", err)
	}
	_ = os.Chmod(path, 0o600)
	return &Store{DB: db, Path: path}, nil
}

func (s *Store) Close() error {
	if s == nil || s.DB == nil {
		return nil
	}
	return s.DB.Close()
}

func (s *Store) UpsertMentions(items []Mention, fetchedAt time.Time) (int, int, error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return 0, 0, err
	}
	defer func() { _ = tx.Rollback() }()
	now := fetchedAt.UTC().Format(time.RFC3339)
	inserted, updated := 0, 0
	for _, it := range items {
		res, err := tx.Exec(`INSERT OR IGNORE INTO feishu_mentions
			(message_id, chat_id, thread_id, root_id, sender_open_id, sender_name, create_time,
			 create_time_ms, text_preview, text_md, raw_json, fetched_at, status, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'unread', ?)`,
			it.MessageID, it.ChatID, it.ThreadID, it.RootID, it.SenderOpenID, it.SenderName,
			it.CreateTime, it.CreateTimeMs, it.TextPreview, it.TextMD, it.RawJSON, now, now)
		if err != nil {
			return 0, 0, err
		}
		n, _ := res.RowsAffected()
		if n > 0 {
			inserted++
			continue
		}
		if _, err := tx.Exec(`UPDATE feishu_mentions SET
			chat_id=?, thread_id=?, root_id=?, sender_open_id=?, sender_name=?,
			create_time=?, create_time_ms=?, text_preview=?, text_md=?, raw_json=?, updated_at=?
			WHERE message_id=?`,
			it.ChatID, it.ThreadID, it.RootID, it.SenderOpenID, it.SenderName,
			it.CreateTime, it.CreateTimeMs, it.TextPreview, it.TextMD, it.RawJSON, now, it.MessageID); err != nil {
			return 0, 0, err
		}
		updated++
	}
	if err := tx.Commit(); err != nil {
		return 0, 0, err
	}
	return inserted, updated, nil
}

type ListFilter struct {
	ChatID     string
	Status     string
	UnreadOnly bool
	Limit      int
	OrderAsc   bool
}

func scanMention(scanner interface{ Scan(...any) error }) (Mention, error) {
	var m Mention
	err := scanner.Scan(
		&m.MessageID, &m.ChatID, &m.ThreadID, &m.RootID, &m.SenderOpenID, &m.SenderName,
		&m.CreateTime, &m.CreateTimeMs, &m.TextPreview, &m.TextMD, &m.RawJSON, &m.FetchedAt,
		&m.ReadAt, &m.RepliedAt, &m.Status, &m.ReplyMessageID, &m.Note, &m.UpdatedAt,
	)
	return m, err
}

const mentionColumns = `message_id, chat_id, thread_id, root_id, sender_open_id, sender_name,
	create_time, create_time_ms, text_preview, text_md, raw_json, fetched_at, read_at,
	replied_at, status, reply_message_id, note, updated_at`

func (s *Store) ListMentions(f ListFilter) ([]Mention, error) {
	limit := f.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 200 {
		limit = 200
	}
	where := []string{"1=1"}
	args := []any{}
	if strings.TrimSpace(f.ChatID) != "" {
		where = append(where, "chat_id = ?")
		args = append(args, f.ChatID)
	}
	if f.UnreadOnly {
		where = append(where, "status = 'unread'")
	} else if strings.TrimSpace(f.Status) != "" {
		where = append(where, "status = ?")
		args = append(args, f.Status)
	}
	order := "DESC"
	if f.OrderAsc {
		order = "ASC"
	}
	query := fmt.Sprintf("SELECT %s FROM feishu_mentions WHERE %s ORDER BY create_time_ms %s, message_id %s LIMIT ?",
		mentionColumns, strings.Join(where, " AND "), order, order)
	args = append(args, limit)
	rows, err := s.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Mention, 0, limit)
	for rows.Next() {
		m, err := scanMention(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) GetMention(messageID string) (*Mention, error) {
	row := s.DB.QueryRow(fmt.Sprintf("SELECT %s FROM feishu_mentions WHERE message_id = ?", mentionColumns), messageID)
	m, err := scanMention(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (s *Store) CountUnread(chatID string) (int, error) {
	query := "SELECT COUNT(*) FROM feishu_mentions WHERE status = 'unread'"
	args := []any{}
	if strings.TrimSpace(chatID) != "" {
		query += " AND chat_id = ?"
		args = append(args, chatID)
	}
	var n int
	err := s.DB.QueryRow(query, args...).Scan(&n)
	return n, err
}

func (s *Store) MarkMention(messageID, status, note, replyMessageID string, at time.Time) (*Mention, error) {
	status = strings.TrimSpace(status)
	switch status {
	case "unread", "read", "replied", "ignored":
	default:
		return nil, fmt.Errorf("非法状态: %s（支持 unread/read/replied/ignored）", status)
	}
	existing, err := s.GetMention(messageID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, fmt.Errorf("未找到 mention: %s", messageID)
	}
	now := at.UTC().Format(time.RFC3339)
	readAt, repliedAt, replyID := existing.ReadAt, existing.RepliedAt, existing.ReplyMessageID
	switch status {
	case "unread":
		readAt, repliedAt, replyID = "", "", ""
	case "read":
		if readAt == "" {
			readAt = now
		}
	case "replied":
		if readAt == "" {
			readAt = now
		}
		repliedAt = now
		if replyMessageID != "" {
			replyID = replyMessageID
		}
	case "ignored":
		if readAt == "" {
			readAt = now
		}
	}
	if note != "" {
		existing.Note = note
	}
	_, err = s.DB.Exec(`UPDATE feishu_mentions SET status=?, read_at=?, replied_at=?,
		reply_message_id=?, note=?, updated_at=? WHERE message_id=?`,
		status, readAt, repliedAt, replyID, existing.Note, now, messageID)
	if err != nil {
		return nil, err
	}
	return s.GetMention(messageID)
}

func (s *Store) GetCursor(key string) (*Cursor, error) {
	var c Cursor
	err := s.DB.QueryRow(`SELECT key, cursor_time, cursor_message_id, updated_at
		FROM feishu_cursors WHERE key = ?`, key).Scan(&c.Key, &c.CursorTime, &c.CursorMessageID, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Store) SetCursor(key, cursorTime, cursorMessageID string, at time.Time) error {
	now := at.UTC().Format(time.RFC3339)
	_, err := s.DB.Exec(`INSERT INTO feishu_cursors(key, cursor_time, cursor_message_id, updated_at)
		VALUES(?, ?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET cursor_time=excluded.cursor_time,
			cursor_message_id=excluded.cursor_message_id, updated_at=excluded.updated_at`,
		key, cursorTime, cursorMessageID, now)
	return err
}

func (s *Store) LastSyncAt(key string) string {
	c, err := s.GetCursor(key)
	if err != nil || c == nil {
		return ""
	}
	return c.UpdatedAt
}

func (s *Store) RecordOutbound(idempotencyKey, action, targetID, resultID string, at time.Time) error {
	if strings.TrimSpace(idempotencyKey) == "" {
		return nil
	}
	_, err := s.DB.Exec(`INSERT INTO feishu_outbound_actions
		(idempotency_key, action, target_message_id, result_message_id, created_at)
		VALUES(?, ?, ?, ?, ?)
		ON CONFLICT(idempotency_key) DO UPDATE SET action=excluded.action,
			target_message_id=excluded.target_message_id,
			result_message_id=excluded.result_message_id, created_at=excluded.created_at`,
		idempotencyKey, action, targetID, resultID, at.UTC().Format(time.RFC3339))
	return err
}
