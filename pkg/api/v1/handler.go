package v1

import (
	"database/sql"
	"net/http"

	"react-go/pkg/worker"

	"github.com/gin-gonic/gin"
)

// Handler 处理 v1 版本的所有 RESTful API 请求
type Handler struct {
	sqlManager *worker.SQLManager
}

func NewHandler(sqlManager *worker.SQLManager) *Handler {
	return &Handler{sqlManager: sqlManager}
}

// RegisterRoutes 在 gin 路由组上注册 v1 路由
// RESTful 设计：
//
//	POST   /users          注册（创建用户）
//	POST   /sessions       登录（创建会话）
//	PATCH  /users/password 重置密码（部分更新用户密码）
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/users", h.register)
	rg.POST("/sessions", h.login)
	rg.PATCH("/users/password", h.resetPassword)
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

	// 检查用户名是否已存在
	var existing string
	err := h.sqlManager.DB.QueryRow(
		"SELECT name FROM user WHERE name = ?", req.Username,
	).Scan(&existing)
	if err == nil {
		c.JSON(http.StatusConflict, gin.H{"message": "用户名已存在"})
		return
	}
	if err != sql.ErrNoRows {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	// 写入用户（TODO: 密码应加密存储，后续接入 bcrypt）
	_, err = h.sqlManager.DB.Exec(
		"INSERT INTO user (name, password) VALUES (?, ?)",
		req.Username, req.Password,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "注册成功"})
}

// login 用户登录
// POST /api/v1/sessions
// 请求体: { "username": "...", "password": "..." }
func (h *Handler) login(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	var storedPassword string
	err := h.sqlManager.DB.QueryRow(
		"SELECT password FROM user WHERE name = ?", req.Username,
	).Scan(&storedPassword)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "用户名或密码错误"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	// TODO: 后续用 bcrypt.CompareHashAndPassword 校验
	if storedPassword != req.Password {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "用户名或密码错误"})
		return
	}

	// TODO: 生成 JWT token 并返回
	c.JSON(http.StatusOK, gin.H{
		"message": "登录成功",
		"token":   "placeholder-token",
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

	// 注意：当前 user 表没有 email 字段，这里按 username 模拟
	// 后续应在 user 表添加 email 字段，并按 email 查询
	res, err := h.sqlManager.DB.Exec(
		"UPDATE user SET password = ? WHERE name = ?", req.NewPassword, req.Email,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "用户不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "密码重置成功"})
}
