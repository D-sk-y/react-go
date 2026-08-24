package v1

import (
	"errors"
	"net/http"
	"strconv"

	"react-go/pkg/entity"
	"react-go/pkg/worker"

	"github.com/gin-gonic/gin"
)

// listMembers 获取全部成员列表（公开浏览）
// GET /api/v1/members?limit=20&offset=0
// 需鉴权
func (h *Handler) listMembers(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "0"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	list, err := h.sqlManager.ListMembers(limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	if list == nil {
		list = []*entity.Member{}
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "ok",
		"data":    list,
	})
}

// listMyMembers 获取当前登录用户创建的成员列表（UserView "我的角色" 用）
// GET /api/v1/members/mine
// 需鉴权
func (h *Handler) listMyMembers(c *gin.Context) {
	userID := c.GetInt("uid")
	list, err := h.sqlManager.ListMembersByCreator(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	if list == nil {
		list = []*entity.Member{}
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "ok",
		"data":    list,
	})
}

// getMember 获取单个成员详情
// GET /api/v1/members/:id
// 需鉴权
func (h *Handler) getMember(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "无效的成员 ID"})
		return
	}

	m, err := h.sqlManager.GetMemberByID(id)
	if errors.Is(err, worker.ErrMemberNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"message": "成员不存在"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "ok",
		"data":    m,
	})
}

// createMember 创建成员，created_by 绑定当前登录用户
// POST /api/v1/members
// 请求体: { "name": "...", "avatar": "...", "genre": "...", "preference": "..." }
// 需鉴权
func (h *Handler) createMember(c *gin.Context) {
	var req struct {
		Name       string `json:"name" binding:"required"`
		Avatar     string `json:"avatar"`
		Genre      string `json:"genre"`
		Preference string `json:"preference"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	userID := c.GetInt("uid")
	m := entity.NewMember(req.Name)
	m.Avatar = req.Avatar
	m.Genre = req.Genre
	m.Preference = req.Preference

	if err := h.sqlManager.CreateMember(m, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"message": "创建成功",
		"data":    m,
	})
}

// updateMember 更新成员基础信息（仅创建者可改）
// PUT /api/v1/members/:id
// 请求体: { "name": "...", "avatar": "...", "genre": "...", "preference": "..." }
// 需鉴权
func (h *Handler) updateMember(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "无效的成员 ID"})
		return
	}

	var req struct {
		Name       string `json:"name" binding:"required"`
		Avatar     string `json:"avatar"`
		Genre      string `json:"genre"`
		Preference string `json:"preference"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	// 权限校验：只有创建者可改
	m, err := h.sqlManager.GetMemberByID(id)
	if errors.Is(err, worker.ErrMemberNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"message": "成员不存在"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	if !m.BelongsTo(c.GetInt("uid")) {
		c.JSON(http.StatusForbidden, gin.H{"message": "无权修改：仅创建者可编辑"})
		return
	}

	m.Name = req.Name
	m.Avatar = req.Avatar
	m.Genre = req.Genre
	m.Preference = req.Preference
	if err := h.sqlManager.UpdateMember(m); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "更新成功",
		"data":    m,
	})
}

// deleteMember 删除成员（仅创建者可删，member_detail 因外键级联一并删除）
// DELETE /api/v1/members/:id
// 需鉴权
func (h *Handler) deleteMember(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "无效的成员 ID"})
		return
	}

	m, err := h.sqlManager.GetMemberByID(id)
	if errors.Is(err, worker.ErrMemberNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"message": "成员不存在"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	if !m.BelongsTo(c.GetInt("uid")) {
		c.JSON(http.StatusForbidden, gin.H{"message": "无权删除：仅创建者可删除"})
		return
	}

	if err := h.sqlManager.DeleteMember(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// getMemberDetail 读取成员详情介绍
// GET /api/v1/members/:id/detail
// 需鉴权
func (h *Handler) getMemberDetail(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "无效的成员 ID"})
		return
	}

	// 确认成员存在
	if _, err := h.sqlManager.GetMemberByID(id); err != nil {
		if errors.Is(err, worker.ErrMemberNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": "成员不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	d, err := h.sqlManager.GetMemberDetail(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "ok",
		"data":    d,
	})
}

// saveMemberDetail 保存成员详情介绍（仅创建者可改）
// PUT /api/v1/members/:id/detail
// 请求体: { "content": "..." }
// 需鉴权
func (h *Handler) saveMemberDetail(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "无效的成员 ID"})
		return
	}

	var req struct {
		Content string `json:"content"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	// 权限校验：只有创建者可改详情
	m, err := h.sqlManager.GetMemberByID(id)
	if errors.Is(err, worker.ErrMemberNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"message": "成员不存在"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	if !m.BelongsTo(c.GetInt("uid")) {
		c.JSON(http.StatusForbidden, gin.H{"message": "无权修改：仅创建者可编辑"})
		return
	}

	d := entity.NewMemberDetail(id, req.Content)
	if err := h.sqlManager.SaveMemberDetail(d); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "详情已保存"})
}
