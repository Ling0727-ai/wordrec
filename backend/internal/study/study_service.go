package study

import (
	"database/sql"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"wordrec/common/timeutil"
)

type Service struct {
	db         *sql.DB
	onOverview func(uid int64)
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// SetOverviewHook registers an optional callback run when loading a student's overview (e.g. auto daily task generation).
func (s *Service) SetOverviewHook(fn func(uid int64)) {
	s.onOverview = fn
}

func parseTimeUTC(raw string) time.Time {
	if raw == "" {
		return time.Time{}
	}
	if t, err := time.Parse(timeutil.Format, raw); err == nil {
		return t.UTC()
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.UTC()
	}
	return time.Time{}
}

func (s *Service) updateWordMemoryTx(tx *sql.Tx, uid, wid int64, correct bool, now time.Time) (MemoryState, error) {
	prev := DefaultMemoryState(now)
	var lastReviewRaw, nextReviewRaw string
	err := tx.QueryRow(`
		SELECT reps, interval_days, ease, lapses, stability, last_result, last_review_at, next_review_at
		FROM word_memory
		WHERE uid = ? AND wid = ?
	`, uid, wid).Scan(
		&prev.Reps,
		&prev.IntervalDays,
		&prev.Ease,
		&prev.Lapses,
		&prev.Stability,
		&prev.LastResult,
		&lastReviewRaw,
		&nextReviewRaw,
	)
	if err != nil && err != sql.ErrNoRows {
		return MemoryState{}, err
	}
	if err == nil {
		prev.LastReviewAt = parseTimeUTC(lastReviewRaw)
		prev.NextReviewAt = parseTimeUTC(nextReviewRaw)
	}

	next := ComputeNextMemory(prev, correct, now)
	lastStr := next.LastReviewAt.UTC().Format(timeutil.Format)
	nextStr := next.NextReviewAt.UTC().Format(timeutil.Format)

	_, err = tx.Exec(`
		INSERT INTO word_memory(uid, wid, reps, interval_days, ease, lapses, stability, last_result, last_review_at, next_review_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(uid, wid) DO UPDATE SET
			reps = excluded.reps,
			interval_days = excluded.interval_days,
			ease = excluded.ease,
			lapses = excluded.lapses,
			stability = excluded.stability,
			last_result = excluded.last_result,
			last_review_at = excluded.last_review_at,
			next_review_at = excluded.next_review_at
	`, uid, wid, next.Reps, next.IntervalDays, next.Ease, next.Lapses, next.Stability, next.LastResult, lastStr, nextStr)
	if err != nil {
		return MemoryState{}, err
	}
	return next, nil
}

func (s *Service) Overview(uid int64) (StudentOverview, error) {
	if s.onOverview != nil {
		s.onOverview(uid)
	}
	var ov StudentOverview
	now := time.Now().UTC()
	nowStr := now.Format(timeutil.Format)

	_ = s.db.QueryRow(`SELECT COUNT(1) FROM words`).Scan(&ov.TotalWords)
	_ = s.db.QueryRow(`SELECT COUNT(1) FROM mistake_book WHERE uid = ?`, uid).Scan(&ov.MistakeCount)
	_ = s.db.QueryRow(`SELECT COUNT(1) FROM word_memory WHERE uid = ? AND next_review_at <= ?`, uid, nowStr).Scan(&ov.DueCount)
	todayPrefix := now.Format("2006-01-02") + "%"
	_ = s.db.QueryRow(`SELECT COUNT(1) FROM word_memory WHERE uid = ? AND last_review_at LIKE ?`, uid, todayPrefix).Scan(&ov.TodayStudied)
	_ = s.db.QueryRow(
		`SELECT COALESCE(SUM(cc),0), COALESCE(SUM(ic),0), COUNT(1) FROM study_records WHERE uid = ?`,
		uid,
	).Scan(&ov.TotalCorrect, &ov.TotalWrong, &ov.SessionCount)

	// Calculate consecutive study streak days (UTC date buckets from study_records + word_memory).
	dateSet := make(map[string]struct{})
	drows, derr := s.db.Query(`
		SELECT DISTINCT substr(created_at, 1, 10) FROM study_records WHERE uid = ?
		UNION
		SELECT DISTINCT substr(last_review_at, 1, 10) FROM word_memory WHERE uid = ?
	`, uid, uid)
	if derr == nil {
		for drows.Next() {
			var ds string
			if err := drows.Scan(&ds); err == nil && len(ds) == 10 {
				dateSet[ds] = struct{}{}
			}
		}
		_ = drows.Close()
	}
	streak := 0
	cursor := now
	if _, ok := dateSet[cursor.Format("2006-01-02")]; !ok {
		cursor = cursor.AddDate(0, 0, -1)
	}
	for {
		if _, ok := dateSet[cursor.Format("2006-01-02")]; !ok {
			break
		}
		streak++
		cursor = cursor.AddDate(0, 0, -1)
	}
	ov.StreakDays = streak

	// Average current retention across studied words.
	mrows, err := s.db.Query(`
		SELECT reps, interval_days, ease, lapses, stability, last_result, last_review_at, next_review_at
		FROM word_memory
		WHERE uid = ?
	`, uid)
	if err == nil {
		sumRet := 0
		cnt := 0
		for mrows.Next() {
			var st MemoryState
			var lastRaw, nextRaw string
			if err := mrows.Scan(&st.Reps, &st.IntervalDays, &st.Ease, &st.Lapses, &st.Stability, &st.LastResult, &lastRaw, &nextRaw); err == nil {
				st.LastReviewAt = parseTimeUTC(lastRaw)
				st.NextReviewAt = parseTimeUTC(nextRaw)
				sumRet += EstimateRetention(st, now)
				cnt++
			}
		}
		_ = mrows.Close()
		if cnt > 0 {
			ov.AvgRetention = sumRet / cnt
		}
	}

	ov.Assignments = make([]StudentAssignment, 0)
	arows, err := s.db.Query(`
		SELECT
			a.id,
			a.title,
			u.name,
			COALESCE(a.due_date, ''),
			COUNT(aw.wid),
			COALESCE(SUM(CASE WHEN wm.wid IS NOT NULL THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN wm.wid IS NOT NULL AND wm.last_result = 1 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN wm.wid IS NOT NULL AND wm.last_result = 0 THEN 1 ELSE 0 END), 0),
			a.created_at
		FROM assignments a
		INNER JOIN users u ON u.id = a.teacher_id
		LEFT JOIN assignment_words aw ON aw.assignment_id = a.id
		LEFT JOIN word_memory wm ON wm.wid = aw.wid AND wm.uid = a.student_id
		WHERE a.student_id = ?
		GROUP BY a.id
		ORDER BY a.created_at DESC
		LIMIT 20
	`, uid)
	if err == nil {
		today := now.Format("2006-01-02")
		for arows.Next() {
			var a StudentAssignment
			if err := arows.Scan(
				&a.ID, &a.Title, &a.TeacherName, &a.DueDate,
				&a.WordCount, &a.DoneCount, &a.CorrectCount, &a.WrongCount, &a.CreatedAt,
			); err == nil {
				if a.WordCount > 0 {
					a.CompletionPct = (a.DoneCount * 100) / a.WordCount
					if a.CompletionPct > 100 {
						a.CompletionPct = 100
					}
					switch {
					case a.DoneCount >= a.WordCount:
						a.Status = "completed"
					case a.DoneCount > 0:
						a.Status = "in_progress"
					default:
						a.Status = "not_started"
					}
				} else {
					a.Status = "not_started"
				}
				a.IsOverdue = a.DueDate != "" && a.DueDate < today && a.Status != "completed"
				ov.Assignments = append(ov.Assignments, a)
			}
		}
		_ = arows.Close()
	}

	ov.RecentRecords = make([]RecordSummary, 0)
	rrows, err := s.db.Query(`
		SELECT id, range, cc, ic, created_at
		FROM study_records
		WHERE uid = ?
		ORDER BY created_at DESC, id DESC
		LIMIT 10
	`, uid)
	if err == nil {
		for rrows.Next() {
			var r RecordSummary
			if err := rrows.Scan(&r.ID, &r.Range, &r.CC, &r.IC, &r.CreatedAt); err == nil {
				ov.RecentRecords = append(ov.RecentRecords, r)
			}
		}
		_ = rrows.Close()
	}
	return ov, nil
}

// ForgettingCurve computes memory stage counts, a 7-day forecast curve, and the most urgent due words.
func (s *Service) ForgettingCurve(uid int64) (ForgettingCurveSummary, error) {
	now := time.Now().UTC()
	var totalWords int
	_ = s.db.QueryRow(`SELECT COUNT(1) FROM words`).Scan(&totalWords)

	rows, err := s.db.Query(`
		SELECT wm.wid, w.word, w.trans, w.pos,
		       wm.reps, wm.interval_days, wm.ease, wm.lapses, wm.stability,
		       wm.last_result, wm.last_review_at, wm.next_review_at
		FROM word_memory wm
		INNER JOIN words w ON w.id = wm.wid
		WHERE wm.uid = ?
		ORDER BY wm.next_review_at ASC
	`, uid)
	if err != nil {
		return ForgettingCurveSummary{}, err
	}
	defer rows.Close()

	type memRow struct {
		wid   int64
		word  string
		trans string
		pos   string
		st    MemoryState
	}

	studied := make([]memRow, 0)
	out := ForgettingCurveSummary{
		CurvePoints: make([]CurvePoint, 0, 7),
		DueWords:    make([]DueWordItem, 0, 10),
	}

	sumRetNow := 0
	for rows.Next() {
		var mr memRow
		var lastRaw, nextRaw string
		if err := rows.Scan(
			&mr.wid, &mr.word, &mr.trans, &mr.pos,
			&mr.st.Reps, &mr.st.IntervalDays, &mr.st.Ease, &mr.st.Lapses, &mr.st.Stability,
			&mr.st.LastResult, &lastRaw, &nextRaw,
		); err != nil {
			return ForgettingCurveSummary{}, err
		}
		mr.st.LastReviewAt = parseTimeUTC(lastRaw)
		mr.st.NextReviewAt = parseTimeUTC(nextRaw)
		studied = append(studied, mr)

		stage := MemoryStage(mr.st.Reps, mr.st.IntervalDays, true)
		switch stage {
		case StageLearning:
			out.LearningCount++
		case StageReviewing:
			out.ReviewingCount++
		case StageMastered:
			out.MasteredCount++
		}

		ret := EstimateRetention(mr.st, now)
		sumRetNow += ret

		isDue := !mr.st.NextReviewAt.After(now)
		if isDue {
			out.DueCount++
		}
		if len(out.DueWords) < 10 && isDue {
			out.DueWords = append(out.DueWords, DueWordItem{
				WID:          mr.wid,
				Word:         mr.word,
				Trans:        mr.trans,
				POS:          mr.pos,
				MemoryStage:  stage,
				Retention:    ret,
				IntervalDays: mr.st.IntervalDays,
				Lapses:       mr.st.Lapses,
				NextReviewAt: nextRaw,
				IsOverdue:    mr.st.NextReviewAt.Before(now),
			})
		}
	}

	out.NewCount = totalWords - len(studied)
	if out.NewCount < 0 {
		out.NewCount = 0
	}
	if len(studied) > 0 {
		out.AvgRetention = sumRetNow / len(studied)
	}

	// Build 7-day forecast points (today through +6 days).
	labels := []string{"今天", "+1天", "+2天", "+3天", "+4天", "+5天", "+6天"}
	endOfToday := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, time.UTC)
	for d := 0; d < 7; d++ {
		at := now.Add(time.Duration(d) * 24 * time.Hour)
		dayEnd := endOfToday.Add(time.Duration(d) * 24 * time.Hour)
		dueByDay := 0
		sumRet := 0
		for _, mr := range studied {
			if d == 0 {
				if !mr.st.NextReviewAt.After(now) {
					dueByDay++
				}
			} else {
				prevEnd := endOfToday.Add(time.Duration(d-1) * 24 * time.Hour)
				if mr.st.NextReviewAt.After(prevEnd) && !mr.st.NextReviewAt.After(dayEnd) {
					dueByDay++
				}
			}
			sumRet += EstimateRetention(mr.st, at)
		}
		avgRet := 0
		if len(studied) > 0 {
			avgRet = sumRet / len(studied)
		}
		out.CurvePoints = append(out.CurvePoints, CurvePoint{
			DayOffset:    d,
			Label:        labels[d],
			DueCount:     dueByDay,
			AvgRetention: avgRet,
		})
	}

	return out, nil
}

