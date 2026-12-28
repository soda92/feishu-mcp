package state

import (
	"path/filepath"
	"testing"
	"time"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestUpsertListMarkAndCursor(t *testing.T) {
	s := openTestStore(t)
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	items := []Mention{
		{MessageID: "om_1", ChatID: "oc_a", CreateTime: "2026-12-28 10:00", CreateTimeMs: 1000, TextPreview: "one", TextMD: "one"},
		{MessageID: "om_2", ChatID: "oc_a", CreateTime: "2026-12-28 10:01", CreateTimeMs: 2000, TextPreview: "two", TextMD: "two"},
	}
	ins, upd, err := s.UpsertMentions(items, now)
	if err != nil || ins != 2 || upd != 0 {
		t.Fatalf("insert=%d upd=%d err=%v", ins, upd, err)
	}
	// duplicate upsert does not duplicate or reset status
	if _, err := s.MarkMention("om_1", "read", "seen", "", now); err != nil {
		t.Fatal(err)
	}
	ins, upd, err = s.UpsertMentions(items[:1], now.Add(time.Minute))
	if err != nil || ins != 0 || upd != 1 {
		t.Fatalf("second upsert insert=%d upd=%d err=%v", ins, upd, err)
	}
	unread, err := s.ListMentions(ListFilter{UnreadOnly: true, Limit: 10})
	if err != nil || len(unread) != 1 || unread[0].MessageID != "om_2" {
		t.Fatalf("unread=%+v err=%v", unread, err)
	}
	all, err := s.ListMentions(ListFilter{Limit: 10})
	if err != nil || len(all) != 2 || all[0].MessageID != "om_2" {
		t.Fatalf("all=%+v err=%v", all, err)
	}
	if n, _ := s.CountUnread(""); n != 1 {
		t.Fatalf("unread count=%d", n)
	}
	m, err := s.MarkMention("om_2", "replied", "fixed", "om_reply", now)
	if err != nil || m.Status != "replied" || m.ReplyMessageID != "om_reply" || m.RepliedAt == "" {
		t.Fatalf("marked=%+v err=%v", m, err)
	}
	if n, _ := s.CountUnread(""); n != 0 {
		t.Fatalf("unread after reply=%d", n)
	}
	if err := s.SetCursor("oc_a", "2026-12-28T10:00:00+08:00", "om_2", now); err != nil {
		t.Fatal(err)
	}
	c, err := s.GetCursor("oc_a")
	if err != nil || c == nil || c.CursorMessageID != "om_2" || c.UpdatedAt == "" {
		t.Fatalf("cursor=%+v err=%v", c, err)
	}
	if err := s.RecordOutbound("key1", "reply", "om_2", "om_reply", now); err != nil {
		t.Fatal(err)
	}
}
