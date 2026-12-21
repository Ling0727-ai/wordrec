package teacher

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"wordrec/common/crypto"
	"wordrec/common/timeutil"
)

const inviteTTLHours = 12

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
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
		SELECT m.wid, w.word, w.trans, m.times, m.updated_at
		FROM mistake_book m
		INNER JOIN words w ON w.id = m.wid
		WHERE m.uid = ?
		ORDER BY m.times DESC, m.updated_at DESC
		LIMIT 50
	`, studentID)
	if err == nil {
		defer mrows.Close()
		for mrows.Next() {
			var m StudentMistakeDetail
			if err := mrows.Scan(&m.WID, &m.Word, &m.Trans, &m.Times, &m.UpdatedAt); err == nil {
				d.Mistakes = append(d.Mistakes, m)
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
	return created, nil
}

func (s *Service) ListAssignments(teacherID int64, isAdmin bool) ([]AssignmentSummary, error) {
	var rows *sql.Rows
	var err error
	base := `
		SELECT a.id, a.title, a.student_id, u.name, COALESCE(a.due_date, ''), COUNT(aw.wid), a.created_at
		FROM assignments a
		INNER JOIN users u ON u.id = a.student_id
		LEFT JOIN assignment_words aw ON aw.assignment_id = a.id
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

	out := make([]AssignmentSummary, 0)
	for rows.Next() {
		var a AssignmentSummary
		if err := rows.Scan(&a.ID, &a.Title, &a.StudentID, &a.StudentName, &a.DueDate, &a.WordCount, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, nil
}
