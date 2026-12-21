package study

type SessionWord struct {
	ID           int64    `json:"id"`
	Word         string   `json:"word"`
	Trans        string   `json:"trans"`
	POS          string   `json:"pos"`
	Options      []string `json:"options"`
	MistakeTimes int      `json:"mistake_times"`
}

type SessionResult struct {
	Range string        `json:"range"`
	Words []SessionWord `json:"words"`
}

type AnswerItem struct {
	WID     int64 `json:"wid"`
	Correct bool  `json:"correct"`
}

type SubmitSessionRequest struct {
	Range   string       `json:"range"`
	Answers []AnswerItem `json:"answers"`
}

type SingleAnswerRequest struct {
	RecordID int64  `json:"record_id"`
	Range    string `json:"range"`
	WID      int64  `json:"wid"`
	Correct  bool   `json:"correct"`
}

type SingleAnswerResult struct {
	RecordID int64 `json:"record_id"`
	CC       int   `json:"cc"`
	IC       int   `json:"ic"`
}

type RecordSummary struct {
	ID        int64  `json:"id"`
	Range     string `json:"range"`
	CC        int    `json:"cc"`
	IC        int    `json:"ic"`
	CreatedAt string `json:"created_at"`
}

type MistakeItem struct {
	ID        int64  `json:"id"`
	WID       int64  `json:"wid"`
	Word      string `json:"word"`
	Trans     string `json:"trans"`
	POS       string `json:"pos"`
	Times     int    `json:"times"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type StudentAssignment struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	TeacherName string `json:"teacher_name"`
	DueDate     string `json:"due_date"`
	WordCount   int    `json:"word_count"`
	CreatedAt   string `json:"created_at"`
}

type StudentOverview struct {
	TotalWords    int                 `json:"total_words"`
	MistakeCount  int                 `json:"mistake_count"`
	TotalCorrect  int                 `json:"total_correct"`
	TotalWrong    int                 `json:"total_wrong"`
	SessionCount  int                 `json:"session_count"`
	Assignments   []StudentAssignment `json:"assignments"`
	RecentRecords []RecordSummary     `json:"recent_records"`
}
