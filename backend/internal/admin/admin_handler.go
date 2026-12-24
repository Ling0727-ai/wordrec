package admin

import (
	"strconv"

	"wordrec/common/httpx"
	"wordrec/internal/auth"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Summary(c *gin.Context) {
	sum, err := h.svc.Summary()
	if err != nil {
		httpx.InternalError(c, "获取系统概览失败")
		return
	}
	httpx.OK(c, sum)
}

func (h *Handler) ListUsers(c *gin.Context) {
	items, err := h.svc.ListUsers()
	if err != nil {
		httpx.InternalError(c, "获取用户列表失败")
		return
	}
	httpx.OK(c, items)
}

func (h *Handler) CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "请求格式错误")
		return
	}
	u, err := h.svc.CreateUser(req)
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.Created(c, u)
}

func (h *Handler) UpdateRole(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpx.BadRequest(c, "无效的用户 ID")
		return
	}
	var req UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "请求格式错误")
		return
	}
	if err := h.svc.UpdateRole(id, req.Role); err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.Message(c, "权限已更新")
}

func (h *Handler) UpdateStatus(c *gin.Context) {
	actor, _ := auth.CurrentUser(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpx.BadRequest(c, "无效的用户 ID")
		return
	}
	var req UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "请求格式错误")
		return
	}
	if err := h.svc.UpdateStatus(actor.ID, id, req.IsActive); err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.Message(c, "账号状态已更新")
}

func (h *Handler) ResetRecords(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpx.BadRequest(c, "无效的用户 ID")
		return
	}
	if err := h.svc.ResetUserRecords(id); err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.Message(c, "已重置该用户的答题记录与错题本")
}

func (h *Handler) ResetPassword(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpx.BadRequest(c, "无效的用户 ID")
		return
	}
	var req struct {
		NewPassword string `json:"new_password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "请求格式错误")
		return
	}
	if err := h.svc.ResetUserPassword(id, req.NewPassword); err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.Message(c, "已重置该用户密码")
}

func (h *Handler) DeleteUser(c *gin.Context) {
	actor, _ := auth.CurrentUser(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpx.BadRequest(c, "无效的用户 ID")
		return
	}
	if err := h.svc.DeleteUser(actor.ID, id); err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.Message(c, "用户已删除")
}

func (h *Handler) LoginLogs(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	items, err := h.svc.ListLoginLogs(limit)
	if err != nil {
		httpx.InternalError(c, "获取登录监控日志失败")
		return
	}
	httpx.OK(c, items)
}
