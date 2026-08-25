package api

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"time"

	v1 "react-go/pkg/api/v1"
	"react-go/pkg/auth"
	"react-go/pkg/worker"

	"github.com/gin-gonic/gin"
)

// Gateway HTTP 网关，负责注册路由并启动 HTTP 服务
type Gateway struct {
	ctx        context.Context
	server     *http.Server
	router     *gin.Engine
	sqlManager *worker.SQLManager
	auth       *auth.Service
	system     *worker.SystemUsage
}

func NewGateway(ctx context.Context, sqlManager *worker.SQLManager, auth *auth.Service, system *worker.SystemUsage) *Gateway {
	return &Gateway{ctx: ctx, sqlManager: sqlManager, auth: auth, system: system}
}

func (g *Gateway) Initialize(ctx context.Context) error {
	g.ctx = ctx
	gin.SetMode(gin.DebugMode)
	g.router = gin.New()
	// 请求日志：输出每个 API 的方法、路径、状态码、耗时
	g.router.Use(gin.Logger())
	// 错误恢复中间件：panic 时返回 500 而不是崩溃
	g.router.Use(gin.Recovery())

	// 注册 v1 路由组，传入 JWT 鉴权中间件
	v1Group := g.router.Group("/api/v1")
	handler := v1.NewHandler(g.sqlManager, g.auth, g.system)
	handler.RegisterRoutes(v1Group, v1.AuthMiddleware(g.auth))

	// 静态文件服务：上传的图片通过 /uploads/* 访问
	// 目录位于 exe 同级的 ../uploads/（exe 在 build/bin/，uploads 在 build/uploads/）
	execPath, _ := os.Executable()
	uploadsDir := filepath.Join(filepath.Dir(execPath), "..", "uploads")
	g.router.Static("/uploads", uploadsDir)

	// 启动 HTTP 服务（非阻塞）
	g.server = &http.Server{
		Addr:    ":8080",
		Handler: g.router,
	}
	go func() {
		if err := g.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			println("HTTP server error:", err.Error())
		}
	}()

	return nil
}

func (g *Gateway) Deinitialize() error {
	// 优雅关闭 HTTP 服务
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return g.server.Shutdown(ctx)
}
