package study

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

func (h *Handler) Overview(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	ov, err := h.svc.Overview(u.ID)
	if err != nil {
		httpx.InternalError(c, "获取学习概览失败")
		return
	}
	httpx.OK(c, ov)
}

func (h *Handler) ForgettingCurve(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	fc, err := h.svc.ForgettingCurve(u.ID)
	if err != nil {
		httpx.InternalError(c, "获取遗忘曲线失败")
		return
	}
	httpx.OK(c, fc)
}

func (h *Handler) Session(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	mode := c.DefaultQuery("mode", "all")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	res, err := h.svc.BuildSession(u.ID, mode, limit)
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.OK(c, res)
}

func (h *Handler) RecordAnswer(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	var req SingleAnswerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "请求格式错误")
		return
	}
	res, err := h.svc.RecordSingleAnswer(u.ID, req)
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.OK(c, res)
}

func (h *Handler) Submit(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	var req SubmitSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "请求格式错误")
		return
	}
	rec, err := h.svc.SubmitSession(u.ID, req)
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.Created(c, rec)
}

func (h *Handler) Mistakes(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	items, err := h.svc.ListMistakes(u.ID, c.Query("q"))
	if err != nil {
		httpx.InternalError(c, "获取错题本失败")
		return
	}
	httpx.OK(c, items)
}

func (h *Handler) RemoveMistake(c *gin.Context) {
	u, _ := auth.CurrentUser(c)
	wid, err := strconv.ParseInt(c.Param("wid"), 10, 64)
	if err != nil {
		httpx.BadRequest(c, "无效的单词 ID")
		return
	}
	if err := h.svc.RemoveMistake(u.ID, wid); err != nil {
		httpx.InternalError(c, "移除错题失败")
		return
	}
	httpx.Message(c, "已移出错题本")
}
