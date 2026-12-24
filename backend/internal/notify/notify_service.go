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
	"regexp"
	"strconv"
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

var botTokenPattern = regexp.MustCompile(`^\d+:[A-Za-z0-9_-]{20,}$`)

// normalizeBotToken trims whitespace and an optional accidental leading "bot" prefix.
func normalizeBotToken(tok string) string {
	t := strings.TrimSpace(tok)
	if strings.HasPrefix(strings.ToLower(t), "bot") && len(t) > 3 {
		rest := t[3:]
		if botTokenPattern.MatchString(rest) {
			return rest
		}
	}
	return t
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
	botToken := normalizeBotToken(req.BotToken)
	chatID := strings.TrimSpace(req.ChatID)

	switch channel {
	case ChannelTelegram:
		if botToken == "" {
			return WebhookConfig{}, errors.New("请填写 @BotFather 生成的 HTTP API Token")
		}
		if !botTokenPattern.MatchString(botToken) {
			return WebhookConfig{}, errors.New("Bot Token 格式不正确，应类似 123456789:AAH...（来自 @BotFather，不要包含 bot 前缀或多余空格）")
		}
		if chatID == "" {
			return WebhookConfig{}, errors.New("请填写接收消息的 Chat ID（可点击「获取 Chat ID」自动识别）")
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
	botToken = normalizeBotToken(botToken)
	chatID = strings.TrimSpace(chatID)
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
	var tgResp struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}
	_ = json.Unmarshal(raw, &tgResp)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || !tgResp.OK {
		desc := strings.TrimSpace(tgResp.Description)
		switch {
		case strings.Contains(strings.ToLower(desc), "unauthorized"):
			return errors.New("Bot Token 无效或已被撤销，请重新从 @BotFather 获取")
		case strings.Contains(strings.ToLower(desc), "chat not found"):
			return errors.New("未找到该 Chat ID，请先向 Bot 发送 /start 或将其加入对应群组后再试")
		case strings.Contains(strings.ToLower(desc), "bot was blocked"):
			return errors.New("Bot 已被该用户拉黑/停用，请在 Telegram 中重新启用")
		}
		if desc != "" {
			return fmt.Errorf("Telegram 返回错误 (%d): %s", resp.StatusCode, desc)
		}
		return fmt.Errorf("Telegram 返回错误 (%d): %s", resp.StatusCode, string(raw))
	}
	return nil
}

// DiscoverTelegramChats verifies a @BotFather token via getMe and lists recent chats from getUpdates.
func (s *Service) DiscoverTelegramChats(rawToken string) (DiscoverTelegramChatsResult, error) {
	token := normalizeBotToken(rawToken)
	if token == "" {
		return DiscoverTelegramChatsResult{}, errors.New("请先填写 @BotFather 生成的 Bot Token")
	}
	if !botTokenPattern.MatchString(token) {
		return DiscoverTelegramChatsResult{}, errors.New("Bot Token 格式不正确，应类似 123456789:AAH...")
	}

	// 1. Verify token with getMe
	meResp, err := s.client.Get(fmt.Sprintf("https://api.telegram.org/bot%s/getMe", token))
	if err != nil {
		return DiscoverTelegramChatsResult{}, fmt.Errorf("连接 Telegram API 失败: %w", err)
	}
	defer meResp.Body.Close()
	meRaw, _ := io.ReadAll(io.LimitReader(meResp.Body, 4096))
	var meData struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
		Result      struct {
			Username  string `json:"username"`
			FirstName string `json:"first_name"`
		} `json:"result"`
	}
	if err := json.Unmarshal(meRaw, &meData); err != nil || !meData.OK {
		if strings.Contains(strings.ToLower(meData.Description), "unauthorized") {
			return DiscoverTelegramChatsResult{}, errors.New("Bot Token 无效，请检查是否完整复制了 @BotFather 的 HTTP API Token")
		}
		if meData.Description != "" {
			return DiscoverTelegramChatsResult{}, fmt.Errorf("验证 Token 失败: %s", meData.Description)
		}
		return DiscoverTelegramChatsResult{}, fmt.Errorf("验证 Token 失败 (%d)", meResp.StatusCode)
	}

	out := DiscoverTelegramChatsResult{
		BotUsername: meData.Result.Username,
		BotName:     meData.Result.FirstName,
		StartURL:    fmt.Sprintf("https://t.me/%s?start=wordrec", meData.Result.Username),
		Chats:       make([]TelegramChatOption, 0),
	}

	// 2. Fetch recent updates to extract chat IDs
	updResp, err := s.client.Get(fmt.Sprintf("https://api.telegram.org/bot%s/getUpdates?limit=50", token))
	if err != nil {
		return out, nil
	}
	defer updResp.Body.Close()
	updRaw, _ := io.ReadAll(io.LimitReader(updResp.Body, 1<<20))
	var updData struct {
		OK     bool `json:"ok"`
		Result []struct {
			Message *struct {
				Chat struct {
					ID        int64  `json:"id"`
					Type      string `json:"type"`
					Title     string `json:"title"`
					Username  string `json:"username"`
					FirstName string `json:"first_name"`
					LastName  string `json:"last_name"`
				} `json:"chat"`
			} `json:"message"`
			ChannelPost *struct {
				Chat struct {
					ID       int64  `json:"id"`
					Type     string `json:"type"`
					Title    string `json:"title"`
					Username string `json:"username"`
				} `json:"chat"`
			} `json:"channel_post"`
			MyChatMember *struct {
				Chat struct {
					ID        int64  `json:"id"`
					Type      string `json:"type"`
					Title     string `json:"title"`
					Username  string `json:"username"`
					FirstName string `json:"first_name"`
				} `json:"chat"`
			} `json:"my_chat_member"`
		} `json:"result"`
	}
	if err := json.Unmarshal(updRaw, &updData); err != nil || !updData.OK {
		return out, nil
	}

	seen := make(map[string]struct{})
	addChat := func(id int64, typ, title, username, firstName, lastName string) {
		idStr := strconv.FormatInt(id, 10)
		if _, ok := seen[idStr]; ok {
			return
		}
		seen[idStr] = struct{}{}
		display := strings.TrimSpace(title)
		if display == "" {
			display = strings.TrimSpace(firstName + " " + lastName)
		}
		if display == "" && username != "" {
			display = "@" + username
		}
		if display == "" {
			display = "Chat " + idStr
		}
		out.Chats = append(out.Chats, TelegramChatOption{
			ChatID:   idStr,
			Title:    display,
			Type:     typ,
			Username: username,
		})
	}

	for _, u := range updData.Result {
		if u.Message != nil {
			c := u.Message.Chat
			addChat(c.ID, c.Type, c.Title, c.Username, c.FirstName, c.LastName)
		}
		if u.ChannelPost != nil {
			c := u.ChannelPost.Chat
			addChat(c.ID, c.Type, c.Title, c.Username, "", "")
		}
		if u.MyChatMember != nil {
			c := u.MyChatMember.Chat
			addChat(c.ID, c.Type, c.Title, c.Username, c.FirstName, "")
		}
	}

	return out, nil
}

