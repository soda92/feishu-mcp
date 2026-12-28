// Package httpapi exposes the inbox/search APIs for a future Svelte dashboard.
package httpapi

import (
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/soda92/feishu-mcp/internal/inbox"
	"github.com/soda92/feishu-mcp/internal/webassets"
)

type handler struct{ svc *inbox.Service }

func errResp(c *gin.Context, err error) {
	msg := err.Error()
	status := http.StatusBadRequest
	if strings.Contains(msg, "lark-cli") && !strings.Contains(msg, "白名单") && !strings.Contains(msg, "不能为空") && !strings.Contains(msg, "非法状态") {
		status = http.StatusBadGateway
	}
	c.JSON(status, gin.H{"error": msg})
}

func NewRouter(svc *inbox.Service, webDir string) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.LoggerWithWriter(os.Stderr), gin.RecoveryWithWriter(os.Stderr))
	_ = r.SetTrustedProxies(nil)
	h := &handler{svc: svc}
	api := r.Group("/api")
	api.GET("/status", h.status)
	api.GET("/mentions", h.listMentions)
	api.POST("/mentions/sync", h.syncMentions)
	api.POST("/mentions/:message_id/mark", h.markMention)
	api.GET("/mentions/:message_id/thread", h.getThread)
	api.GET("/search", h.search)
	api.POST("/reply", h.reply)

	webFS := resolveWebFS(webDir)
	if webFS != nil {
		fileServer := http.FileServer(http.FS(webFS))
		r.NoRoute(func(c *gin.Context) {
			if strings.HasPrefix(c.Request.URL.Path, "/api/") {
				c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
				return
			}
			clean := strings.TrimPrefix(strings.TrimPrefix(c.Request.URL.Path, "/"), "./")
			if clean != "" && clean != "index.html" {
				if st, err := fs.Stat(webFS, clean); err != nil || st.IsDir() {
					req := c.Request.Clone(c.Request.Context())
					req.URL.Path = "/"
					fileServer.ServeHTTP(c.Writer, req)
					return
				}
			}
			fileServer.ServeHTTP(c.Writer, c.Request)
		})
		return r
	}
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"name": "feishu-mcp-web", "api": "/api/status",
			"message": "Svelte dashboard is not built; run npm run build in web/",
		})
	})
	return r
}

func resolveWebFS(webDir string) fs.FS {
	if webDir != "" {
		if st, err := os.Stat(filepath.Join(webDir, "index.html")); err == nil && !st.IsDir() {
			return os.DirFS(webDir)
		}
	}
	if sub, err := webassets.FS(); err == nil {
		if st, err := fs.Stat(sub, "index.html"); err == nil && !st.IsDir() {
			return sub
		}
	}
	return nil
}

func (h *handler) status(c *gin.Context) {
	out, err := h.svc.Status(c.Request.Context())
	if err != nil {
		errResp(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

func queryBool(c *gin.Context, key string, def bool) bool {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return def
	}
	switch strings.ToLower(raw) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return def
	}
}

func queryInt(c *gin.Context, key string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(c.Query(key)))
	return n
}

func (h *handler) listMentions(c *gin.Context) {
	out, err := h.svc.ListMentions(c.Request.Context(), inbox.ListInput{
		ChatID:     c.Query("chat_id"),
		UnreadOnly: queryBool(c, "unread_only", true),
		Status:     c.Query("status"),
		Limit:      queryInt(c, "limit"),
		OrderAsc:   strings.EqualFold(c.Query("order"), "asc"),
	})
	if err != nil {
		errResp(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

type syncBody struct {
	ChatID    string `json:"chat_id"`
	Since     string `json:"since"`
	Limit     int    `json:"limit"`
	PageLimit int    `json:"page_limit"`
}

func (h *handler) syncMentions(c *gin.Context) {
	var body syncBody
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	out, err := h.svc.SyncMentions(c.Request.Context(), inbox.SyncInput{
		ChatID: body.ChatID, Since: body.Since, Limit: body.Limit, PageLimit: body.PageLimit,
	})
	if err != nil {
		errResp(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

type markBody struct {
	Status         string `json:"status"`
	Note           string `json:"note"`
	ReplyMessageID string `json:"reply_message_id"`
}

func (h *handler) markMention(c *gin.Context) {
	var body markBody
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	out, err := h.svc.MarkMention(c.Request.Context(), inbox.MarkInput{
		MessageID: c.Param("message_id"), Status: body.Status, Note: body.Note, ReplyMessageID: body.ReplyMessageID,
	})
	if err != nil {
		errResp(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

func (h *handler) getThread(c *gin.Context) {
	out, err := h.svc.GetThread(c.Request.Context(), c.Param("message_id"), queryInt(c, "limit"))
	if err != nil {
		errResp(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

func (h *handler) search(c *gin.Context) {
	out, err := h.svc.SearchMessages(c.Request.Context(), inbox.SearchInput{
		Query: c.Query("query"), ChatID: c.Query("chat_id"), Sender: c.Query("sender"),
		Start: c.Query("start"), End: c.Query("end"), Limit: queryInt(c, "limit"),
		PageAll: queryBool(c, "page_all", false), PageLimit: queryInt(c, "page_limit"),
	})
	if err != nil {
		errResp(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

type replyBody struct {
	MessageID       string `json:"message_id"`
	Text            string `json:"text"`
	Markdown        *bool  `json:"markdown"`
	ReplyInThread   *bool  `json:"reply_in_thread"`
	IdempotencyKey  string `json:"idempotency_key"`
	MarkMentionRead *bool  `json:"mark_mention_read"`
	MentionNote     string `json:"mention_note"`
}

func boolPtrOr(p *bool, def bool) bool {
	if p == nil {
		return def
	}
	return *p
}

func (h *handler) reply(c *gin.Context) {
	var body replyBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	out, err := h.svc.ReplyToMessage(c.Request.Context(), inbox.ReplyInput{
		MessageID: body.MessageID, Text: body.Text,
		Markdown: boolPtrOr(body.Markdown, true), ReplyInThread: boolPtrOr(body.ReplyInThread, true),
		IdempotencyKey: body.IdempotencyKey, MarkMentionRead: boolPtrOr(body.MarkMentionRead, false),
		MentionNote: body.MentionNote,
	})
	if err != nil {
		errResp(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}
