package study

import (
	"database/sql"
	"testing"
	"time"

	"wordrec/common/timeutil"

	_ "modernc.org/sqlite"
)

func TestComputeNextMemoryProgression(t *testing.T) {
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	st := DefaultMemoryState(now)

	// 1st correct -> 1 day
	st = ComputeNextMemory(st, true, now)
	if st.Reps != 1 || st.IntervalDays != 1.0 {
		t.Fatalf("after 1st correct: got reps=%d interval=%v, want 1, 1.0", st.Reps, st.IntervalDays)
	}
	if stage := MemoryStage(st.Reps, st.IntervalDays, true); stage != StageReviewing {
		t.Fatalf("stage mismatch: got %s, want %s", stage, StageReviewing)
	}

	// 2nd correct -> 3 days
	st = ComputeNextMemory(st, true, now.Add(24*time.Hour))
	if st.Reps != 2 || st.IntervalDays != 3.0 {
		t.Fatalf("after 2nd correct: got reps=%d interval=%v, want 2, 3.0", st.Reps, st.IntervalDays)
	}

	// 3rd correct -> 7 days
	st = ComputeNextMemory(st, true, now.Add(4*24*time.Hour))
	if st.Reps != 3 || st.IntervalDays != 7.0 {
		t.Fatalf("after 3rd correct: got reps=%d interval=%v, want 3, 7.0", st.Reps, st.IntervalDays)
	}

	// 4th correct -> >7 days
	st = ComputeNextMemory(st, true, now.Add(11*24*time.Hour))
	if st.Reps != 4 || st.IntervalDays <= 14.0 {
		t.Fatalf("after 4th correct: got reps=%d interval=%v, want reps=4 interval>14", st.Reps, st.IntervalDays)
	}

	// 5th correct -> mastered (>= 21 days)
	st = ComputeNextMemory(st, true, now.Add(30*24*time.Hour))
	if stage := MemoryStage(st.Reps, st.IntervalDays, true); stage != StageMastered {
		t.Fatalf("expected mastered stage, got %s (interval=%v)", stage, st.IntervalDays)
	}

	// Lapse resets reps and schedules 10-minute re-review
	prevEase := st.Ease
	st = ComputeNextMemory(st, false, now.Add(60*24*time.Hour))
	if st.Reps != 0 || st.Lapses != 1 {
		t.Fatalf("after lapse: got reps=%d lapses=%d, want 0, 1", st.Reps, st.Lapses)
	}
	if st.Ease >= prevEase {
		t.Fatalf("expected ease to drop after lapse: before=%v after=%v", prevEase, st.Ease)
	}
	if st.IntervalDays > 0.02 {
		t.Fatalf("expected short relearn interval, got %v days", st.IntervalDays)
	}
	if stage := MemoryStage(st.Reps, st.IntervalDays, true); stage != StageLearning {
		t.Fatalf("expected learning stage after lapse, got %s", stage)
	}

	// Recovery after lapse uses shorter first interval (0.5d)
	st = ComputeNextMemory(st, true, now.Add(60*24*time.Hour+15*time.Minute))
	if st.IntervalDays != 0.5 {
		t.Fatalf("expected 0.5d recovery interval, got %v", st.IntervalDays)
	}
}

func TestEstimateRetentionDecay(t *testing.T) {
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	st := ComputeNextMemory(DefaultMemoryState(now), true, now)

	r0 := EstimateRetention(st, now)
	r1 := EstimateRetention(st, now.Add(24*time.Hour))
	r3 := EstimateRetention(st, now.Add(72*time.Hour))

	if r0 != 100 {
		t.Fatalf("expected 100%% retention immediately, got %d", r0)
	}
	if !(r1 < r0 && r3 < r1 && r3 > 0) {
		t.Fatalf("expected monotonic decay 100 > r1 > r3 > 0, got r0=%d r1=%d r3=%d", r0, r1, r3)
	}
}

func openTestStudyDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	schema := `
CREATE TABLE users (id INTEGER PRIMARY KEY AUTOINCREMENT, username TEXT UNIQUE, name TEXT);
CREATE TABLE words (id INTEGER PRIMARY KEY AUTOINCREMENT, word TEXT UNIQUE, trans TEXT, pos TEXT, created_at TEXT);
CREATE TABLE study_records (id INTEGER PRIMARY KEY AUTOINCREMENT, uid INTEGER, range TEXT, cc INTEGER, ic INTEGER, created_at TEXT);
CREATE TABLE mistake_book (id INTEGER PRIMARY KEY AUTOINCREMENT, uid INTEGER, wid INTEGER, times INTEGER, created_at TEXT, updated_at TEXT, UNIQUE(uid, wid));
CREATE TABLE word_memory (
	uid INTEGER NOT NULL,
	wid INTEGER NOT NULL,
	reps INTEGER NOT NULL DEFAULT 0,
	interval_days REAL NOT NULL DEFAULT 0,
	ease REAL NOT NULL DEFAULT 2.5,
	lapses INTEGER NOT NULL DEFAULT 0,
	stability REAL NOT NULL DEFAULT 0.5,
	last_result INTEGER NOT NULL DEFAULT 0,
	last_review_at TEXT NOT NULL,
	next_review_at TEXT NOT NULL,
	PRIMARY KEY (uid, wid)
);
`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	now := time.Now().UTC().Format(timeutil.Format)
	_, _ = db.Exec(`INSERT INTO users(id, username, name) VALUES (1, 'stu1', 'Student 1')`)
	_, _ = db.Exec(`INSERT INTO words(id, word, trans, pos, created_at) VALUES
		(1, 'abandon', 'v. 放弃', 'v.', ?),
		(2, 'ability', 'n. 能力', 'n.', ?),
		(3, 'accurate', 'adj. 准确的', 'adj.', ?),
		(4, 'achieve', 'v. 达到', 'v.', ?)`, now, now, now, now)
	return db
}

