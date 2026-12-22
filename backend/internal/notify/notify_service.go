package notify

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"wordrec/common/timeutil"
)

type Service struct {
	db     *sql.DB
	client *http.Client
}

func NewService(db *sql.DB) *Service {
	return &Service{
		db: db,
		client: &http.Client{
			Timeout: 8 * time.Second,
		},
	}
}

func maskToken(tok string) string {
	tok = strings.TrimSpace(tok)
	if tok == "" {
		return ""
	}
	if len(tok) <= 10 {
		return "****"
	}
	return tok[:6] + "****" + tok[len(tok)-4:]
}

func normalizeEvents(events []string) []string {
	allowed := map[string]bool{
		EventAssignmentCreated:  true,
		EventDailyTaskGenerated: true,
		EventInviteGenerated:    true,
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(events))
	for _, ev := range events {
		e := strings.TrimSpace(ev)
		if allowed[e] && !seen[e] {
			seen[e] = true
			out = append(out, e)
		}
	}
	if len(out) == 0 {
		return []string{EventAssignmentCreated, EventDailyTaskGenerated, EventInviteGenerated}
	}
	return out
}

func splitEvents(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []string{}
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func (s *Service) List(ownerID int64, isAdmin bool) ([]WebhookConfig, error) {
	var rows *sql.Rows
	var err error
	if isAdmin {
		rows, err = s.db.Query(`
			SELECT id, name, channel, url, bot_token, chat_id, events, is_active, created_at, updated_at
			FROM webhook_configs
			ORDER BY id DESC
		`)
	} else {
		rows, err = s.db.Query(`
			SELECT id, name, channel, url, bot_token, chat_id, events, is_active, created_at, updated_at
			FROM webhook_configs
			WHERE owner_id = ?
			ORDER BY id DESC
		`, ownerID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]WebhookConfig, 0)
	for rows.Next() {
		var w WebhookConfig
		var rawToken, rawEvents string
		var active int
		if err := rows.Scan(&w.ID, &w.Name, &w.Channel, &w.URL, &rawToken, &w.ChatID, &rawEvents, &active, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return nil, err
		}
		w.BotTokenMasked = maskToken(rawToken)
		w.Events = splitEvents(rawEvents)
		w.IsActive = active == 1
		out = append(out, w)
	}
	return out, nil
}

func (s *Service) Create(ownerID int64, req CreateWebhookRequest) (WebhookConfig, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return WebhookConfig{}, errors.New("名称不能为空")
	}
	channel := strings.ToLower(strings.TrimSpace(req.Channel))
	if channel == "" {
		channel = ChannelTelegram
	}

	urlStr := strings.TrimSpace(req.URL)
	botToken := strings.TrimSpace(req.BotToken)
	chatID := strings.TrimSpace(req.ChatID)

	switch channel {
	case ChannelTelegram:
		if botToken == "" {
			return WebhookConfig{}, errors.New("请填写 Telegram Bot Token")
		}
		if chatID == "" {
			return WebhookConfig{}, errors.New("请填写 Telegram Chat ID")
		}
		urlStr = ""
	case ChannelGeneric:
		if !strings.HasPrefix(urlStr, "http://") && !strings.HasPrefix(urlStr, "https://") {
			return WebhookConfig{}, errors.New("Webhook URL 必须以 http:// 或 https:// 开头")
		}
		botToken = ""
		chatID = ""
	default:
		return WebhookConfig{}, errors.New("不支持的通道类型（仅支持 telegram / generic）")
	}

	events := normalizeEvents(req.Events)
	rawEvents := strings.Join(events, ",")
	now := timeutil.NowUTC()

	res, err := s.db.Exec(`
		INSERT INTO webhook_configs(owner_id, name, channel, url, bot_token, chat_id, events, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 1, ?, ?)
	`, ownerID, name, channel, urlStr, botToken, chatID, rawEvents, now, now)
	if err != nil {
		return WebhookConfig{}, err
	}
	id, _ := res.LastInsertId()
	return WebhookConfig{
		ID:             id,
		Name:           name,
		Channel:        channel,
		URL:            urlStr,
		BotTokenMasked: maskToken(botToken),
		ChatID:         chatID,
		Events:         events,
		IsActive:       true,
		CreatedAt:      now,
		UpdatedAt:      now,
	}, nil
}

func (s *Service) Update(ownerID int64, isAdmin bool, id int64, req UpdateWebhookRequest) error {
	now := timeutil.NowUTC()
	if req.IsActive != nil {
		val := 0
		if *req.IsActive {
			val = 1
		}
		var res sql.Result
		var err error
		if isAdmin {
			res, err = s.db.Exec(`UPDATE webhook_configs SET is_active = ?, updated_at = ? WHERE id = ?`, val, now, id)
		} else {
			res, err = s.db.Exec(`UPDATE webhook_configs SET is_active = ?, updated_at = ? WHERE id = ? AND owner_id = ?`, val, now, id, ownerID)
		}
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return errors.New("Webhook 不存在或无权限")
		}
	}
	if req.Events != nil {
		rawEvents := strings.Join(normalizeEvents(req.Events), ",")
		var res sql.Result
		var err error
		if isAdmin {
			res, err = s.db.Exec(`UPDATE webhook_configs SET events = ?, updated_at = ? WHERE id = ?`, rawEvents, now, id)
		} else {
			res, err = s.db.Exec(`UPDATE webhook_configs SET events = ?, updated_at = ? WHERE id = ? AND owner_id = ?`, rawEvents, now, id, ownerID)
		}
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return errors.New("Webhook 不存在或无权限")
		}
	}
	return nil
}

