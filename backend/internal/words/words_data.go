package words

// Word represents a dictionary entry in the words table.
type Word struct {
	ID           int64  `json:"id"`
	Word         string `json:"word"`
	Trans        string `json:"trans"`
	POS          string `json:"pos"`
	Source       string `json:"source"`
	Difficulty   string `json:"difficulty"`
	CreatedAt    string `json:"created_at"`
	MistakeTimes int    `json:"mistake_times,omitempty"`
	IsAssigned   bool   `json:"is_assigned,omitempty"`
}

type WordListQuery struct {
	Query            string
	POS              string
	Source           string
	Difficulty       string
	Filter           string // "all" | "mistakes" | "assigned" | "clean"
	Sort             string // "id_asc" | "id_desc" | "word_asc" | "mistakes_desc" | "random"
	Page             int
	PageSize         int
	StudentUID       int64
	ExcludeStudiedBy []int64
}

type WordTagsResult struct {
	POS          []string `json:"pos"`
	Sources      []string `json:"sources"`
	Difficulties []string `json:"difficulties"`
}

type WordBankPreset struct {
	Key        string `json:"key"`
	Name       string `json:"name"`
	Source     string `json:"source"`
	Difficulty string `json:"difficulty"`
	URL        string `json:"url"`
}

type PullWordBankRequest struct {
	PresetKey  string `json:"preset_key"`
	URL        string `json:"url"`
	Source     string `json:"source"`
	Difficulty string `json:"difficulty"`
	Mode       string `json:"mode"` // "skip" | "overwrite"
	Limit      int    `json:"limit"`
}

type AutoTagResult struct {
	Updated int `json:"updated"`
}

type CalibrateResult struct {
	Total       int `json:"total"`
	MatchedFreq int `json:"matched_freq"`
	Updated     int `json:"updated"`
}

type UpsertWordRequest struct {
	Word       string `json:"word"`
	Trans      string `json:"trans"`
	Source     string `json:"source"`
	Difficulty string `json:"difficulty"`
}

type BatchDeleteWordsRequest struct {
	IDs []int64 `json:"ids"`
}

type BatchUpdateWordsRequest struct {
	IDs        []int64 `json:"ids"`
	Source     *string `json:"source"`
	Difficulty *string `json:"difficulty"`
}

type BatchResult struct {
	Affected int64 `json:"affected"`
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
