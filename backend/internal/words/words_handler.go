package words

import (
	"io"
	"strconv"
	"strings"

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
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "30"))

	var excludeStudiedBy []int64
	if raw := strings.TrimSpace(c.Query("exclude_studied_by")); raw != "" &&
		(u.Role == auth.RoleMiniAdmin || u.Role == auth.RoleAdmin) {
		for _, part := range strings.Split(raw, ",") {
			if id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64); err == nil && id > 0 {
				excludeStudiedBy = append(excludeStudiedBy, id)
			}
		}
	}

	res, err := h.svc.List(WordListQuery{
		Query:            c.Query("q"),
		POS:              c.Query("pos"),
		Source:           c.Query("source"),
		Difficulty:       c.Query("difficulty"),
		Filter:           c.DefaultQuery("filter", "all"),
		Sort:             c.DefaultQuery("sort", "id_asc"),
		Page:             page,
		PageSize:         pageSize,
		StudentUID:       u.ID,
		ExcludeStudiedBy: excludeStudiedBy,
	})
	if err != nil {
		httpx.InternalError(c, "查询单词失败")
		return
	}
	httpx.OK(c, res)
}

func (h *Handler) ListPOS(c *gin.Context) {
	items, err := h.svc.ListPOS()
	if err != nil {
		httpx.InternalError(c, "获取词性列表失败")
		return
	}
	httpx.OK(c, items)
}

func (h *Handler) ListIDs(c *gin.Context) {
	ids, err := h.svc.ListIDs(WordListQuery{
		Query:      c.Query("q"),
		POS:        c.Query("pos"),
		Source:     c.Query("source"),
		Difficulty: c.Query("difficulty"),
	})
	if err != nil {
		httpx.InternalError(c, "获取单词 ID 列表失败")
		return
	}
	httpx.OK(c, ids)
}

func (h *Handler) ListTags(c *gin.Context) {
	tags, err := h.svc.ListTags()
	if err != nil {
		httpx.InternalError(c, "获取词库标签失败")
		return
	}
	httpx.OK(c, tags)
}

func (h *Handler) ListPresets(c *gin.Context) {
	httpx.OK(c, WordBankPresets)
}

func (h *Handler) PullWordBank(c *gin.Context) {
	var req PullWordBankRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "请求格式错误")
		return
	}
	res, err := h.svc.PullWordBank(req)
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.OK(c, res)
}

func (h *Handler) AutoTag(c *gin.Context) {
	res, err := h.svc.AutoTagMissingWords()
	if err != nil {
		httpx.InternalError(c, "自动标注标签失败")
		return
	}
	httpx.OK(c, res)
}

func (h *Handler) CalibrateDifficulty(c *gin.Context) {
	res, err := h.svc.CalibrateDifficultyByFrequency()
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.OK(c, res)
}

func (h *Handler) CreateWord(c *gin.Context) {
	var req UpsertWordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "请求格式错误")
		return
	}
	w, err := h.svc.CreateWord(req)
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.Created(c, w)
}

func (h *Handler) UpdateWord(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpx.BadRequest(c, "无效的单词 ID")
		return
	}
	var req UpsertWordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "请求格式错误")
		return
	}
	w, err := h.svc.UpdateWord(id, req)
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.OK(c, w)
}

func (h *Handler) DeleteWord(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpx.BadRequest(c, "无效的单词 ID")
		return
	}
	if err := h.svc.DeleteWord(id); err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.Message(c, "单词已删除")
}

func (h *Handler) BatchDeleteWords(c *gin.Context) {
	var req BatchDeleteWordsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "请求格式错误")
		return
	}
	n, err := h.svc.BatchDeleteWords(req.IDs)
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.OK(c, BatchResult{Affected: n})
}

func (h *Handler) BatchUpdateWords(c *gin.Context) {
	var req BatchUpdateWordsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "请求格式错误")
		return
	}
	n, err := h.svc.BatchUpdateWords(req)
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.OK(c, BatchResult{Affected: n})
}

func (h *Handler) Import(c *gin.Context) {
	format := strings.ToLower(strings.TrimSpace(c.DefaultQuery("format", "auto")))
	mode := c.DefaultQuery("mode", "skip")

	// Support multipart file upload first.
	if file, header, err := c.Request.FormFile("file"); err == nil {
		defer file.Close()
		raw, readErr := io.ReadAll(io.LimitReader(file, 10<<20))
		if readErr != nil {
			httpx.BadRequest(c, "读取上传文件失败")
			return
		}
		if mode == "skip" {
			if m := c.PostForm("mode"); m != "" {
				mode = m
			}
		}
		ext := strings.ToLower(header.Filename)
		if format == "json" || (format == "auto" && strings.HasSuffix(ext, ".json")) {
			res, err := h.svc.ImportRawJSON(raw, mode)
			if err != nil {
				httpx.BadRequest(c, err.Error())
				return
			}
			httpx.OK(c, res)
			return
		}
		res, err := h.svc.ImportCSV(string(raw), mode)
		if err != nil {
			httpx.BadRequest(c, err.Error())
			return
		}
		httpx.OK(c, res)
		return
	}

	// Otherwise parse raw body (CSV or JSON).
	raw, err := io.ReadAll(io.LimitReader(c.Request.Body, 10<<20))
	if err != nil {
		httpx.BadRequest(c, "读取请求体失败")
		return
	}
	if len(raw) == 0 {
		httpx.BadRequest(c, "导入内容为空")
		return
	}

	if format == "csv" {
		res, err := h.svc.ImportCSV(string(raw), mode)
		if err != nil {
			httpx.BadRequest(c, err.Error())
			return
		}
		httpx.OK(c, res)
		return
	}

	trimmed := strings.TrimSpace(string(raw))
	if format == "json" || (format == "auto" && strings.HasPrefix(trimmed, "{")) {
		res, err := h.svc.ImportRawJSON(raw, mode)
		if err != nil {
			httpx.BadRequest(c, err.Error())
			return
		}
		httpx.OK(c, res)
		return
	}

	res, err := h.svc.ImportCSV(string(raw), mode)
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	httpx.OK(c, res)
}