func (s *Service) Delete(ownerID int64, isAdmin bool, id int64) error {
	var res sql.Result
	var err error
	if isAdmin {
		res, err = s.db.Exec(`DELETE FROM webhook_configs WHERE id = ?`, id)
	} else {
		res, err = s.db.Exec(`DELETE FROM webhook_configs WHERE id = ? AND owner_id = ?`, id, ownerID)
	}
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("Webhook 不存在或无权限")
	}
	return nil
}

func (s *Service) TestSend(ownerID int64, isAdmin bool, id int64) error {
	var name, channel, urlStr, botToken, chatID string
	var err error
	if isAdmin {
		err = s.db.QueryRow(`
			SELECT name, channel, url, bot_token, chat_id
			FROM webhook_configs
			WHERE id = ?
		`, id).Scan(&name, &channel, &urlStr, &botToken, &chatID)
	} else {
		err = s.db.QueryRow(`
			SELECT name, channel, url, bot_token, chat_id
			FROM webhook_configs
			WHERE id = ? AND owner_id = ?
		`, id, ownerID).Scan(&name, &channel, &urlStr, &botToken, &chatID)
	}
	if err != nil {
		return errors.New("Webhook 不存在或无权限")
	}

	payload := EventPayload{
		Event:     "test",
		Title:     "词迹 WordRec Webhook 测试通知",
		Message:   fmt.Sprintf("通道「%s」已成功连接，可以正常接收通知。", name),
		Timestamp: timeutil.NowUTC(),
	}
	return s.deliver(channel, urlStr, botToken, chatID, payload)
}

// DispatchForOwner sends an event asynchronously to active webhooks belonging to ownerID (or global owner_id=0).
func (s *Service) DispatchForOwner(ownerID int64, event, title, message string, data map[string]any) {
	rows, err := s.db.Query(`
		SELECT channel, url, bot_token, chat_id, events
		FROM webhook_configs
		WHERE is_active = 1 AND (owner_id = ? OR owner_id = 0)
	`, ownerID)
	if err != nil {
		return
	}
	type target struct {
		channel, url, botToken, chatID string
	}
	targets := make([]target, 0)
	for rows.Next() {
		var t target
		var rawEvents string
		if err := rows.Scan(&t.channel, &t.url, &t.botToken, &t.chatID, &rawEvents); err == nil {
			for _, ev := range splitEvents(rawEvents) {
				if ev == event {
					targets = append(targets, t)
					break
				}
			}
		}
	}
	_ = rows.Close()
	if len(targets) == 0 {
		return
	}

	payload := EventPayload{
		Event:     event,
		Title:     title,
		Message:   message,
		Timestamp: timeutil.NowUTC(),
		Data:      data,
	}
	for _, t := range targets {
		tgt := t
		go func() {
			if err := s.deliver(tgt.channel, tgt.url, tgt.botToken, tgt.chatID, payload); err != nil {
				log.Printf("[notify] deliver %s (%s) failed: %v", tgt.channel, event, err)
			}
		}()
	}
}

func (s *Service) deliver(channel, urlStr, botToken, chatID string, payload EventPayload) error {
	if channel == ChannelTelegram {
		text := fmt.Sprintf("<b>%s</b>\n%s\n<i>%s</i>",
			html.EscapeString(payload.Title),
			html.EscapeString(payload.Message),
			html.EscapeString(payload.Timestamp),
		)
		return s.sendTelegram(botToken, chatID, text)
	}
	return s.sendGeneric(urlStr, payload)
}

func (s *Service) sendTelegram(botToken, chatID, htmlText string) error {
	endpoint := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", botToken)
	bodyBytes, err := json.Marshal(map[string]any{
		"chat_id":    chatID,
		"text":       htmlText,
		"parse_mode": "HTML",
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("请求 Telegram API 失败: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Telegram 返回错误 (%d): %s", resp.StatusCode, string(raw))
	}
	var tgResp struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal(raw, &tgResp); err == nil && !tgResp.OK {
		return fmt.Errorf("Telegram API 错误: %s", tgResp.Description)
	}
	return nil
}

func (s *Service) sendGeneric(urlStr string, payload EventPayload) error {
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, urlStr, bytes.NewReader(bodyBytes))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("请求 Webhook 失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("Webhook 返回错误 (%d): %s", resp.StatusCode, string(raw))
	}
	return nil
}
