package teacher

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

func (h *Handler) Students(c *gin.Context) {
	items, err := h.svc.ListStudentsProgress()
	if err != nil {
		httpx.InternalError(c, "获取学生背诵情况失败")
		return
	}
	httpx.OK(c, items)
}

func (h *Handler) StudentDetail(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpx.BadRequest(c, "无效的学生 ID")
		return
	}
	detail, err := h.svc.GetStudentDetail(id)
	if err != nil {
		httpx.NotFound(c, "学生不存在")
		return
	}
	httpx.OK(c, detail)
}

func (h *Handler) GenerateInvites(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	var req GenerateInvitesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		req.Count = 5
	}
	items, err := h.svc.GenerateInvites(u.ID, req.Count)
	if err != nil {
		httpx.InternalError(c, "生成邀请码失败")
		return
	}
	httpx.Created(c, items)
}

func (h *Handler) ListInvites(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	items, err := h.svc.ListInvites(u.ID, u.Role == auth.RoleAdmin)
	if err != nil {
		httpx.InternalError(c, "获取邀请码列表失败")
		return
	}
	httpx.OK(c, items)
}

func (h *Handler) CreateAssignment(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	var req CreateAssignmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "请求格式错误")
		return
	}
	items, err := h.svc.CreateAssignment(u.ID, req)
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.Created(c, items)
}

func (h *Handler) ListAssignments(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	items, err := h.svc.ListAssignments(u.ID, u.Role == auth.RoleAdmin)
	if err != nil {
		httpx.InternalError(c, "获取任务列表失败")
		return
	}
	httpx.OK(c, items)
}

func (h *Handler) AssignmentProgress(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpx.BadRequest(c, "无效的任务 ID")
		return
	}
	detail, err := h.svc.GetAssignmentProgress(u.ID, u.Role == auth.RoleAdmin, id)
	if err != nil {
		httpx.NotFound(c, err.Error())
		return
	}
	httpx.OK(c, detail)
}

func (h *Handler) UpdateAssignment(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpx.BadRequest(c, "无效的任务 ID")
		return
	}
	var req UpdateAssignmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "请求格式错误")
		return
	}
	if err := h.svc.UpdateAssignment(u.ID, u.Role == auth.RoleAdmin, id, req); err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.Message(c, "任务已更新")
}

func (h *Handler) DeleteAssignment(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpx.BadRequest(c, "无效的任务 ID")
		return
	}
	if err := h.svc.DeleteAssignment(u.ID, u.Role == auth.RoleAdmin, id); err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.Message(c, "任务已删除")
}

func (h *Handler) CreateAutoDailyTasks(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	var req CreateAutoDailyTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "请求格式错误")
		return
	}
	items, err := h.svc.CreateAutoDailyTasks(u.ID, req)
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.Created(c, items)
}

func (h *Handler) ListAutoDailyTasks(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	items, err := h.svc.ListAutoDailyTasks(u.ID, u.Role == auth.RoleAdmin)
	if err != nil {
		httpx.InternalError(c, "获取自动每日任务失败")
		return
	}
	httpx.OK(c, items)
}

func (h *Handler) ToggleAutoDailyTask(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpx.BadRequest(c, "无效的规则 ID")
		return
	}
	var req ToggleAutoDailyTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "请求格式错误")
		return
	}
	if err := h.svc.ToggleAutoDailyTask(u.ID, u.Role == auth.RoleAdmin, id, req.IsActive); err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.Message(c, "规则状态已更新")
}

func (h *Handler) DeleteAutoDailyTask(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpx.BadRequest(c, "无效的规则 ID")
		return
	}
	if err := h.svc.DeleteAutoDailyTask(u.ID, u.Role == auth.RoleAdmin, id); err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.Message(c, "已删除规则")
}
