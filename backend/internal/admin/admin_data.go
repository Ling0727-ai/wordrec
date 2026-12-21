package admin

// UserRow exposes account metadata ONLY — never password hashes, salts, or answer details.
type UserRow struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	IsActive  bool   `json:"is_active"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type CreateUserRequest struct {
	Username string `json:"username"`
	Name     string `json:"name"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type UpdateRoleRequest struct {
	Role string `json:"role"`
}

type UpdateStatusRequest struct {
	IsActive bool `json:"is_active"`
}

type LoginLogRow struct {
	ID        int64  `json:"id"`
	UID       *int64 `json:"uid,omitempty"`
	Username  string `json:"username"`
	Role      string `json:"role"`
	IP        string `json:"ip"`
	UserAgent string `json:"user_agent"`
	Success   bool   `json:"success"`
	Reason    string `json:"reason"`
	CreatedAt string `json:"created_at"`
}

type SystemSummary struct {
	TotalUsers    int `json:"total_users"`
	StudentCount  int `json:"student_count"`
	TeacherCount  int `json:"teacher_count"`
	AdminCount    int `json:"admin_count"`
	TotalLogins24 int `json:"total_logins_24h"`
	FailedLogins  int `json:"failed_logins_24h"`
}
