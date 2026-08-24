package v1

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// 允许的图片扩展名（白名单，防任意文件上传）
var allowedImageExts = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true,
}

// 限制上传大小：5MB
const maxUploadSize = 5 << 20

// uploadImage 头像/图片上传
// POST /api/v1/upload
// form-data 字段: file
// 返回: { "url": "/uploads/xxx.png" }
// 需鉴权
func (h *Handler) uploadImage(c *gin.Context) {
	// 限制请求体大小
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadSize)

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "文件读取失败或超过 5MB 限制"})
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !allowedImageExts[ext] {
		c.JSON(http.StatusBadRequest, gin.H{"message": "仅支持 jpg/jpeg/png/gif/webp 格式"})
		return
	}

	// 存储目录：exe 同级的 ../uploads/（exe 在 build/bin/，uploads 在 build/uploads/）
	execPath, err := os.Executable()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	uploadDir := filepath.Join(filepath.Dir(execPath), "..", "uploads")
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	// 用时间戳 + 随机后缀避免重名
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	dst := filepath.Join(uploadDir, filename)

	if err := c.SaveUploadedFile(file, dst); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	// 返回前端可访问的 URL（gateway 配 /uploads 静态服务）
	c.JSON(http.StatusOK, gin.H{
		"message": "上传成功",
		"url":     "/uploads/" + filename,
	})
}
