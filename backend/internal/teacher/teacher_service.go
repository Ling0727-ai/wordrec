package teacher

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	_ "time/tzdata"

	"wordrec/common/crypto"
	"wordrec/common/timeutil"
)

const inviteTTLHours = 12

type Service struct {
	db       *sql.DB
	onNotify func(ownerID int64, event, title, message string, data map[string]any)
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// SetNotifyHook registers an optional callback for dispatching webhook/Telegram notifications.
func (s *Service) SetNotifyHook(fn func(ownerID int64, event, title, message string, data map[string]any)) {
	s.onNotify = fn
}

func (s *Service) ListStudentsProgress() ([]StudentProgress, error) {
	rows, err := s.db.Query(`
		SELECT
			u.id,
			u.username,
			u.name,
			COALESCE(sr.cnt, 0),
			COALESCE(sr.cc, 0),
			COALESCE(sr.ic, 0),
			COALESCE(mb.cnt, 0),
			COALESCE(sr.last_at, '')
		FROM users u
		LEFT JOIN (
			SELECT uid, COUNT(1) AS cnt, SUM(cc) AS cc, SUM(ic) AS ic, MAX(created_at) AS last_at
			FROM study_records
			GROUP BY uid
		) sr ON sr.uid = u.id
		LEFT JOIN (
			SELECT uid, COUNT(1) AS cnt
			FROM mistake_book
			GROUP BY uid
		) mb ON mb.uid = u.id
		WHERE u.role = 'user'
		ORDER BY u.id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]StudentProgress, 0)
	for rows.Next() {
		var sp StudentProgress
		if err := rows.Scan(
			&sp.ID, &sp.Username, &sp.Name,
			&sp.SessionCount, &sp.TotalCorrect, &sp.TotalWrong,
			&sp.MistakeCount, &sp.LastStudiedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, sp)
	}
	return out, nil
}

func (s *Service) GetStudentDetail(studentID int64) (StudentDetail, error) {
	var d StudentDetail
	err := s.db.QueryRow(
		`SELECT id, username, name FROM users WHERE id = ? AND role = 'user'`,
		studentID,
	).Scan(&d.ID, &d.Username, &d.Name)
	if err != nil {
		return StudentDetail{}, err
	}

	d.Records = make([]StudentRecordDetail, 0)
	rrows, err := s.db.Query(`
		SELECT id, range, cc, ic, created_at
		FROM study_records
		WHERE uid = ?
		ORDER BY created_at DESC, id DESC
		LIMIT 30
	`, studentID)
	if err == nil {
		defer rrows.Close()
		for rrows.Next() {
			var r StudentRecordDetail
			if err := rrows.Scan(&r.ID, &r.Range, &r.CC, &r.IC, &r.CreatedAt); err == nil {
				d.Records = append(d.Records, r)
			}
		}
	}

	d.Mistakes = make([]StudentMistakeDetail, 0)
	mrows, err := s.db.Query(`
		SELECT m.wid, w.word, w.trans, w.pos, m.times, m.updated_at
		FROM mistake_book m
		INNER JOIN words w ON w.id = m.wid
		WHERE m.uid = ?
		ORDER BY m.times DESC, m.updated_at DESC
		LIMIT 100
	`, studentID)
	if err == nil {
		defer mrows.Close()
		for mrows.Next() {
			var m StudentMistakeDetail
			if err := mrows.Scan(&m.WID, &m.Word, &m.Trans, &m.POS, &m.Times, &m.UpdatedAt); err == nil {
				d.Mistakes = append(d.Mistakes, m)
			}
		}
	}

	d.StudiedWords = make([]StudentStudiedWord, 0)
	srows, err := s.db.Query(`
		SELECT wm.wid, w.word, w.trans, w.pos,
		       wm.reps, wm.lapses, wm.interval_days, wm.last_result,
		       COALESCE(m.times, 0), wm.last_review_at, wm.next_review_at
		FROM word_memory wm
		INNER JOIN words w ON w.id = wm.wid
		LEFT JOIN mistake_book m ON m.wid = wm.wid AND m.uid = wm.uid
		WHERE wm.uid = ?
		ORDER BY wm.last_review_at DESC
		LIMIT 200
	`, studentID)
	if err == nil {
		defer srows.Close()
		for srows.Next() {
			var sw StudentStudiedWord
			var lastRes int
			if err := srows.Scan(
				&sw.WID, &sw.Word, &sw.Trans, &sw.POS,
				&sw.Reps, &sw.Lapses, &sw.IntervalDays, &lastRes,
				&sw.MistakeTimes, &sw.LastReviewAt, &sw.NextReviewAt,
			); err == nil {
				sw.LastResult = lastRes == 1
				switch {
				case sw.Reps <= 0 || sw.IntervalDays < 1:
					sw.Stage = "learning"
				case sw.IntervalDays >= 21:
					sw.Stage = "mastered"
				default:
					sw.Stage = "reviewing"
				}
				d.StudiedWords = append(d.StudiedWords, sw)
			}
		}
	}
	return d, nil
}

func (s *Service) GenerateInvites(creatorID int64, count int) ([]InviteCodeItem, error) {
	if count < 1 {
		count = 1
	}
	if count > 50 {
		count = 50
	}

	now := timeutil.NowUTC()
	expiresAt := timeutil.AfterHoursUTC(inviteTTLHours)

	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	created := make([]InviteCodeItem, 0, count)
	for len(created) < count {
		code, err := crypto.GenerateInviteCode(8)
		if err != nil {
			return nil, err
		}
		res, err := tx.Exec(
			`INSERT OR IGNORE INTO invite_codes(code, created_by, expires_at, created_at) VALUES (?, ?, ?, ?)`,
			code, creatorID, expiresAt, now,
		)
		if err != nil {
			return nil, err
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			continue
		}
		id, _ := res.LastInsertId()
		created = append(created, InviteCodeItem{
			ID:        id,
			Code:      code,
			ExpiresAt: expiresAt,
			CreatedAt: now,
			Status:    "active",
		})
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	if s.onNotify != nil {
		s.onNotify(
			creatorID,
			"invite_generated",
			"批量邀请码已生成",
			fmt.Sprintf("已生成 %d 个新邀请码（12 小时有效）", len(created)),
			map[string]any{"count": len(created), "expires_at": expiresAt},
		)
	}
	return created, nil
}

func (s *Service) ListInvites(creatorID int64, isAdmin bool) ([]InviteCodeItem, error) {
	var rows *sql.Rows
	var err error
	if isAdmin {
		rows, err = s.db.Query(`
			SELECT id, code, used_by, COALESCE(used_at, ''), expires_at, created_at
			FROM invite_codes
			ORDER BY id DESC
			LIMIT 100
		`)
	} else {
		rows, err = s.db.Query(`
			SELECT id, code, used_by, COALESCE(used_at, ''), expires_at, created_at
			FROM invite_codes
			WHERE created_by = ?
			ORDER BY id DESC
			LIMIT 100
		`, creatorID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	now := time.Now().UTC()
	out := make([]InviteCodeItem, 0)
	for rows.Next() {
		var it InviteCodeItem
		var usedBy sql.NullInt64
		if err := rows.Scan(&it.ID, &it.Code, &usedBy, &it.UsedAt, &it.ExpiresAt, &it.CreatedAt); err != nil {
			return nil, err
		}
		if usedBy.Valid {
			v := usedBy.Int64
			it.UsedBy = &v
			it.Status = "used"
		} else if exp, err := timeutil.ParseUTC(it.ExpiresAt); err == nil && now.After(exp) {
			it.Status = "expired"
		} else {
			it.Status = "active"
		}
		out = append(out, it)
	}
	return out, nil
}

func (s *Service) CreateAssignment(teacherID int64, req CreateAssignmentRequest) ([]AssignmentSummary, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, errors.New("任务标题不能为空")
	}
	if len(req.StudentIDs) == 0 {
		return nil, errors.New("请至少选择一名学生")
	}
	if len(req.WordIDs) == 0 {
		return nil, errors.New("请至少选择一个单词")
	}

	now := timeutil.NowUTC()
	due := strings.TrimSpace(req.DueDate)

	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	created := make([]AssignmentSummary, 0, len(req.StudentIDs))
	for _, sid := range req.StudentIDs {
		var sName string
		if err := tx.QueryRow(`SELECT name FROM users WHERE id = ? AND role = 'user'`, sid).Scan(&sName); err != nil {
			return nil, fmt.Errorf("学生 ID %d 不存在", sid)
		}
		res, err := tx.Exec(
			`INSERT INTO assignments(teacher_id, student_id, title, due_date, created_at) VALUES (?, ?, ?, ?, ?)`,
			teacherID, sid, title, due, now,
		)
		if err != nil {
			return nil, err
		}
		aid, err := res.LastInsertId()
		if err != nil {
			return nil, err
		}
		for _, wid := range req.WordIDs {
			if _, err := tx.Exec(`INSERT OR IGNORE INTO assignment_words(assignment_id, wid) VALUES (?, ?)`, aid, wid); err != nil {
				return nil, err
			}
		}
		created = append(created, AssignmentSummary{
			ID:          aid,
			Title:       title,
			StudentID:   sid,
			StudentName: sName,
			DueDate:     due,
			WordCount:   len(req.WordIDs),
			CreatedAt:   now,
		})
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	if s.onNotify != nil {
		names := make([]string, 0, len(created))
		for _, a := range created {
			names = append(names, a.StudentName)
		}
		dueText := due
		if dueText == "" {
			dueText = "不限"
		}
		s.onNotify(
			teacherID,
			"assignment_created",
			"新背诵任务已下发",
			fmt.Sprintf("任务「%s」已下发给 %s（%d 词，截止：%s）", title, strings.Join(names, "、"), len(req.WordIDs), dueText),
			map[string]any{"title": title, "student_count": len(created), "word_count": len(req.WordIDs), "due_date": due},
		)
	}
	return created, nil
}

func fillAssignmentStatus(a *AssignmentSummary, today string) {
	if a.WordCount <= 0 {
		a.CompletionPct = 0
		a.Status = "not_started"
	} else {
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
	}
	a.IsOverdue = a.DueDate != "" && a.DueDate < today && a.Status != "completed"
}

func (s *Service) ListAssignments(teacherID int64, isAdmin bool) ([]AssignmentSummary, error) {
	var rows *sql.Rows
	var err error
	base := `
		SELECT
			a.id,
			a.title,
			a.student_id,
			u.name,
			COALESCE(a.due_date, ''),
			COUNT(aw.wid),
			COALESCE(SUM(CASE WHEN wm.wid IS NOT NULL THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN wm.wid IS NOT NULL AND wm.last_result = 1 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN wm.wid IS NOT NULL AND wm.last_result = 0 THEN 1 ELSE 0 END), 0),
			a.created_at
		FROM assignments a
		INNER JOIN users u ON u.id = a.student_id
		LEFT JOIN assignment_words aw ON aw.assignment_id = a.id
		LEFT JOIN word_memory wm ON wm.wid = aw.wid AND wm.uid = a.student_id
	`
	if isAdmin {
		rows, err = s.db.Query(base + ` GROUP BY a.id ORDER BY a.created_at DESC LIMIT 100`)
	} else {
		rows, err = s.db.Query(base+` WHERE a.teacher_id = ? GROUP BY a.id ORDER BY a.created_at DESC LIMIT 100`, teacherID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	today := time.Now().UTC().Format("2006-01-02")
	out := make([]AssignmentSummary, 0)
	for rows.Next() {
		var a AssignmentSummary
		if err := rows.Scan(
			&a.ID, &a.Title, &a.StudentID, &a.StudentName, &a.DueDate,
			&a.WordCount, &a.DoneCount, &a.CorrectCount, &a.WrongCount, &a.CreatedAt,
		); err != nil {
			return nil, err
		}
		fillAssignmentStatus(&a, today)
		out = append(out, a)
	}
	return out, nil
}

func (s *Service) GetAssignmentProgress(teacherID int64, isAdmin bool, assignmentID int64) (AssignmentProgressDetail, error) {
	var detail AssignmentProgressDetail
	var err error
	query := `
		SELECT
			a.id,
			a.title,
			a.student_id,
			u.name,
			COALESCE(a.due_date, ''),
			COUNT(aw.wid),
			COALESCE(SUM(CASE WHEN wm.wid IS NOT NULL THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN wm.wid IS NOT NULL AND wm.last_result = 1 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN wm.wid IS NOT NULL AND wm.last_result = 0 THEN 1 ELSE 0 END), 0),
			a.created_at
		FROM assignments a
		INNER JOIN users u ON u.id = a.student_id
		LEFT JOIN assignment_words aw ON aw.assignment_id = a.id
		LEFT JOIN word_memory wm ON wm.wid = aw.wid AND wm.uid = a.student_id
		WHERE a.id = ?
	`
	if !isAdmin {
		query += ` AND a.teacher_id = ?`
		err = s.db.QueryRow(query+` GROUP BY a.id`, assignmentID, teacherID).Scan(
			&detail.ID, &detail.Title, &detail.StudentID, &detail.StudentName, &detail.DueDate,
			&detail.WordCount, &detail.DoneCount, &detail.CorrectCount, &detail.WrongCount, &detail.CreatedAt,
		)
	} else {
		err = s.db.QueryRow(query+` GROUP BY a.id`, assignmentID).Scan(
			&detail.ID, &detail.Title, &detail.StudentID, &detail.StudentName, &detail.DueDate,
			&detail.WordCount, &detail.DoneCount, &detail.CorrectCount, &detail.WrongCount, &detail.CreatedAt,
		)
	}
	if err != nil {
		return AssignmentProgressDetail{}, errors.New("任务不存在或无权限")
	}
	fillAssignmentStatus(&detail.AssignmentSummary, time.Now().UTC().Format("2006-01-02"))

	detail.Words = make([]AssignmentWordProgress, 0)
	rows, err := s.db.Query(`
		SELECT
			w.id,
			w.word,
			w.pos,
			w.trans,
			CASE
				WHEN wm.wid IS NULL THEN 'pending'
				WHEN wm.last_result = 1 THEN 'correct'
				ELSE 'wrong'
			END,
			COALESCE(m.times, 0),
			COALESCE(wm.last_review_at, '')
		FROM assignment_words aw
		INNER JOIN assignments a ON a.id = aw.assignment_id
		INNER JOIN words w ON w.id = aw.wid
		LEFT JOIN word_memory wm ON wm.wid = w.id AND wm.uid = a.student_id
		LEFT JOIN mistake_book m ON m.wid = w.id AND m.uid = a.student_id
		WHERE aw.assignment_id = ?
		ORDER BY
			CASE
				WHEN wm.wid IS NULL THEN 1
				WHEN wm.last_result = 0 THEN 0
				ELSE 2
			END ASC,
			w.id ASC
	`, assignmentID)
	if err != nil {
		return AssignmentProgressDetail{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var wp AssignmentWordProgress
		if err := rows.Scan(&wp.WID, &wp.Word, &wp.POS, &wp.Trans, &wp.State, &wp.MistakeTimes, &wp.LastReviewAt); err == nil {
			detail.Words = append(detail.Words, wp)
		}
	}
	return detail, nil
}

func (s *Service) UpdateAssignment(teacherID int64, isAdmin bool, id int64, req UpdateAssignmentRequest) error {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return errors.New("任务标题不能为空")
	}
	due := strings.TrimSpace(req.DueDate)
	var res sql.Result
	var err error
	if isAdmin {
		res, err = s.db.Exec(`UPDATE assignments SET title = ?, due_date = ? WHERE id = ?`, title, due, id)
	} else {
		res, err = s.db.Exec(`UPDATE assignments SET title = ?, due_date = ? WHERE id = ? AND teacher_id = ?`, title, due, id, teacherID)
	}
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("任务不存在或无权限")
	}
	return nil
}

func (s *Service) DeleteAssignment(teacherID int64, isAdmin bool, id int64) error {
	var res sql.Result
	var err error
	if isAdmin {
		res, err = s.db.Exec(`DELETE FROM assignments WHERE id = ?`, id)
	} else {
		res, err = s.db.Exec(`DELETE FROM assignments WHERE id = ? AND teacher_id = ?`, id, teacherID)
	}
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("任务不存在或无权限")
	}
	return nil
}

func validateTimezone(tz string) (*time.Location, string, error) {
	tz = strings.TrimSpace(tz)
	if tz == "" {
		tz = "Asia/Shanghai"
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return nil, "", fmt.Errorf("不支持的时区: %s", tz)
	}
	return loc, tz, nil
}

func (s *Service) generateDailyTaskFromRule(
	ruleID, teacherID, studentID int64,
	titlePrefix string,
	wordCount int,
	pos, source, difficulty string,
	excludeStudied bool,
	timezone string,
	lastGeneratedDate string,
) (bool, error) {
	loc, _, err := validateTimezone(timezone)
	if err != nil {
		loc = time.UTC
	}
	todayLocal := time.Now().In(loc).Format("2006-01-02")
	if lastGeneratedDate == todayLocal {
		return false, nil
	}

	where := []string{"1=1"}
	args := []any{}
	if p := strings.TrimSpace(strings.ToLower(pos)); p != "" && p != "all" {
		if !strings.HasSuffix(p, ".") {
			p += "."
		}
		where = append(where, "LOWER(w.pos) = ?")
		args = append(args, p)
	}
	if src := strings.TrimSpace(source); src != "" && src != "all" {
		where = append(where, "w.source = ?")
		args = append(args, src)
	}
	if diff := strings.TrimSpace(difficulty); diff != "" && diff != "all" {
		where = append(where, "w.difficulty = ?")
		args = append(args, diff)
	}
	if excludeStudied {
		where = append(where, "NOT EXISTS (SELECT 1 FROM word_memory wm WHERE wm.wid = w.id AND wm.uid = ?)")
		args = append(args, studentID)
	}
	args = append(args, wordCount)

	q := fmt.Sprintf(`SELECT w.id FROM words w WHERE %s ORDER BY RANDOM() LIMIT ?`, strings.Join(where, " AND "))
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return false, err
	}
	wids := make([]int64, 0, wordCount)
	for rows.Next() {
		var wid int64
		if err := rows.Scan(&wid); err == nil {
			wids = append(wids, wid)
		}
	}
	_ = rows.Close()

	now := timeutil.NowUTC()
	tx, err := s.db.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	if len(wids) > 0 {
		title := fmt.Sprintf("%s (%s)", titlePrefix, todayLocal)
		res, err := tx.Exec(
			`INSERT INTO assignments(teacher_id, student_id, title, due_date, created_at) VALUES (?, ?, ?, ?, ?)`,
			teacherID, studentID, title, todayLocal, now,
		)
		if err != nil {
			return false, err
		}
		aid, err := res.LastInsertId()
		if err != nil {
			return false, err
		}
		for _, wid := range wids {
			if _, err := tx.Exec(`INSERT OR IGNORE INTO assignment_words(assignment_id, wid) VALUES (?, ?)`, aid, wid); err != nil {
				return false, err
			}
		}
	}

	if _, err := tx.Exec(
		`UPDATE auto_daily_tasks SET last_generated_date = ?, updated_at = ? WHERE id = ?`,
		todayLocal, now, ruleID,
	); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	if len(wids) > 0 && s.onNotify != nil {
		s.onNotify(
			teacherID,
			"daily_task_generated",
			"自动每日任务已生成",
			fmt.Sprintf("已按时区 %s 生成任务「%s (%s)」，共 %d 词", timezone, titlePrefix, todayLocal, len(wids)),
			map[string]any{"student_id": studentID, "title": fmt.Sprintf("%s (%s)", titlePrefix, todayLocal), "word_count": len(wids), "timezone": timezone},
		)
	}
	return len(wids) > 0, nil
}

// EnsureDailyTasksForStudent generates today's assignments for all active auto-daily rules of a student.
func (s *Service) EnsureDailyTasksForStudent(studentID int64) {
	rows, err := s.db.Query(`
		SELECT id, teacher_id, student_id, title_prefix, word_count, pos, source, difficulty, exclude_studied, timezone, last_generated_date
		FROM auto_daily_tasks
		WHERE student_id = ? AND is_active = 1
	`, studentID)
	if err != nil {
		return
	}
	type rule struct {
		id, teacherID, studentID         int64
		titlePrefix, pos, source, diff   string
		tz, lastDate                     string
		wordCount                        int
		excludeStudied                   bool
	}
	rules := make([]rule, 0)
	for rows.Next() {
		var r rule
		var ex int
		if err := rows.Scan(&r.id, &r.teacherID, &r.studentID, &r.titlePrefix, &r.wordCount, &r.pos, &r.source, &r.diff, &ex, &r.tz, &r.lastDate); err == nil {
			r.excludeStudied = ex == 1
			rules = append(rules, r)
		}
	}
	_ = rows.Close()

	for _, r := range rules {
		_, _ = s.generateDailyTaskFromRule(r.id, r.teacherID, r.studentID, r.titlePrefix, r.wordCount, r.pos, r.source, r.diff, r.excludeStudied, r.tz, r.lastDate)
	}
}

// EnsureAllActiveDailyTasks scans all active auto-daily rules across all students (used by background scheduler).
func (s *Service) EnsureAllActiveDailyTasks() {
	rows, err := s.db.Query(`
		SELECT id, teacher_id, student_id, title_prefix, word_count, pos, source, difficulty, exclude_studied, timezone, last_generated_date
		FROM auto_daily_tasks
		WHERE is_active = 1
	`)
	if err != nil {
		return
	}
	type rule struct {
		id, teacherID, studentID       int64
		titlePrefix, pos, source, diff string
		tz, lastDate                   string
		wordCount                      int
		excludeStudied                 bool
	}
	rules := make([]rule, 0)
	for rows.Next() {
		var r rule
		var ex int
		if err := rows.Scan(&r.id, &r.teacherID, &r.studentID, &r.titlePrefix, &r.wordCount, &r.pos, &r.source, &r.diff, &ex, &r.tz, &r.lastDate); err == nil {
			r.excludeStudied = ex == 1
			rules = append(rules, r)
		}
	}
	_ = rows.Close()

	for _, r := range rules {
		_, _ = s.generateDailyTaskFromRule(r.id, r.teacherID, r.studentID, r.titlePrefix, r.wordCount, r.pos, r.source, r.diff, r.excludeStudied, r.tz, r.lastDate)
	}
}

func (s *Service) CreateAutoDailyTasks(teacherID int64, req CreateAutoDailyTaskRequest) ([]AutoDailyTaskItem, error) {
	if len(req.StudentIDs) == 0 {
		return nil, errors.New("请至少选择一名学生")
	}
	prefix := strings.TrimSpace(req.TitlePrefix)
	if prefix == "" {
		prefix = "每日背诵任务"
	}
	wordCount := req.WordCount
	if wordCount < 1 {
		wordCount = 20
	}
	if wordCount > 200 {
		wordCount = 200
	}
	_, tz, err := validateTimezone(req.Timezone)
	if err != nil {
		return nil, err
	}
	pos := strings.TrimSpace(req.POS)
	if pos == "all" {
		pos = ""
	}
	source := strings.TrimSpace(req.Source)
	if source == "all" {
		source = ""
	}
	difficulty := strings.TrimSpace(req.Difficulty)
	if difficulty == "all" {
		difficulty = ""
	}
	excludeStudied := true
	if req.ExcludeStudied != nil {
		excludeStudied = *req.ExcludeStudied
	}
	excludeInt := 0
	if excludeStudied {
		excludeInt = 1
	}

	now := timeutil.NowUTC()
	created := make([]AutoDailyTaskItem, 0, len(req.StudentIDs))
	for _, sid := range req.StudentIDs {
		var sName string
		if err := s.db.QueryRow(`SELECT name FROM users WHERE id = ? AND role = 'user'`, sid).Scan(&sName); err != nil {
			return nil, fmt.Errorf("学生 ID %d 不存在", sid)
		}
		res, err := s.db.Exec(`
			INSERT INTO auto_daily_tasks(teacher_id, student_id, title_prefix, word_count, pos, source, difficulty, exclude_studied, timezone, is_active, last_generated_date, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 1, '', ?, ?)
		`, teacherID, sid, prefix, wordCount, pos, source, difficulty, excludeInt, tz, now, now)
		if err != nil {
			return nil, err
		}
		id, _ := res.LastInsertId()
		_, _ = s.generateDailyTaskFromRule(id, teacherID, sid, prefix, wordCount, pos, source, difficulty, excludeStudied, tz, "")
		var lastDate string
		_ = s.db.QueryRow(`SELECT last_generated_date FROM auto_daily_tasks WHERE id = ?`, id).Scan(&lastDate)
		created = append(created, AutoDailyTaskItem{
			ID:                id,
			StudentID:         sid,
			StudentName:       sName,
			TitlePrefix:       prefix,
			WordCount:         wordCount,
			POS:               pos,
			Source:            source,
			Difficulty:        difficulty,
			ExcludeStudied:    excludeStudied,
			Timezone:          tz,
			IsActive:          true,
			LastGeneratedDate: lastDate,
			CreatedAt:         now,
		})
	}
	return created, nil
}

func (s *Service) ListAutoDailyTasks(teacherID int64, isAdmin bool) ([]AutoDailyTaskItem, error) {
	base := `
		SELECT t.id, t.student_id, u.name, t.title_prefix, t.word_count, t.pos, t.source, t.difficulty, t.exclude_studied, t.timezone, t.is_active, t.last_generated_date, t.created_at
		FROM auto_daily_tasks t
		INNER JOIN users u ON u.id = t.student_id
	`
	var rows *sql.Rows
	var err error
	if isAdmin {
		rows, err = s.db.Query(base + ` ORDER BY t.id DESC LIMIT 100`)
	} else {
		rows, err = s.db.Query(base+` WHERE t.teacher_id = ? ORDER BY t.id DESC LIMIT 100`, teacherID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]AutoDailyTaskItem, 0)
	for rows.Next() {
		var it AutoDailyTaskItem
		var ex, active int
		if err := rows.Scan(
			&it.ID, &it.StudentID, &it.StudentName, &it.TitlePrefix,
			&it.WordCount, &it.POS, &it.Source, &it.Difficulty, &ex, &it.Timezone, &active, &it.LastGeneratedDate, &it.CreatedAt,
		); err != nil {
			return nil, err
		}
		it.ExcludeStudied = ex == 1
		it.IsActive = active == 1
		out = append(out, it)
	}
	return out, nil
}

func (s *Service) ToggleAutoDailyTask(teacherID int64, isAdmin bool, ruleID int64, isActive bool) error {
	val := 0
	if isActive {
		val = 1
	}
	var res sql.Result
	var err error
	if isAdmin {
		res, err = s.db.Exec(`UPDATE auto_daily_tasks SET is_active = ?, updated_at = ? WHERE id = ?`, val, timeutil.NowUTC(), ruleID)
	} else {
		res, err = s.db.Exec(`UPDATE auto_daily_tasks SET is_active = ?, updated_at = ? WHERE id = ? AND teacher_id = ?`, val, timeutil.NowUTC(), ruleID, teacherID)
	}
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("规则不存在或无权限")
	}
	return nil
}

func (s *Service) DeleteAutoDailyTask(teacherID int64, isAdmin bool, ruleID int64) error {
	var res sql.Result
	var err error
	if isAdmin {
		res, err = s.db.Exec(`DELETE FROM auto_daily_tasks WHERE id = ?`, ruleID)
	} else {
		res, err = s.db.Exec(`DELETE FROM auto_daily_tasks WHERE id = ? AND teacher_id = ?`, ruleID, teacherID)
	}
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("规则不存在或无权限")
	}
	return nil
}
