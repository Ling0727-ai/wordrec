package notify

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type tgUpdate struct {
	UpdateID int64 `json:"update_id"`
	Message  *struct {
		Text string `json:"text"`
		Chat struct {
			ID int64 `json:"id"`
		} `json:"chat"`
	} `json:"message"`
}

// RunBotPoller polls active Telegram bots via getUpdates and replies to /start, /id, /check, /tasks, /mistakes, /help.
func (s *Service) RunBotPoller(stop <-chan struct{}) {
	offsets := make(map[string]int64)
	ticker := time.NewTicker(4 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			s.pollOnce(offsets)
		}
	}
}

func (s *Service) pollOnce(offsets map[string]int64) {
	rows, err := s.db.Query(`
		SELECT bot_token, chat_id, owner_id
		FROM webhook_configs
		WHERE channel = 'telegram' AND is_active = 1 AND bot_token != ''
	`)
	if err != nil {
		return
	}
	// Group allowed chat_ids by normalized token so each token is polled only once.
	type chatOwner struct {
		chatID  string
		ownerID int64
	}
	tokenChats := make(map[string][]chatOwner)
	for rows.Next() {
		var rawTok, chatID string
		var ownerID int64
		if err := rows.Scan(&rawTok, &chatID, &ownerID); err == nil {
			tok := normalizeBotToken(rawTok)
			if tok != "" {
				tokenChats[tok] = append(tokenChats[tok], chatOwner{chatID: strings.TrimSpace(chatID), ownerID: ownerID})
			}
		}
	}
	_ = rows.Close()

	client := &http.Client{Timeout: 6 * time.Second}
	for token, allowed := range tokenChats {
		offset := offsets[token]
		url := fmt.Sprintf("https://api.telegram.org/bot%s/getUpdates?offset=%d&limit=20&timeout=0", token, offset)
		resp, err := client.Get(url)
		if err != nil {
			continue
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		_ = resp.Body.Close()

		var data struct {
			OK     bool       `json:"ok"`
			Result []tgUpdate `json:"result"`
		}
		if err := json.Unmarshal(raw, &data); err != nil || !data.OK {
			continue
		}

		for _, upd := range data.Result {
			if upd.UpdateID >= offsets[token] {
				offsets[token] = upd.UpdateID + 1
			}
			if upd.Message == nil {
				continue
			}
			text := strings.TrimSpace(upd.Message.Text)
			if !strings.HasPrefix(text, "/") {
				continue
			}
			chatIDStr := strconv.FormatInt(upd.Message.Chat.ID, 10)
			// Parse "/cmd@BotUsername args" -> "cmd"
			cmdPart := strings.Fields(text)[0]
			cmd := strings.ToLower(strings.TrimPrefix(cmdPart, "/"))
			if at := strings.IndexByte(cmd, '@'); at >= 0 {
				cmd = cmd[:at]
			}

			var matchedOwner int64
			authorized := false
			for _, ac := range allowed {
				if ac.chatID == chatIDStr {
					authorized = true
					matchedOwner = ac.ownerID
					break
				}
			}

			switch cmd {
			case "start":
				reply := fmt.Sprintf(
					"<b>词迹 WordRec 通知机器人</b>\n当前会话 Chat ID：<code>%s</code>\n\n可用命令：\n/check - 查看学生学习与任务完成总览\n/tasks - 查看近期任务进度\n/mistakes - 查看高频错词 Top 10\n/id - 显示当前会话 Chat ID\n/help - 显示帮助",
					html.EscapeString(chatIDStr),
				)
				_ = s.sendTelegram(token, chatIDStr, reply)
			case "id":
				reply := fmt.Sprintf("当前会话 Chat ID：<code>%s</code>", html.EscapeString(chatIDStr))
				_ = s.sendTelegram(token, chatIDStr, reply)
			case "help":
				reply := "<b>可用命令</b>\n/check - 学生今日学习与任务完成总览\n/tasks - 近期背诵任务进度\n/mistakes - 高频错词 Top 10\n/id - 查看当前 Chat ID\n/start - 欢迎信息"
				_ = s.sendTelegram(token, chatIDStr, reply)
			case "check":
				if !authorized {
					_ = s.sendTelegram(token, chatIDStr, fmt.Sprintf("该会话尚未绑定到后台。\nChat ID：<code>%s</code>", html.EscapeString(chatIDStr)))
					continue
				}
				_ = s.sendTelegram(token, chatIDStr, s.buildCheckReport(matchedOwner))
			case "tasks":
				if !authorized {
					_ = s.sendTelegram(token, chatIDStr, fmt.Sprintf("该会话尚未绑定到后台。\nChat ID：<code>%s</code>", html.EscapeString(chatIDStr)))
					continue
				}
				_ = s.sendTelegram(token, chatIDStr, s.buildTasksReport(matchedOwner))
			case "mistakes":
				if !authorized {
					_ = s.sendTelegram(token, chatIDStr, fmt.Sprintf("该会话尚未绑定到后台。\nChat ID：<code>%s</code>", html.EscapeString(chatIDStr)))
					continue
				}
				_ = s.sendTelegram(token, chatIDStr, s.buildMistakesReport())
			}
		}
	}
}

func (s *Service) buildCheckReport(ownerID int64) string {
	today := time.Now().UTC().Format("2006-01-02")
	todayPrefix := today + "%"

	var studentCount, todayStudied int
	_ = s.db.QueryRow(`SELECT COUNT(1) FROM users WHERE role = 'user'`).Scan(&studentCount)
	_ = s.db.QueryRow(`SELECT COUNT(1) FROM word_memory WHERE last_review_at LIKE ?`, todayPrefix).Scan(&todayStudied)

	// Assignment completion overview scoped to ownerID (or all if ownerID == 0 / admin).
	query := `
		SELECT
			a.id,
			COALESCE(a.due_date, ''),
			COUNT(aw.wid),
			COALESCE(SUM(CASE WHEN wm.wid IS NOT NULL THEN 1 ELSE 0 END), 0)
		FROM assignments a
		LEFT JOIN assignment_words aw ON aw.assignment_id = a.id
		LEFT JOIN word_memory wm ON wm.wid = aw.wid AND wm.uid = a.student_id
	`
	var args []any
	if ownerID > 0 {
		var role string
		_ = s.db.QueryRow(`SELECT role FROM users WHERE id = ?`, ownerID).Scan(&role)
		if role != "admin" {
			query += ` WHERE a.teacher_id = ?`
			args = append(args, ownerID)
		}
	}
	query += ` GROUP BY a.id`

	totalTasks, completedTasks, inProgressTasks, overdueTasks := 0, 0, 0, 0
	if rows, err := s.db.Query(query, args...); err == nil {
		for rows.Next() {
			var aid int64
			var due string
			var wc, dc int
			if err := rows.Scan(&aid, &due, &wc, &dc); err == nil {
				totalTasks++
				if wc > 0 && dc >= wc {
					completedTasks++
				} else {
					if dc > 0 {
						inProgressTasks++
					}
					if due != "" && due < today {
						overdueTasks++
					}
				}
			}
		}
		_ = rows.Close()
	}

	var mistakeTotal int
	_ = s.db.QueryRow(`SELECT COUNT(1) FROM mistake_book`).Scan(&mistakeTotal)

	return fmt.Sprintf(
		"<b>📊 词迹 WordRec 状态检查</b>\n学生总数：%d 人\n今日复习词次：%d 词\n错题本记录：%d 条\n\n<b>任务完成情况（共 %d 条）</b>\n✅ 已完成：%d\n⏳ 进行中：%d\n⚠️ 已逾期：%d",
		studentCount, todayStudied, mistakeTotal,
		totalTasks, completedTasks, inProgressTasks, overdueTasks,
	)
}

func (s *Service) buildTasksReport(ownerID int64) string {
	query := `
		SELECT
			a.title,
			u.name,
			COALESCE(a.due_date, ''),
			COUNT(aw.wid),
			COALESCE(SUM(CASE WHEN wm.wid IS NOT NULL THEN 1 ELSE 0 END), 0)
		FROM assignments a
		INNER JOIN users u ON u.id = a.student_id
		LEFT JOIN assignment_words aw ON aw.assignment_id = a.id
		LEFT JOIN word_memory wm ON wm.wid = aw.wid AND wm.uid = a.student_id
	`
	var args []any
	if ownerID > 0 {
		var role string
		_ = s.db.QueryRow(`SELECT role FROM users WHERE id = ?`, ownerID).Scan(&role)
		if role != "admin" {
			query += ` WHERE a.teacher_id = ?`
			args = append(args, ownerID)
		}
	}
	query += ` GROUP BY a.id ORDER BY a.created_at DESC LIMIT 10`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return "获取任务进度失败"
	}
	defer rows.Close()

	var sb strings.Builder
	sb.WriteString("<b>📋 近期背诵任务（最新 10 条）</b>\n")
	count := 0
	for rows.Next() {
		var title, student, due string
		var wc, dc int
		if err := rows.Scan(&title, &student, &due, &wc, &dc); err != nil {
			continue
		}
		count++
		pct := 0
		if wc > 0 {
			pct = (dc * 100) / wc
		}
		icon := "⚪"
		if wc > 0 && dc >= wc {
			icon = "✅"
		} else if dc > 0 {
			icon = "⏳"
		}
		line := fmt.Sprintf("%s %s · %s（%d/%d, %d%%）", icon, html.EscapeString(title), html.EscapeString(student), dc, wc, pct)
		if due != "" {
			line += " 截止 " + html.EscapeString(due)
		}
		sb.WriteString(line + "\n")
	}
	if count == 0 {
		return "暂无已分配的背诵任务"
	}
	return sb.String()
}

func (s *Service) buildMistakesReport() string {
	rows, err := s.db.Query(`
		SELECT w.word, w.trans, SUM(m.times) AS total_times
		FROM mistake_book m
		INNER JOIN words w ON w.id = m.wid
		GROUP BY m.wid
		ORDER BY total_times DESC
		LIMIT 10
	`)
	if err != nil {
		return "获取高频错词失败"
	}
	defer rows.Close()

	var sb strings.Builder
	sb.WriteString("<b>🔥 高频错词 Top 10</b>\n")
	idx := 0
	for rows.Next() {
		var w, tr string
		var times int
		if err := rows.Scan(&w, &tr, &times); err != nil {
			continue
		}
		idx++
		sb.WriteString(fmt.Sprintf("%d. <b>%s</b>（错 %d 次）— %s\n", idx, html.EscapeString(w), times, html.EscapeString(tr)))
	}
	if idx == 0 {
		return "当前没有错词记录"
	}
	return sb.String()
}
