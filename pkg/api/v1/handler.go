package v1

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"react-go/pkg/auth"
	"react-go/pkg/entity"
	"react-go/pkg/worker"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// Handler 处理 v1 版本的所有 RESTful API 请求
type Handler struct {
	sqlManager *worker.SQLManager
	auth       *auth.Service
	system     *worker.SystemUsage
}

func NewHandler(sqlManager *worker.SQLManager, auth *auth.Service, system *worker.SystemUsage) *Handler {
	return &Handler{sqlManager: sqlManager, auth: auth, system: system}
}

// RegisterRoutes 在 gin 路由组上注册 v1 路由
// RESTful 设计：
//
//	POST   /users            注册（创建用户）
//	POST   /sessions         登录（创建会话，返回 access+refresh token）
//	POST   /sessions/refresh 用 refresh token 换新 access token
//	DELETE /sessions         登出（吊销 refresh token）
//	PATCH  /users/password   重置密码
//	GET    /users/me         当前登录用户信息（需鉴权）
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	// 公开路由
	rg.POST("/users", h.register)
	rg.POST("/sessions", h.login)
	rg.POST("/sessions/refresh", h.refreshSession)
	rg.PATCH("/users/password", h.resetPassword)
	// 系统用量（公开，仅返回最近一次采样的快照）
	rg.GET("/system/usage", h.systemUsage)

	// 需要鉴权的路由
	authed := rg.Group("/", authMiddleware)
	authed.GET("/users/me", h.me)
	authed.DELETE("/sessions", h.logout)
	// 成员：公开浏览接口（游客可见）放公开组，写操作需鉴权
	rg.GET("/members", h.listMembers)
	rg.GET("/members/:id", h.getMember)
	rg.GET("/members/:id/detail", h.getMemberDetail)
	authed.GET("/members/mine", h.listMyMembers)
	authed.POST("/members", h.createMember)
	authed.PUT("/members/:id", h.updateMember)
	authed.DELETE("/members/:id", h.deleteMember)
	authed.PUT("/members/:id/detail", h.saveMemberDetail)
	// 头像/图片上传
	authed.POST("/upload", h.uploadImage)
}

// register 注册新用户
// POST /api/v1/users
// 请求体: { "username": "...", "email": "...", "password": "..." }
func (h *Handler) register(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required,min=3"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	user := entity.NewUser(req.Username, req.Password)
	user.SetEmail(req.Email)
	err := h.sqlManager.CreateUser(user)
	if errors.Is(err, worker.ErrUserExists) {
		c.JSON(http.StatusConflict, gin.H{"message": "用户名或邮箱已存在"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "注册成功"})
}

// login 用户登录
// POST /api/v1/sessions
// 请求体: { "username": "...", "password": "..." }
// 返回: access token + refresh token
func (h *Handler) login(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	user, err := h.sqlManager.GetUserByName(req.Username)
	if errors.Is(err, worker.ErrUserNotFound) {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "用户名或密码错误"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	// 校验密码（统一错误信息，避免暴露用户是否存在）
	if err := bcrypt.CompareHashAndPassword([]byte(user.GetPassword()), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "用户名或密码错误"})
		return
	}

	// 签发 access token (JWT)
	accessToken, accessExp, err := h.auth.IssueAccessToken(user.GetID(), user.GetName())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	// 生成 refresh token，哈希后入库
	refreshToken, refreshExp, err := h.auth.GenerateRefreshToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	rt := entity.NewRefreshToken(user.GetID(), h.auth.HashRefreshToken(refreshToken), refreshExp)
	if err := h.sqlManager.CreateRefreshToken(rt); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "登录成功",
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"expires_at":    accessExp.Unix(),
	})
}

// refreshSession 用 refresh token 换新 access token
// POST /api/v1/sessions/refresh
// 请求体: { "refresh_token": "..." }
// 返回: 新的 access token
func (h *Handler) refreshSession(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	rt, err := h.sqlManager.GetRefreshTokenByHash(req.RefreshToken)
	if errors.Is(err, worker.ErrTokenNotFound) {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "refresh token 无效"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	// 检查吊销/过期（防重放）
	if rt.IsRevoked() {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "refresh token 已吊销"})
		return
	}
	if rt.IsExpired() {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "refresh token 已过期"})
		return
	}

	// 取用户信息签新 access token
	user, err := h.sqlManager.GetUserByID(rt.GetUserID())
	if errors.Is(err, worker.ErrUserNotFound) {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "用户不存在"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	accessToken, accessExp, err := h.auth.IssueAccessToken(user.GetID(), user.GetName())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "刷新成功",
		"access_token": accessToken,
		"expires_at":   accessExp.Unix(),
	})
}

// logout 登出，吊销当前 refresh token
// DELETE /api/v1/sessions
// 请求体: { "refresh_token": "..." }
// 需鉴权（access token）
func (h *Handler) logout(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	rt, err := h.sqlManager.GetRefreshTokenByHash(req.RefreshToken)
	if errors.Is(err, worker.ErrTokenNotFound) {
		c.JSON(http.StatusOK, gin.H{"message": "已登出"}) // 幂等：找不到也返回成功
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	if err := h.sqlManager.RevokeRefreshToken(rt.GetID()); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已登出"})
}

// me 返回当前登录用户信息（演示鉴权中间件）
// GET /api/v1/users/me
// 需鉴权（access token）
func (h *Handler) me(c *gin.Context) {
	userID := c.GetInt("uid")
	username := c.GetString("username")

	user, err := h.sqlManager.GetUserByID(userID)
	if errors.Is(err, worker.ErrUserNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"message": "用户不存在"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":         user.GetID(),
		"username":   user.GetName(),
		"email":      user.GetEmail(),
		"created_at": user.GetCreatedAt().Format(time.RFC3339),
		"_self":      username, // 来自 token 的用户名（便于调试）
	})
}

// resetPassword 重置密码
// PATCH /api/v1/users/password
// 请求体: { "email": "...", "newPassword": "..." }
func (h *Handler) resetPassword(c *gin.Context) {
	var req struct {
		Email       string `json:"email" binding:"required,email"`
		NewPassword string `json:"newPassword" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	// 按 email 查找用户（DAO 内部用 email_hash 等值匹配）
	user, err := h.sqlManager.GetUserByEmail(req.Email)
	if errors.Is(err, worker.ErrUserNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"message": "用户不存在"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	// 用用户名作为更新定位（DAO 内部 bcrypt 哈希新密码）
	if err := h.sqlManager.UpdatePassword(user.GetName(), req.NewPassword); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	// 改密后吊销该用户所有 refresh token（强制其他设备重新登录）
	_ = h.sqlManager.RevokeAllRefreshTokens(user.GetID())

	c.JSON(http.StatusOK, gin.H{"message": "密码重置成功"})
}

// systemUsage 返回最近一次采样的系统用量快照
// GET /api/v1/system/usage
// 后端定时（5s）采集，此接口直接返回缓存值，不阻塞采样
func (h *Handler) systemUsage(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "ok",
		"data": gin.H{
			"cpuUsage":    h.system.GetCPUUsage(),
			"memoryUsage": h.system.GetMemoryUsage(),
			"diskUsage":   h.system.GetDiskUsage(),
		},
	})
}

// extractBearer 从 Authorization 头提取 Bearer token
func extractBearer(header string) string {
	const prefix = "Bearer "
	if len(header) > len(prefix) && strings.EqualFold(header[:len(prefix)], prefix) {
		return header[len(prefix):]
	}
	return ""
}
