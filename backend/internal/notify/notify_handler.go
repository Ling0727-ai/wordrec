package notify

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

func (h *Handler) List(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	items, err := h.svc.List(u.ID, u.Role == auth.RoleAdmin)
	if err != nil {
		httpx.InternalError(c, "获取 Webhook 列表失败")
		return
	}
	httpx.OK(c, items)
}

func (h *Handler) Create(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	var req CreateWebhookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "请求格式错误")
		return
	}
	item, err := h.svc.Create(u.ID, req)
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.Created(c, item)
}

func (h *Handler) Update(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpx.BadRequest(c, "无效的 Webhook ID")
		return
	}
	var req UpdateWebhookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "请求格式错误")
		return
	}
	if err := h.svc.Update(u.ID, u.Role == auth.RoleAdmin, id, req); err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.Message(c, "已更新 Webhook")
}

func (h *Handler) Delete(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpx.BadRequest(c, "无效的 Webhook ID")
		return
	}
	if err := h.svc.Delete(u.ID, u.Role == auth.RoleAdmin, id); err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.Message(c, "已删除 Webhook")
}

func (h *Handler) Test(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpx.BadRequest(c, "无效的 Webhook ID")
		return
	}
	if err := h.svc.TestSend(u.ID, u.Role == auth.RoleAdmin, id); err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.Message(c, "测试消息已发送")
}

func (h *Handler) DiscoverTelegramChats(c *gin.Context) {
	var req DiscoverTelegramChatsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "请求格式错误")
		return
	}
	res, err := h.svc.DiscoverTelegramChats(req.BotToken)
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.OK(c, res)
}

func (h *Handler) InitTelegramBot(c *gin.Context) {
	var req DiscoverTelegramChatsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "请求格式错误")
		return
	}
	res, err := h.svc.InitTelegramBot(req.BotToken)
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.OK(c, res)
}