// BuildSession creates a practice session supporting mode=smart|spotcheck|all|mistakes|assigned|assignment:<id>
func (s *Service) BuildSession(uid int64, mode string, limit int) (SessionResult, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	mode = strings.TrimSpace(mode)
	if mode == "" {
		mode = "all"
	}

	now := time.Now().UTC()
	nowStr := now.Format(timeutil.Format)

	var rows *sql.Rows
	var err error
	rangeLabel := "全部词库"

	baseSelect := `
		SELECT w.id, w.word, w.trans, w.pos, COALESCE(m.times, 0),
		       COALESCE(wm.reps, 0), COALESCE(wm.interval_days, 0), COALESCE(wm.ease, 2.5),
		       COALESCE(wm.lapses, 0), COALESCE(wm.stability, 0.5), COALESCE(wm.last_result, 0),
		       COALESCE(wm.last_review_at, ''), COALESCE(wm.next_review_at, '')
	`

	switch {
	case mode == "spotcheck":
		rangeLabel = "抽查已背会单词"
		rows, err = s.db.Query(baseSelect+`
			FROM word_memory wm
			INNER JOIN words w ON w.id = wm.wid
			LEFT JOIN mistake_book m ON m.wid = w.id AND m.uid = wm.uid
			WHERE wm.uid = ? AND wm.reps >= 1 AND wm.last_result = 1
			ORDER BY
				CASE
					WHEN wm.interval_days >= 21 THEN 0
					WHEN wm.interval_days >= 3 THEN 1
					ELSE 2
				END ASC,
				wm.last_review_at ASC
			LIMIT ?
		`, uid, limit)
	case mode == "smart":
		rangeLabel = "智能遗忘曲线复习"
		// Prioritize: (0) due/overdue words -> (1) unlearned new words -> (2) future review words
		rows, err = s.db.Query(baseSelect+`
			FROM words w
			LEFT JOIN mistake_book m ON m.wid = w.id AND m.uid = ?
			LEFT JOIN word_memory wm ON wm.wid = w.id AND wm.uid = ?
			ORDER BY
				CASE
					WHEN wm.wid IS NOT NULL AND wm.next_review_at <= ? THEN 0
					WHEN wm.wid IS NULL THEN 1
					ELSE 2
				END ASC,
				CASE
					WHEN wm.wid IS NOT NULL AND wm.next_review_at <= ? THEN wm.next_review_at
					ELSE ''
				END ASC,
				CASE WHEN wm.wid IS NULL THEN COALESCE(m.times, 0) ELSE 0 END DESC,
				CASE WHEN wm.wid IS NOT NULL AND wm.next_review_at > ? THEN wm.next_review_at ELSE '' END ASC,
				RANDOM()
			LIMIT ?
		`, uid, uid, nowStr, nowStr, nowStr, limit)
	case mode == "mistakes":
		rangeLabel = "错题本复习"
		rows, err = s.db.Query(baseSelect+`
			FROM mistake_book m
			INNER JOIN words w ON w.id = m.wid
			LEFT JOIN word_memory wm ON wm.wid = w.id AND wm.uid = ?
			WHERE m.uid = ?
			ORDER BY
				CASE WHEN wm.wid IS NOT NULL AND wm.next_review_at <= ? THEN 0 ELSE 1 END ASC,
				m.times DESC,
				m.updated_at DESC
			LIMIT ?
		`, uid, uid, nowStr, limit)
	case mode == "assigned":
		rangeLabel = "老师分配词汇"
		rows, err = s.db.Query(`
			SELECT DISTINCT w.id, w.word, w.trans, w.pos, COALESCE(m.times, 0),
			       COALESCE(wm.reps, 0), COALESCE(wm.interval_days, 0), COALESCE(wm.ease, 2.5),
			       COALESCE(wm.lapses, 0), COALESCE(wm.stability, 0.5), COALESCE(wm.last_result, 0),
			       COALESCE(wm.last_review_at, ''), COALESCE(wm.next_review_at, '')
			FROM assignment_words aw
			INNER JOIN assignments a ON a.id = aw.assignment_id
			INNER JOIN words w ON w.id = aw.wid
			LEFT JOIN mistake_book m ON m.wid = w.id AND m.uid = ?
			LEFT JOIN word_memory wm ON wm.wid = w.id AND wm.uid = ?
			WHERE a.student_id = ?
			ORDER BY w.id ASC
			LIMIT ?
		`, uid, uid, uid, limit)
	case strings.HasPrefix(mode, "assignment:"):
		aidStr := strings.TrimPrefix(mode, "assignment:")
		aid, convErr := strconv.ParseInt(aidStr, 10, 64)
		if convErr != nil {
			return SessionResult{}, fmt.Errorf("无效的任务 ID")
		}
		var title string
		_ = s.db.QueryRow(`SELECT title FROM assignments WHERE id = ? AND student_id = ?`, aid, uid).Scan(&title)
		if title != "" {
			rangeLabel = "任务: " + title
		} else {
			rangeLabel = fmt.Sprintf("任务 #%d", aid)
		}
		rows, err = s.db.Query(baseSelect+`
			FROM assignment_words aw
			INNER JOIN assignments a ON a.id = aw.assignment_id
			INNER JOIN words w ON w.id = aw.wid
			LEFT JOIN mistake_book m ON m.wid = w.id AND m.uid = ?
			LEFT JOIN word_memory wm ON wm.wid = w.id AND wm.uid = ?
			WHERE a.id = ? AND a.student_id = ?
			ORDER BY w.id ASC
			LIMIT ?
		`, uid, uid, aid, uid, limit)
	default:
		rangeLabel = "词库练习"
		rows, err = s.db.Query(baseSelect+`
			FROM words w
			LEFT JOIN mistake_book m ON m.wid = w.id AND m.uid = ?
			LEFT JOIN word_memory wm ON wm.wid = w.id AND wm.uid = ?
			ORDER BY RANDOM()
			LIMIT ?
		`, uid, uid, limit)
	}
	if err != nil {
		return SessionResult{}, err
	}

	words := make([]SessionWord, 0)
	for rows.Next() {
		var w SessionWord
		var st MemoryState
		var lastRaw, nextRaw string
		if err := rows.Scan(
			&w.ID, &w.Word, &w.Trans, &w.POS, &w.MistakeTimes,
			&st.Reps, &st.IntervalDays, &st.Ease, &st.Lapses, &st.Stability, &st.LastResult,
			&lastRaw, &nextRaw,
		); err != nil {
			_ = rows.Close()
			return SessionResult{}, err
		}
		hasMem := lastRaw != ""
		w.Reps = st.Reps
		w.Lapses = st.Lapses
		w.IntervalDays = st.IntervalDays
		w.NextReviewAt = nextRaw
		w.MemoryStage = MemoryStage(st.Reps, st.IntervalDays, hasMem)
		if hasMem {
			st.LastReviewAt = parseTimeUTC(lastRaw)
			st.NextReviewAt = parseTimeUTC(nextRaw)
			w.Retention = EstimateRetention(st, now)
		}
		words = append(words, w)
	}
	_ = rows.Close()

	// In smart mode, mix in a few previously learned/mastered words as anti-guess spot-checks.
	if mode == "smart" && len(words) >= 4 {
		spotQuota := len(words) / 6
		if spotQuota < 1 {
			spotQuota = 1
		}
		if spotQuota > 3 {
			spotQuota = 3
		}
		existingIDs := make(map[int64]struct{}, len(words))
		for _, w := range words {
			existingIDs[w.ID] = struct{}{}
		}
		srows, serr := s.db.Query(baseSelect+`
			FROM word_memory wm
			INNER JOIN words w ON w.id = wm.wid
			LEFT JOIN mistake_book m ON m.wid = w.id AND m.uid = wm.uid
			WHERE wm.uid = ? AND wm.reps >= 1 AND wm.last_result = 1 AND wm.next_review_at > ?
			ORDER BY
				CASE
					WHEN wm.interval_days >= 21 THEN 0
					WHEN wm.interval_days >= 3 THEN 1
					ELSE 2
				END ASC,
				wm.last_review_at ASC
			LIMIT ?
		`, uid, nowStr, spotQuota+len(existingIDs))
		if serr == nil {
			rngSpot := rand.New(rand.NewSource(time.Now().UnixNano()))
			added := 0
			for srows.Next() && added < spotQuota {
				var w SessionWord
				var st MemoryState
				var lastRaw, nextRaw string
				if err := srows.Scan(
					&w.ID, &w.Word, &w.Trans, &w.POS, &w.MistakeTimes,
					&st.Reps, &st.IntervalDays, &st.Ease, &st.Lapses, &st.Stability, &st.LastResult,
					&lastRaw, &nextRaw,
				); err != nil {
					continue
				}
				if _, dup := existingIDs[w.ID]; dup {
					continue
				}
				hasMem := lastRaw != ""
				w.Reps = st.Reps
				w.Lapses = st.Lapses
				w.IntervalDays = st.IntervalDays
				w.NextReviewAt = nextRaw
				w.MemoryStage = MemoryStage(st.Reps, st.IntervalDays, hasMem)
				w.IsSpotCheck = true
				if hasMem {
					st.LastReviewAt = parseTimeUTC(lastRaw)
					st.NextReviewAt = parseTimeUTC(nextRaw)
					w.Retention = EstimateRetention(st, now)
				}
				// Insert after the first word so urgent due words remain at the front.
				insertAt := 1 + rngSpot.Intn(len(words))
				if insertAt > len(words) {
					insertAt = len(words)
				}
				words = append(words, SessionWord{})
				copy(words[insertAt+1:], words[insertAt:])
				words[insertAt] = w
				existingIDs[w.ID] = struct{}{}
				added++
			}
			_ = srows.Close()
		}
	}

	// For dedicated spotcheck mode, mark every returned word as a spot-check.
	if mode == "spotcheck" {
		for i := range words {
			words[i].IsSpotCheck = true
		}
	}

	// Build distractor pool of translations.
	pool := make([]string, 0, 60)
	prows, err := s.db.Query(`SELECT trans FROM words ORDER BY RANDOM() LIMIT 80`)
	if err == nil {
		for prows.Next() {
			var tr string
			if err := prows.Scan(&tr); err == nil && tr != "" {
				pool = append(pool, tr)
			}
		}
		_ = prows.Close()
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := range words {
		opts := []string{words[i].Trans}
		seen := map[string]struct{}{words[i].Trans: {}}
		for _, cand := range pool {
			if len(opts) >= 4 {
				break
			}
			if _, ok := seen[cand]; ok {
				continue
			}
			seen[cand] = struct{}{}
			opts = append(opts, cand)
		}
		rng.Shuffle(len(opts), func(a, b int) { opts[a], opts[b] = opts[b], opts[a] })
		words[i].Options = opts
	}

	return SessionResult{
		Range: rangeLabel,
		Words: words,
	}, nil
}

// RecordSingleAnswer persists a single answer immediately into study_records, mistake_book, and word_memory.
func (s *Service) RecordSingleAnswer(uid int64, req SingleAnswerRequest) (SingleAnswerResult, error) {
	if req.WID <= 0 {
		return SingleAnswerResult{}, fmt.Errorf("无效的单词 ID")
	}
	rangeText := strings.TrimSpace(req.Range)
	if rangeText == "" {
		rangeText = "词库练习"
	}
	ccDelta, icDelta := 0, 0
	if req.Correct {
		ccDelta = 1
	} else {
		icDelta = 1
	}
	nowTime := time.Now().UTC()
	now := nowTime.Format(timeutil.Format)

	tx, err := s.db.Begin()
	if err != nil {
		return SingleAnswerResult{}, err
	}
	defer tx.Rollback()

	if !req.Correct {
		if _, err := tx.Exec(`
			INSERT INTO mistake_book(uid, wid, times, created_at, updated_at)
			VALUES (?, ?, 1, ?, ?)
			ON CONFLICT(uid, wid) DO UPDATE SET
				times = times + 1,
				updated_at = excluded.updated_at
		`, uid, req.WID, now, now); err != nil {
			return SingleAnswerResult{}, err
		}
	}

	nextMem, err := s.updateWordMemoryTx(tx, uid, req.WID, req.Correct, nowTime)
	if err != nil {
		return SingleAnswerResult{}, err
	}

	recordID := req.RecordID
	if recordID > 0 {
		upd, err := tx.Exec(
			`UPDATE study_records SET cc = cc + ?, ic = ic + ? WHERE id = ? AND uid = ?`,
			ccDelta, icDelta, recordID, uid,
		)
		if err != nil {
			return SingleAnswerResult{}, err
		}
		if n, _ := upd.RowsAffected(); n == 0 {
			recordID = 0
		}
	}

	if recordID == 0 {
		res, err := tx.Exec(
			`INSERT INTO study_records(uid, range, cc, ic, created_at) VALUES (?, ?, ?, ?, ?)`,
			uid, rangeText, ccDelta, icDelta, now,
		)
		if err != nil {
			return SingleAnswerResult{}, err
		}
		recordID, err = res.LastInsertId()
		if err != nil {
			return SingleAnswerResult{}, err
		}
	}

	var out SingleAnswerResult
	out.RecordID = recordID
	out.MemoryStage = MemoryStage(nextMem.Reps, nextMem.IntervalDays, true)
	out.Retention = EstimateRetention(nextMem, nowTime)
	out.IntervalDays = nextMem.IntervalDays
	out.NextReviewAt = nextMem.NextReviewAt.UTC().Format(timeutil.Format)
	if err := tx.QueryRow(`SELECT cc, ic FROM study_records WHERE id = ?`, recordID).Scan(&out.CC, &out.IC); err != nil {
		return SingleAnswerResult{}, err
	}

	if err := tx.Commit(); err != nil {
		return SingleAnswerResult{}, err
	}
	return out, nil
}

func (s *Service) SubmitSession(uid int64, req SubmitSessionRequest) (RecordSummary, error) {
	if len(req.Answers) == 0 {
		return RecordSummary{}, fmt.Errorf("答题记录为空")
	}
	rangeText := strings.TrimSpace(req.Range)
	if rangeText == "" {
		rangeText = fmt.Sprintf("练习 %d 词", len(req.Answers))
	}

	cc := 0
	ic := 0
	nowTime := time.Now().UTC()
	now := nowTime.Format(timeutil.Format)

	tx, err := s.db.Begin()
	if err != nil {
		return RecordSummary{}, err
	}
	defer tx.Rollback()

	for _, ans := range req.Answers {
		if ans.Correct {
			cc++
		} else {
			ic++
			if _, err := tx.Exec(`
				INSERT INTO mistake_book(uid, wid, times, created_at, updated_at)
				VALUES (?, ?, 1, ?, ?)
				ON CONFLICT(uid, wid) DO UPDATE SET
					times = times + 1,
					updated_at = excluded.updated_at
			`, uid, ans.WID, now, now); err != nil {
				return RecordSummary{}, err
			}
		}
		if _, err := s.updateWordMemoryTx(tx, uid, ans.WID, ans.Correct, nowTime); err != nil {
			return RecordSummary{}, err
		}
	}

	res, err := tx.Exec(
		`INSERT INTO study_records(uid, range, cc, ic, created_at) VALUES (?, ?, ?, ?, ?)`,
		uid, rangeText, cc, ic, now,
	)
	if err != nil {
		return RecordSummary{}, err
	}
	id, _ := res.LastInsertId()

	if err := tx.Commit(); err != nil {
		return RecordSummary{}, err
	}
	return RecordSummary{
		ID:        id,
		Range:     rangeText,
		CC:        cc,
		IC:        ic,
		CreatedAt: now,
	}, nil
}

func (s *Service) ListMistakes(uid int64, query string) ([]MistakeItem, error) {
	now := time.Now().UTC()
	sqlStr := `
		SELECT m.id, m.wid, w.word, w.trans, w.pos, m.times, m.created_at, m.updated_at,
		       COALESCE(wm.reps, 0), COALESCE(wm.interval_days, 0), COALESCE(wm.ease, 2.5),
		       COALESCE(wm.lapses, 0), COALESCE(wm.stability, 0.5), COALESCE(wm.last_result, 0),
		       COALESCE(wm.last_review_at, ''), COALESCE(wm.next_review_at, '')
		FROM mistake_book m
		INNER JOIN words w ON w.id = m.wid
		LEFT JOIN word_memory wm ON wm.wid = m.wid AND wm.uid = m.uid
		WHERE m.uid = ?
	`
	args := []any{uid}
	if kw := strings.TrimSpace(query); kw != "" {
		like := "%" + kw + "%"
		sqlStr += " AND (w.word LIKE ? OR w.trans LIKE ?)"
		args = append(args, like, like)
	}
	sqlStr += " ORDER BY m.times DESC, m.updated_at DESC"

	rows, err := s.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]MistakeItem, 0)
	for rows.Next() {
		var it MistakeItem
		var st MemoryState
		var lastRaw, nextRaw string
		if err := rows.Scan(
			&it.ID, &it.WID, &it.Word, &it.Trans, &it.POS, &it.Times, &it.CreatedAt, &it.UpdatedAt,
			&st.Reps, &st.IntervalDays, &st.Ease, &st.Lapses, &st.Stability, &st.LastResult,
			&lastRaw, &nextRaw,
		); err != nil {
			return nil, err
		}
		hasMem := lastRaw != ""
		it.MemoryStage = MemoryStage(st.Reps, st.IntervalDays, hasMem)
		it.IntervalDays = st.IntervalDays
		it.NextReviewAt = nextRaw
		if hasMem {
			st.LastReviewAt = parseTimeUTC(lastRaw)
			st.NextReviewAt = parseTimeUTC(nextRaw)
			it.Retention = EstimateRetention(st, now)
			it.IsDue = !st.NextReviewAt.After(now)
		} else {
			it.IsDue = true
		}
		items = append(items, it)
	}
	return items, nil
}

func (s *Service) RemoveMistake(uid, wid int64) error {
	_, err := s.db.Exec(`DELETE FROM mistake_book WHERE uid = ? AND wid = ?`, uid, wid)
	return err
}
