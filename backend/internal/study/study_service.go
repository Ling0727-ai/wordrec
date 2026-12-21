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
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s *Service) Overview(uid int64) (StudentOverview, error) {
	var ov StudentOverview
	_ = s.db.QueryRow(`SELECT COUNT(1) FROM words`).Scan(&ov.TotalWords)
	_ = s.db.QueryRow(`SELECT COUNT(1) FROM mistake_book WHERE uid = ?`, uid).Scan(&ov.MistakeCount)
	_ = s.db.QueryRow(
		`SELECT COALESCE(SUM(cc),0), COALESCE(SUM(ic),0), COUNT(1) FROM study_records WHERE uid = ?`,
		uid,
	).Scan(&ov.TotalCorrect, &ov.TotalWrong, &ov.SessionCount)

	ov.Assignments = make([]StudentAssignment, 0)
	arows, err := s.db.Query(`
		SELECT a.id, a.title, u.name, COALESCE(a.due_date, ''), COUNT(aw.wid), a.created_at
		FROM assignments a
		INNER JOIN users u ON u.id = a.teacher_id
		LEFT JOIN assignment_words aw ON aw.assignment_id = a.id
		WHERE a.student_id = ?
		GROUP BY a.id
		ORDER BY a.created_at DESC
		LIMIT 20
	`, uid)
	if err == nil {
		defer arows.Close()
		for arows.Next() {
			var a StudentAssignment
			if err := arows.Scan(&a.ID, &a.Title, &a.TeacherName, &a.DueDate, &a.WordCount, &a.CreatedAt); err == nil {
				ov.Assignments = append(ov.Assignments, a)
			}
		}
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
		defer rrows.Close()
		for rrows.Next() {
			var r RecordSummary
			if err := rrows.Scan(&r.ID, &r.Range, &r.CC, &r.IC, &r.CreatedAt); err == nil {
				ov.RecentRecords = append(ov.RecentRecords, r)
			}
		}
	}
	return ov, nil
}

// BuildSession creates a practice session supporting mode=all|mistakes|assigned|assignment:<id>
func (s *Service) BuildSession(uid int64, mode string, limit int) (SessionResult, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	mode = strings.TrimSpace(mode)
	if mode == "" {
		mode = "all"
	}

	var rows *sql.Rows
	var err error
	rangeLabel := "全部词库"

	switch {
	case mode == "mistakes":
		rangeLabel = "错题本复习"
		rows, err = s.db.Query(`
			SELECT w.id, w.word, w.trans, w.pos, m.times
			FROM mistake_book m
			INNER JOIN words w ON w.id = m.wid
			WHERE m.uid = ?
			ORDER BY m.times DESC, m.updated_at DESC
			LIMIT ?
		`, uid, limit)
	case mode == "assigned":
		rangeLabel = "老师分配词汇"
		rows, err = s.db.Query(`
			SELECT DISTINCT w.id, w.word, w.trans, w.pos, COALESCE(m.times, 0)
			FROM assignment_words aw
			INNER JOIN assignments a ON a.id = aw.assignment_id
			INNER JOIN words w ON w.id = aw.wid
			LEFT JOIN mistake_book m ON m.wid = w.id AND m.uid = ?
			WHERE a.student_id = ?
			ORDER BY w.id ASC
			LIMIT ?
		`, uid, uid, limit)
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
		rows, err = s.db.Query(`
			SELECT w.id, w.word, w.trans, w.pos, COALESCE(m.times, 0)
			FROM assignment_words aw
			INNER JOIN assignments a ON a.id = aw.assignment_id
			INNER JOIN words w ON w.id = aw.wid
			LEFT JOIN mistake_book m ON m.wid = w.id AND m.uid = ?
			WHERE a.id = ? AND a.student_id = ?
			ORDER BY w.id ASC
			LIMIT ?
		`, uid, aid, uid, limit)
	default:
		rangeLabel = "词库练习"
		rows, err = s.db.Query(`
			SELECT w.id, w.word, w.trans, w.pos, COALESCE(m.times, 0)
			FROM words w
			LEFT JOIN mistake_book m ON m.wid = w.id AND m.uid = ?
			ORDER BY RANDOM()
			LIMIT ?
		`, uid, limit)
	}
	if err != nil {
		return SessionResult{}, err
	}
	defer rows.Close()

	words := make([]SessionWord, 0)
	for rows.Next() {
		var w SessionWord
		if err := rows.Scan(&w.ID, &w.Word, &w.Trans, &w.POS, &w.MistakeTimes); err != nil {
			return SessionResult{}, err
		}
		words = append(words, w)
	}

	// Build distractor pool of translations.
	pool := make([]string, 0, 60)
	prows, err := s.db.Query(`SELECT trans FROM words ORDER BY RANDOM() LIMIT 80`)
	if err == nil {
		defer prows.Close()
		for prows.Next() {
			var tr string
			if err := prows.Scan(&tr); err == nil && tr != "" {
				pool = append(pool, tr)
			}
		}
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

// RecordSingleAnswer persists a single answer immediately into study_records and mistake_book.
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
	now := timeutil.NowUTC()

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
	now := timeutil.NowUTC()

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
	sqlStr := `
		SELECT m.id, m.wid, w.word, w.trans, w.pos, m.times, m.created_at, m.updated_at
		FROM mistake_book m
		INNER JOIN words w ON w.id = m.wid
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
		if err := rows.Scan(&it.ID, &it.WID, &it.Word, &it.Trans, &it.POS, &it.Times, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, nil
}

func (s *Service) RemoveMistake(uid, wid int64) error {
	_, err := s.db.Exec(`DELETE FROM mistake_book WHERE uid = ? AND wid = ?`, uid, wid)
	return err
}