func TestSmartSessionAndForgettingCurve(t *testing.T) {
	db := openTestStudyDB(t)
	defer db.Close()
	svc := NewService(db)

	// Mark word 2 as overdue so smart session must return it first.
	past := time.Now().UTC().Add(-2 * time.Hour).Format(timeutil.Format)
	last := time.Now().UTC().Add(-26 * time.Hour).Format(timeutil.Format)
	if _, err := db.Exec(`
		INSERT INTO word_memory(uid, wid, reps, interval_days, ease, lapses, stability, last_result, last_review_at, next_review_at)
		VALUES (1, 2, 1, 1.0, 2.5, 0, 2.8, 1, ?, ?)
	`, last, past); err != nil {
		t.Fatalf("insert overdue memory: %v", err)
	}

	// Answer word 1 wrong -> creates mistake_book entry + learning memory state.
	ans, err := svc.RecordSingleAnswer(1, SingleAnswerRequest{
		Range:   "智能遗忘曲线复习",
		WID:     1,
		Correct: false,
	})
	if err != nil {
		t.Fatalf("RecordSingleAnswer: %v", err)
	}
	if ans.MemoryStage != StageLearning {
		t.Fatalf("expected learning stage after wrong answer, got %s", ans.MemoryStage)
	}

	sess, err := svc.BuildSession(1, "smart", 4)
	if err != nil {
		t.Fatalf("BuildSession: %v", err)
	}
	if len(sess.Words) != 4 {
		t.Fatalf("expected 4 words, got %d", len(sess.Words))
	}
	if sess.Words[0].ID != 2 {
		t.Fatalf("expected overdue word id=2 first, got id=%d", sess.Words[0].ID)
	}

	fc, err := svc.ForgettingCurve(1)
	if err != nil {
		t.Fatalf("ForgettingCurve: %v", err)
	}
	if fc.DueCount != 1 {
		t.Fatalf("expected 1 due word, got %d", fc.DueCount)
	}
	if fc.LearningCount != 1 || fc.ReviewingCount != 1 || fc.NewCount != 2 {
		t.Fatalf("unexpected counts: learning=%d reviewing=%d new=%d", fc.LearningCount, fc.ReviewingCount, fc.NewCount)
	}
	if len(fc.CurvePoints) != 7 {
		t.Fatalf("expected 7 curve points, got %d", len(fc.CurvePoints))
	}

	mistakes, err := svc.ListMistakes(1, "")
	if err != nil {
		t.Fatalf("ListMistakes: %v", err)
	}
	if len(mistakes) != 1 || mistakes[0].WID != 1 {
		t.Fatalf("expected word 1 in mistakes, got %+v", mistakes)
	}
}

func TestSpotCheckModeAndSmartInjection(t *testing.T) {
	db := openTestStudyDB(t)
	defer db.Close()
	svc := NewService(db)

	// Add 2 more unlearned words so smart mode has >= 4 primary words.
	now := time.Now().UTC().Format(timeutil.Format)
	_, _ = db.Exec(`INSERT INTO words(id, word, trans, pos, created_at) VALUES
		(5, 'adapt', 'v. 适应', 'v.', ?),
		(6, 'adequate', 'adj. 足够的', 'adj.', ?)`, now, now)

	// Mark word 4 as mastered (not due yet, reviewed 10 days ago).
	future := time.Now().UTC().Add(15 * 24 * time.Hour).Format(timeutil.Format)
	last := time.Now().UTC().Add(-10 * 24 * time.Hour).Format(timeutil.Format)
	if _, err := db.Exec(`
		INSERT INTO word_memory(uid, wid, reps, interval_days, ease, lapses, stability, last_result, last_review_at, next_review_at)
		VALUES (1, 4, 5, 25.0, 2.6, 0, 70.0, 1, ?, ?)
	`, last, future); err != nil {
		t.Fatalf("insert mastered word: %v", err)
	}

	// Dedicated spotcheck mode should return only word 4 and mark IsSpotCheck=true.
	spotSess, err := svc.BuildSession(1, "spotcheck", 10)
	if err != nil {
		t.Fatalf("BuildSession(spotcheck): %v", err)
	}
	if len(spotSess.Words) != 1 || spotSess.Words[0].ID != 4 || !spotSess.Words[0].IsSpotCheck {
		t.Fatalf("expected only mastered word 4 with IsSpotCheck=true, got %+v", spotSess.Words)
	}

	// Smart mode with limit=4 (4 primary words) should inject mastered word 4 as spot-check.
	smartSess, err := svc.BuildSession(1, "smart", 4)
	if err != nil {
		t.Fatalf("BuildSession(smart): %v", err)
	}
	foundSpot := false
	for _, w := range smartSess.Words {
		if w.ID == 4 && w.IsSpotCheck {
			foundSpot = true
			break
		}
	}
	if !foundSpot {
		t.Fatalf("expected smart session to inject word 4 as spot-check, got %+v", smartSess.Words)
	}
}