// InitTelegramBot initializes a brand-new @BotFather bot with WordRec description, commands, and clears any stale webhook.
func (s *Service) InitTelegramBot(rawToken string) (InitTelegramBotResult, error) {
	token := normalizeBotToken(rawToken)
	if token == "" {
		return InitTelegramBotResult{}, errors.New("请先填写 @BotFather 生成的 Bot Token")
	}
	if !botTokenPattern.MatchString(token) {
		return InitTelegramBotResult{}, errors.New("Bot Token 格式不正确，应类似 123456789:AAH...")
	}

	// 1. Verify token via getMe
	meResp, err := s.client.Get(fmt.Sprintf("https://api.telegram.org/bot%s/getMe", token))
	if err != nil {
		return InitTelegramBotResult{}, fmt.Errorf("连接 Telegram API 失败: %w", err)
	}
	defer meResp.Body.Close()
	meRaw, _ := io.ReadAll(io.LimitReader(meResp.Body, 4096))
	var meData struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
		Result      struct {
			Username  string `json:"username"`
			FirstName string `json:"first_name"`
		} `json:"result"`
	}
	if err := json.Unmarshal(meRaw, &meData); err != nil || !meData.OK {
		if strings.Contains(strings.ToLower(meData.Description), "unauthorized") {
			return InitTelegramBotResult{}, errors.New("Bot Token 无效，请检查是否完整复制了 @BotFather 的 HTTP API Token")
		}
		if meData.Description != "" {
			return InitTelegramBotResult{}, fmt.Errorf("验证 Token 失败: %s", meData.Description)
		}
		return InitTelegramBotResult{}, fmt.Errorf("验证 Token 失败 (%d)", meResp.StatusCode)
	}

	postJSON := func(method string, body map[string]any) error {
		b, _ := json.Marshal(body)
		req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("https://api.telegram.org/bot%s/%s", token, method), bytes.NewReader(b))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := s.client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		_, _ = io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil
	}

	// 2. Clear any stale webhook so getUpdates can discover Chat ID cleanly.
	_ = postJSON("deleteWebhook", map[string]any{"drop_pending_updates": false})

	// 3. Configure bot descriptions & commands menu.
	_ = postJSON("setMyShortDescription", map[string]any{
		"short_description": "词迹 WordRec 背诵任务与学习通知机器人",
	})
	_ = postJSON("setMyDescription", map[string]any{
		"description": "这是词迹 WordRec 的通知机器人，用于自动推送背诵任务下发、每日随机任务生成和邀请码提醒。发送 /start 即可激活当前会话并让系统自动识别你的 Chat ID。",
	})
	_ = postJSON("setMyCommands", map[string]any{
		"commands": []map[string]string{
			{"command": "start", "description": "激活机器人并查看 Chat ID"},
			{"command": "check", "description": "查看学生学习与任务完成总览"},
			{"command": "tasks", "description": "查看近期任务进度"},
			{"command": "mistakes", "description": "查看高频错词 Top 10"},
			{"command": "id", "description": "获取当前会话 Chat ID"},
			{"command": "help", "description": "显示命令帮助"},
		},
	})

	startURL := fmt.Sprintf("https://t.me/%s?start=wordrec", meData.Result.Username)
	return InitTelegramBotResult{
		BotUsername: meData.Result.Username,
		BotName:     meData.Result.FirstName,
		StartURL:    startURL,
		Message:     fmt.Sprintf("已初始化 @%s（已写入简介、命令菜单并清理旧 Webhook），请点击链接打开 Bot 发送 /start 后再获取 Chat ID。", meData.Result.Username),
	}, nil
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
