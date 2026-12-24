package auth

import (
	"errors"
	"net/http"
	"strings"

	"wordrec/common/httpx"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "请求格式错误")
		return
	}
	resp, err := h.svc.Login(req, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		if errors.Is(err, ErrUserDisabled) {
			httpx.Forbidden(c, err.Error())
			return
		}
		if errors.Is(err, ErrInvalidCredentials) {
			httpx.Unauthorized(c, err.Error())
			return
		}
		httpx.InternalError(c, "登录失败")
		return
	}
	httpx.OK(c, resp)
}

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "请求格式错误")
		return
	}
	resp, err := h.svc.Register(req, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.Created(c, resp)
}

func (h *Handler) Me(c *gin.Context) {
	u, ok := CurrentUser(c)
	if !ok {
		httpx.Unauthorized(c, "未登录")
		return
	}
	httpx.OK(c, u)
}

func (h *Handler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "请求格式错误")
		return
	}
	resp, err := h.svc.Refresh(req.RefreshToken)
	if err != nil {
		httpx.Unauthorized(c, err.Error())
		return
	}
	httpx.OK(c, resp)
}

func (h *Handler) Logout(c *gin.Context) {
	u, ok := CurrentUser(c)
	if ok {
		_ = h.svc.RevokeUserTokens(u.ID)
	}
	httpx.Message(c, "已退出登录")
}

func (h *Handler) ChangePassword(c *gin.Context) {
	u, ok := CurrentUser(c)
	if !ok {
		httpx.Unauthorized(c, "未登录")
		return
	}
	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "请求格式错误")
		return
	}
	if err := h.svc.ChangePassword(u.ID, req.OldPassword, req.NewPassword); err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.Message(c, "密码修改成功")
}

func (h *Handler) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			httpx.Unauthorized(c, "缺少登录凭证")
			c.Abort()
			return
		}
		tokenStr := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		u, err := h.svc.ParseToken(tokenStr)
		if err != nil {
			httpx.Error(c, http.StatusUnauthorized, "登录已失效，请重新登录")
			c.Abort()
			return
		}
		c.Set(ContextUserKey, u)
		c.Next()
	}
}

func RequireRoles(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}
	return func(c *gin.Context) {
		u, ok := CurrentUser(c)
		if !ok {
			httpx.Unauthorized(c, "未登录")
			c.Abort()
			return
		}
		if _, exists := allowed[u.Role]; !exists {
			httpx.Forbidden(c, "权限不足")
			c.Abort()
			return
		}
		c.Next()
	}
}

func CurrentUser(c *gin.Context) (User, bool) {
	v, exists := c.Get(ContextUserKey)
	if !exists {
		return User{}, false
	}
	u, ok := v.(User)
	return u, ok
}
