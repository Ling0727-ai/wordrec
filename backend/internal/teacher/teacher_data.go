package teacher

type StudentProgress struct {
	ID            int64  `json:"id"`
	Username      string `json:"username"`
	Name          string `json:"name"`
	SessionCount  int    `json:"session_count"`
	TotalCorrect  int    `json:"total_correct"`
	TotalWrong    int    `json:"total_wrong"`
	MistakeCount  int    `json:"mistake_count"`
	LastStudiedAt string `json:"last_studied_at"`
}

type InviteCodeItem struct {
	ID        int64  `json:"id"`
	Code      string `json:"code"`
	UsedBy    *int64 `json:"used_by,omitempty"`
	UsedAt    string `json:"used_at,omitempty"`
	ExpiresAt string `json:"expires_at"`
	CreatedAt string `json:"created_at"`
	Status    string `json:"status"` // "active" | "used" | "expired"
}

type GenerateInvitesRequest struct {
	Count int `json:"count"`
}

type CreateAssignmentRequest struct {
	StudentIDs []int64 `json:"student_ids"`
	Title      string  `json:"title"`
	DueDate    string  `json:"due_date"`
	WordIDs    []int64 `json:"word_ids"`
}

type UpdateAssignmentRequest struct {
	Title   string `json:"title"`
	DueDate string `json:"due_date"`
}

type AssignmentSummary struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	StudentID     int64  `json:"student_id"`
	StudentName   string `json:"student_name"`
	DueDate       string `json:"due_date"`
	WordCount     int    `json:"word_count"`
	DoneCount     int    `json:"done_count"`
	CorrectCount  int    `json:"correct_count"`
	WrongCount    int    `json:"wrong_count"`
	CompletionPct int    `json:"completion_pct"`
	Status        string `json:"status"` // "not_started" | "in_progress" | "completed"
	IsOverdue     bool   `json:"is_overdue"`
	CreatedAt     string `json:"created_at"`
}

type AssignmentWordProgress struct {
	WID          int64  `json:"wid"`
	Word         string `json:"word"`
	POS          string `json:"pos"`
	Trans        string `json:"trans"`
	State        string `json:"state"` // "pending" | "correct" | "wrong"
	MistakeTimes int    `json:"mistake_times"`
	LastReviewAt string `json:"last_review_at"`
}

type AssignmentProgressDetail struct {
	AssignmentSummary
	Words []AssignmentWordProgress `json:"words"`
}

type StudentRecordDetail struct {
	ID        int64  `json:"id"`
	Range     string `json:"range"`
	CC        int    `json:"cc"`
	IC        int    `json:"ic"`
	CreatedAt string `json:"created_at"`
}

type StudentMistakeDetail struct {
	WID       int64  `json:"wid"`
	Word      string `json:"word"`
	Trans     string `json:"trans"`
	POS       string `json:"pos"`
	Times     int    `json:"times"`
	UpdatedAt string `json:"updated_at"`
}

type StudentStudiedWord struct {
	WID          int64   `json:"wid"`
	Word         string  `json:"word"`
	Trans        string  `json:"trans"`
	POS          string  `json:"pos"`
	Reps         int     `json:"reps"`
	Lapses       int     `json:"lapses"`
	IntervalDays float64 `json:"interval_days"`
	LastResult   bool    `json:"last_result"`
	MistakeTimes int     `json:"mistake_times"`
	Stage        string  `json:"stage"` // "learning" | "reviewing" | "mastered"
	LastReviewAt string  `json:"last_review_at"`
	NextReviewAt string  `json:"next_review_at"`
}

type StudentDetail struct {
	ID           int64                  `json:"id"`
	Username     string                 `json:"username"`
	Name         string                 `json:"name"`
	Records      []StudentRecordDetail  `json:"records"`
	Mistakes     []StudentMistakeDetail `json:"mistakes"`
	StudiedWords []StudentStudiedWord   `json:"studied_words"`
}

type CreateAutoDailyTaskRequest struct {
	StudentIDs     []int64 `json:"student_ids"`
	TitlePrefix    string  `json:"title_prefix"`
	WordCount      int     `json:"word_count"`
	POS            string  `json:"pos"`
	Source         string  `json:"source"`
	Difficulty     string  `json:"difficulty"`
	ExcludeStudied *bool   `json:"exclude_studied"`
	Timezone       string  `json:"timezone"`
}

type ToggleAutoDailyTaskRequest struct {
	IsActive bool `json:"is_active"`
}

type AutoDailyTaskItem struct {
	ID                int64  `json:"id"`
	StudentID         int64  `json:"student_id"`
	StudentName       string `json:"student_name"`
	TitlePrefix       string `json:"title_prefix"`
	WordCount         int    `json:"word_count"`
	POS               string `json:"pos"`
	Source            string `json:"source"`
	Difficulty        string `json:"difficulty"`
	ExcludeStudied    bool   `json:"exclude_studied"`
	Timezone          string `json:"timezone"`
	IsActive          bool   `json:"is_active"`
	LastGeneratedDate string `json:"last_generated_date"`
	CreatedAt         string `json:"created_at"`
}
