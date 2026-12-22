package notify

const (
	ChannelTelegram = "telegram"
	ChannelGeneric  = "generic"

	EventAssignmentCreated  = "assignment_created"
	EventDailyTaskGenerated = "daily_task_generated"
	EventInviteGenerated    = "invite_generated"
)

type WebhookConfig struct {
	ID             int64    `json:"id"`
	Name           string   `json:"name"`
	Channel        string   `json:"channel"` // "telegram" | "generic"
	URL            string   `json:"url"`
	BotTokenMasked string   `json:"bot_token_masked"`
	ChatID         string   `json:"chat_id"`
	Events         []string `json:"events"`
	IsActive       bool     `json:"is_active"`
	CreatedAt      string   `json:"created_at"`
	UpdatedAt      string   `json:"updated_at"`
}

type CreateWebhookRequest struct {
	Name     string   `json:"name"`
	Channel  string   `json:"channel"`
	URL      string   `json:"url"`
	BotToken string   `json:"bot_token"`
	ChatID   string   `json:"chat_id"`
	Events   []string `json:"events"`
}

type UpdateWebhookRequest struct {
	IsActive *bool    `json:"is_active"`
	Events   []string `json:"events"`
}

type EventPayload struct {
	Event     string         `json:"event"`
	Title     string         `json:"title"`
	Message   string         `json:"message"`
	Timestamp string         `json:"timestamp"`
	Data      map[string]any `json:"data,omitempty"`
}
