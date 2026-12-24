package study

type SessionWord struct {
	ID           int64    `json:"id"`
	Word         string   `json:"word"`
	Trans        string   `json:"trans"`
	POS          string   `json:"pos"`
	Options      []string `json:"options"`
	MistakeTimes int      `json:"mistake_times"`
	MemoryStage  string   `json:"memory_stage"`
	Retention    int      `json:"retention"`
	IntervalDays float64  `json:"interval_days"`
	NextReviewAt string   `json:"next_review_at"`
	Reps         int      `json:"reps"`
	Lapses       int      `json:"lapses"`
	IsSpotCheck  bool     `json:"is_spot_check"`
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
	RecordID     int64   `json:"record_id"`
	CC           int     `json:"cc"`
	IC           int     `json:"ic"`
	MemoryStage  string  `json:"memory_stage"`
	Retention    int     `json:"retention"`
	IntervalDays float64 `json:"interval_days"`
	NextReviewAt string  `json:"next_review_at"`
}

type RecordSummary struct {
	ID        int64  `json:"id"`
	Range     string `json:"range"`
	CC        int    `json:"cc"`
	IC        int    `json:"ic"`
	CreatedAt string `json:"created_at"`
}

type MistakeItem struct {
	ID           int64   `json:"id"`
	WID          int64   `json:"wid"`
	Word         string  `json:"word"`
	Trans        string  `json:"trans"`
	POS          string  `json:"pos"`
	Times        int     `json:"times"`
	CreatedAt    string  `json:"created_at"`
	UpdatedAt    string  `json:"updated_at"`
	MemoryStage  string  `json:"memory_stage"`
	Retention    int     `json:"retention"`
	IntervalDays float64 `json:"interval_days"`
	NextReviewAt string  `json:"next_review_at"`
	IsDue        bool    `json:"is_due"`
}

type StudentAssignment struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	TeacherName   string `json:"teacher_name"`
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

type StudentOverview struct {
	TotalWords    int                 `json:"total_words"`
	MistakeCount  int                 `json:"mistake_count"`
	DueCount      int                 `json:"due_count"`
	TodayStudied  int                 `json:"today_studied"`
	StreakDays    int                 `json:"streak_days"`
	TotalCorrect  int                 `json:"total_correct"`
	TotalWrong    int                 `json:"total_wrong"`
	SessionCount  int                 `json:"session_count"`
	AvgRetention  int                 `json:"avg_retention"`
	Assignments   []StudentAssignment `json:"assignments"`
	RecentRecords []RecordSummary     `json:"recent_records"`
}

type CurvePoint struct {
	DayOffset    int    `json:"day_offset"`
	Label        string `json:"label"`
	DueCount     int    `json:"due_count"`
	AvgRetention int    `json:"avg_retention"`
}

type DueWordItem struct {
	WID          int64   `json:"wid"`
	Word         string  `json:"word"`
	Trans        string  `json:"trans"`
	POS          string  `json:"pos"`
	MemoryStage  string  `json:"memory_stage"`
	Retention    int     `json:"retention"`
	IntervalDays float64 `json:"interval_days"`
	Lapses       int     `json:"lapses"`
	NextReviewAt string  `json:"next_review_at"`
	IsOverdue    bool    `json:"is_overdue"`
}

type ForgettingCurveSummary struct {
	DueCount       int           `json:"due_count"`
	NewCount       int           `json:"new_count"`
	LearningCount  int           `json:"learning_count"`
	ReviewingCount int           `json:"reviewing_count"`
	MasteredCount  int           `json:"mastered_count"`
	AvgRetention   int           `json:"avg_retention"`
	CurvePoints    []CurvePoint  `json:"curve_points"`
	DueWords       []DueWordItem `json:"due_words"`
}
