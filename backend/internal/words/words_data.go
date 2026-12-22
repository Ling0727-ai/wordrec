package words

// Word represents a dictionary entry in the words table.
type Word struct {
	ID           int64  `json:"id"`
	Word         string `json:"word"`
	Trans        string `json:"trans"`
	POS          string `json:"pos"`
	CreatedAt    string `json:"created_at"`
	MistakeTimes int    `json:"mistake_times,omitempty"`
	IsAssigned   bool   `json:"is_assigned,omitempty"`
}

type WordListQuery struct {
	Query      string
	POS        string
	Filter     string // "all" | "mistakes" | "assigned" | "clean"
	Sort       string // "id_asc" | "id_desc" | "word_asc" | "mistakes_desc"
	Page             int
	PageSize         int
	StudentUID       int64
	ExcludeStudiedBy []int64
}

type WordListResult struct {
	Items    []Word `json:"items"`
	Total    int    `json:"total"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
}

type ImportRejectedItem struct {
	Word   string `json:"word"`
	Trans  string `json:"trans"`
	Reason string `json:"reason"`
}

type ImportResult struct {
	Inserted int                  `json:"inserted"`
	Updated  int                  `json:"updated"`
	Rejected []ImportRejectedItem `json:"rejected"`
}

type ImportJSONRequest struct {
	Entries map[string]string `json:"entries"`
	Mode    string            `json:"mode"` // "skip" | "overwrite"
}

type ImportCSVRequest struct {
	Content string `json:"content"`
	Mode    string `json:"mode"` // "skip" | "overwrite"
}
