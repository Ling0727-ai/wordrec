package admin

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"wordrec/common/crypto"
	"wordrec/common/timeutil"
	"wordrec/internal/auth"
)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s *Service) Summary() (SystemSummary, error) {
	var sum SystemSummary
	_ = s.db.QueryRow(`SELECT COUNT(1) FROM users`).Scan(&sum.TotalUsers)
	_ = s.db.QueryRow(`SELECT COUNT(1) FROM users WHERE role = 'user'`).Scan(&sum.StudentCount)
	_ = s.db.QueryRow(`SELECT COUNT(1) FROM users WHERE role = 'mini-admin'`).Scan(&sum.TeacherCount)
	_ = s.db.QueryRow(`SELECT COUNT(1) FROM users WHERE role = 'admin'`).Scan(&sum.AdminCount)

	since := time.Now().UTC().Add(-24 * time.Hour).Format(timeutil.Format)
	_ = s.db.QueryRow(`SELECT COUNT(1) FROM login_logs WHERE created_at >= ?`, since).Scan(&sum.TotalLogins24)
	_ = s.db.QueryRow(`SELECT COUNT(1) FROM login_logs WHERE created_at >= ? AND success = 0`, since).Scan(&sum.FailedLogins)
	return sum, nil
}

func (s *Service) ListUsers() ([]UserRow, error) {
	rows, err := s.db.Query(`
		SELECT id, username, name, role, is_active, created_at, updated_at
		FROM users
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]UserRow, 0)
	for rows.Next() {
		var u UserRow
		var active int
		if err := rows.Scan(&u.ID, &u.Username, &u.Name, &u.Role, &active, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		u.IsActive = active == 1
		out = append(out, u)
	}
	return out, nil
}

func (s *Service) CreateUser(req CreateUserRequest) (UserRow, error) {
	username := strings.TrimSpace(req.Username)
	name := strings.TrimSpace(req.Name)
	role := strings.TrimSpace(req.Role)
	if role == "" {
		role = auth.RoleUser
	}

	if len(username) < 3 || len(username) > 32 {
		return UserRow{}, errors.New("账号名长度需在 3-32 个字符之间")
	}
	if len(name) < 1 || len(name) > 32 {
		return UserRow{}, errors.New("用户名不能为空且不超过 32 个字符")
	}
	if len(req.Password) < 6 {
		return UserRow{}, errors.New("密码长度至少 6 位")
	}
	switch role {
	case auth.RoleUser, auth.RoleMiniAdmin, auth.RoleAdmin:
	default:
		return UserRow{}, errors.New("无效的角色类型")
	}

	var exists int
	if err := s.db.QueryRow(`SELECT COUNT(1) FROM users WHERE username = ?`, username).Scan(&exists); err != nil {
		return UserRow{}, err
	}
	if exists > 0 {
		return UserRow{}, errors.New("账号名已存在")
	}

	salt, err := crypto.GenerateSalt()
	if err != nil {
		return UserRow{}, err
	}
	hash := crypto.HashPassword(req.Password, salt)
	now := timeutil.NowUTC()

	res, err := s.db.Exec(
		`INSERT INTO users(username, name, password, salt, role, is_active, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, 1, ?, ?)`,
		username, name, hash, salt, role, now, now,
	)
	if err != nil {
		return UserRow{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return UserRow{}, err
	}

	return UserRow{
		ID:        id,
		Username:  username,
		Name:      name,
		Role:      role,
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func (s *Service) UpdateRole(targetID int64, role string) error {
	switch role {
	case auth.RoleUser, auth.RoleMiniAdmin, auth.RoleAdmin:
	default:
		return errors.New("无效的角色类型")
	}
	res, err := s.db.Exec(
		`UPDATE users SET role = ?, token_version = token_version + 1, updated_at = ? WHERE id = ?`,
		role, timeutil.NowUTC(), targetID,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("用户不存在")
	}
	return nil
}

func (s *Service) UpdateStatus(actorID, targetID int64, isActive bool) error {
	if actorID == targetID && !isActive {
		return errors.New("不能禁用当前登录的管理员账号")
	}
	val := 0
	if isActive {
		val = 1
	}
	res, err := s.db.Exec(
		`UPDATE users SET is_active = ?, token_version = token_version + 1, updated_at = ? WHERE id = ?`,
		val, timeutil.NowUTC(), targetID,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("用户不存在")
	}
	return nil
}

// ResetUserRecords deletes study_records and mistake_book entries for a user without exposing details.
func (s *Service) ResetUserRecords(targetID int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var exists int
	if err := tx.QueryRow(`SELECT COUNT(1) FROM users WHERE id = ?`, targetID).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		return errors.New("用户不存在")
	}

	if _, err := tx.Exec(`DELETE FROM study_records WHERE uid = ?`, targetID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM mistake_book WHERE uid = ?`, targetID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM word_memory WHERE uid = ?`, targetID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) ResetUserPassword(targetID int64, newPassword string) error {
	if len(newPassword) < 6 {
		return errors.New("新密码长度至少 6 位")
	}
	salt, err := crypto.GenerateSalt()
	if err != nil {
		return err
	}
	hash := crypto.HashPassword(newPassword, salt)
	res, err := s.db.Exec(
		`UPDATE users SET password = ?, salt = ?, token_version = token_version + 1, updated_at = ? WHERE id = ?`,
		hash, salt, timeutil.NowUTC(), targetID,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("用户不存在")
	}
	return nil
}

func (s *Service) DeleteUser(actorID, targetID int64) error {
	if actorID == targetID {
		return errors.New("不能删除当前登录的管理员账号")
	}
	res, err := s.db.Exec(`DELETE FROM users WHERE id = ?`, targetID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("用户不存在")
	}
	return nil
}

func (s *Service) ListLoginLogs(limit int) ([]LoginLogRow, error) {
	if limit <= 0 || limit > 300 {
		limit = 100
	}
	rows, err := s.db.Query(`
		SELECT id, uid, username, role, ip, user_agent, success, reason, created_at
		FROM login_logs
		ORDER BY id DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]LoginLogRow, 0)
	for rows.Next() {
		var l LoginLogRow
		var uid sql.NullInt64
		var okInt int
		if err := rows.Scan(&l.ID, &uid, &l.Username, &l.Role, &l.IP, &l.UserAgent, &okInt, &l.Reason, &l.CreatedAt); err != nil {
			return nil, err
		}
		if uid.Valid {
			v := uid.Int64
			l.UID = &v
		}
		l.Success = okInt == 1
		out = append(out, l)
	}
	return out, nil
}
