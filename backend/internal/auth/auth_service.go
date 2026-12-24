package auth

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"wordrec/common/crypto"
	"wordrec/common/timeutil"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidCredentials = errors.New("账号或密码错误")
	ErrUserDisabled       = errors.New("账号已被禁用")
	ErrInviteInvalid      = errors.New("邀请码不存在")
	ErrInviteUsed         = errors.New("邀请码已被使用")
	ErrInviteExpired      = errors.New("邀请码已过期")
	ErrUsernameTaken      = errors.New("账号名已存在")
)

type Claims struct {
	UserID   int64  `json:"uid"`
	Username string `json:"username"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

type Service struct {
	db        *sql.DB
	jwtSecret []byte
}

func NewService(db *sql.DB, jwtSecret string) *Service {
	return &Service{db: db, jwtSecret: []byte(jwtSecret)}
}

func (s *Service) Login(req LoginRequest, ip, ua string) (AuthResponse, error) {
	username := strings.TrimSpace(req.Username)
	if username == "" || req.Password == "" {
		s.writeLoginLog(nil, username, "", ip, ua, false, "empty_credentials")
		return AuthResponse{}, ErrInvalidCredentials
	}

	var u User
	var hash, salt string
	var active int
	err := s.db.QueryRow(
		`SELECT id, username, name, password, salt, role, is_active, created_at, updated_at
		 FROM users WHERE username = ?`,
		username,
	).Scan(&u.ID, &u.Username, &u.Name, &hash, &salt, &u.Role, &active, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		s.writeLoginLog(nil, username, "", ip, ua, false, "user_not_found")
		return AuthResponse{}, ErrInvalidCredentials
	}
	u.IsActive = active == 1

	if !crypto.VerifyPassword(req.Password, salt, hash) {
		s.writeLoginLog(&u.ID, u.Username, u.Role, ip, ua, false, "wrong_password")
		return AuthResponse{}, ErrInvalidCredentials
	}
	if !u.IsActive {
		s.writeLoginLog(&u.ID, u.Username, u.Role, ip, ua, false, "account_disabled")
		return AuthResponse{}, ErrUserDisabled
	}

	token, err := s.issueToken(u)
	if err != nil {
		return AuthResponse{}, err
	}
	s.writeLoginLog(&u.ID, u.Username, u.Role, ip, ua, true, "ok")
	return AuthResponse{Token: token, User: u}, nil
}

func (s *Service) Register(req RegisterRequest, ip, ua string) (AuthResponse, error) {
	username := strings.TrimSpace(req.Username)
	name := strings.TrimSpace(req.Name)
	code := strings.ToUpper(strings.TrimSpace(req.InviteCode))

	if len(username) < 3 || len(username) > 32 {
		return AuthResponse{}, errors.New("账号名长度需在 3-32 个字符之间")
	}
	if len(name) < 1 || len(name) > 32 {
		return AuthResponse{}, errors.New("用户名不能为空且不超过 32 个字符")
	}
	if len(req.Password) < 6 {
		return AuthResponse{}, errors.New("密码长度至少 6 位")
	}
	if code == "" {
		return AuthResponse{}, errors.New("邀请码不能为空")
	}

	tx, err := s.db.Begin()
	if err != nil {
		return AuthResponse{}, err
	}
	defer tx.Rollback()

	var inviteID int64
	var usedBy sql.NullInt64
	var expiresAtStr string
	err = tx.QueryRow(
		`SELECT id, used_by, expires_at FROM invite_codes WHERE code = ?`,
		code,
	).Scan(&inviteID, &usedBy, &expiresAtStr)
	if errors.Is(err, sql.ErrNoRows) {
		return AuthResponse{}, ErrInviteInvalid
	}
	if err != nil {
		return AuthResponse{}, err
	}
	if usedBy.Valid {
		return AuthResponse{}, ErrInviteUsed
	}
	expiresAt, err := timeutil.ParseUTC(expiresAtStr)
	if err != nil || time.Now().UTC().After(expiresAt) {
		return AuthResponse{}, ErrInviteExpired
	}

	var exists int
	if err := tx.QueryRow(`SELECT COUNT(1) FROM users WHERE username = ?`, username).Scan(&exists); err != nil {
		return AuthResponse{}, err
	}
	if exists > 0 {
		return AuthResponse{}, ErrUsernameTaken
	}

	salt, err := crypto.GenerateSalt()
	if err != nil {
		return AuthResponse{}, err
	}
	hash := crypto.HashPassword(req.Password, salt)
	now := timeutil.NowUTC()

	res, err := tx.Exec(
		`INSERT INTO users(username, name, password, salt, role, is_active, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, 1, ?, ?)`,
		username, name, hash, salt, RoleUser, now, now,
	)
	if err != nil {
		return AuthResponse{}, err
	}
	uid, err := res.LastInsertId()
	if err != nil {
		return AuthResponse{}, err
	}

	upd, err := tx.Exec(
		`UPDATE invite_codes SET used_by = ?, used_at = ? WHERE id = ? AND used_by IS NULL`,
		uid, now, inviteID,
	)
	if err != nil {
		return AuthResponse{}, err
	}
	affected, _ := upd.RowsAffected()
	if affected == 0 {
		return AuthResponse{}, ErrInviteUsed
	}

	if err := tx.Commit(); err != nil {
		return AuthResponse{}, err
	}

	u := User{
		ID:        uid,
		Username:  username,
		Name:      name,
		Role:      RoleUser,
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}
	token, err := s.issueToken(u)
	if err != nil {
		return AuthResponse{}, err
	}
	s.writeLoginLog(&u.ID, u.Username, u.Role, ip, ua, true, "register")
	return AuthResponse{Token: token, User: u}, nil
}

func (s *Service) GetUserByID(id int64) (User, error) {
	var u User
	var active int
	err := s.db.QueryRow(
		`SELECT id, username, name, role, is_active, created_at, updated_at FROM users WHERE id = ?`,
		id,
	).Scan(&u.ID, &u.Username, &u.Name, &u.Role, &active, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return User{}, err
	}
	u.IsActive = active == 1
	return u, nil
}

func (s *Service) ParseToken(tokenStr string) (User, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return s.jwtSecret, nil
	})
	if err != nil || !token.Valid {
		return User{}, errors.New("invalid token")
	}
	claims, ok := token.Claims.(*Claims)
	if !ok {
		return User{}, errors.New("invalid claims")
	}
	u, err := s.GetUserByID(claims.UserID)
	if err != nil {
		return User{}, errors.New("user not found")
	}
	if !u.IsActive {
		return User{}, ErrUserDisabled
	}
	return u, nil
}

func (s *Service) issueToken(u User) (string, error) {
	now := time.Now().UTC()
	claims := Claims{
		UserID:   u.ID,
		Username: u.Username,
		Name:     u.Name,
		Role:     u.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(72 * time.Hour)),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(s.jwtSecret)
}

func (s *Service) writeLoginLog(uid *int64, username, role, ip, ua string, success bool, reason string) {
	okInt := 0
	if success {
		okInt = 1
	}
	if len(ua) > 256 {
		ua = ua[:256]
	}
	_, _ = s.db.Exec(
		`INSERT INTO login_logs(uid, username, role, ip, user_agent, success, reason, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		uid, username, role, ip, ua, okInt, reason, timeutil.NowUTC(),
	)
}

func (s *Service) ChangePassword(uid int64, oldPassword, newPassword string) error {
	if len(newPassword) < 6 {
		return errors.New("新密码长度至少 6 位")
	}
	var hash, salt string
	if err := s.db.QueryRow(`SELECT password, salt FROM users WHERE id = ?`, uid).Scan(&hash, &salt); err != nil {
		return errors.New("用户不存在")
	}
	if !crypto.VerifyPassword(oldPassword, salt, hash) {
		return errors.New("原密码不正确")
	}
	newSalt, err := crypto.GenerateSalt()
	if err != nil {
		return err
	}
	newHash := crypto.HashPassword(newPassword, newSalt)
	_, err = s.db.Exec(
		`UPDATE users SET password = ?, salt = ?, updated_at = ? WHERE id = ?`,
		newHash, newSalt, timeutil.NowUTC(), uid,
	)
	return err
}
