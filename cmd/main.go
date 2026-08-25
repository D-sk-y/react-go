package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"react-go/pkg/api"
	"react-go/pkg/auth"
	"react-go/pkg/config"
	"react-go/pkg/security"
	"react-go/pkg/worker"

	"syscall"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/jmoiron/sqlx"
)

func main() {
	println("App is running")
	// 初始化配置
	config := config.NewConfig()
	db, err := sqlx.Connect(config.SQL.Driver, fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true",
		config.SQL.User, config.SQL.Password, config.SQL.Host, config.SQL.Port, config.SQL.Name))
	if err != nil {
		panic(err)
	}

	// 初始化系统
	sys := worker.NewSystemUsage()

	// 初始化模块
	peoples := worker.NewPeoples()
	defer peoples.Deinitialize()

	// 初始化加密器（用于 email 等敏感字段的对称加密与哈希）
	encryptor, err := security.NewEncryptor(config.Secret)
	if err != nil {
		panic(err)
	}

	// 初始化 auth 服务（JWT 签发/校验 + refresh token 生成/哈希）
	authService, err := auth.New(config.Secret, config.JWT.AccessTTL, config.JWT.RefreshTTL)
	if err != nil {
		panic(err)
	}

	// 初始化SQL管理器
	sqlManager := worker.NewSQLManager(db.DB, encryptor)
	defer sqlManager.Close()

	// 创建一个可取消的上下文
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	//  添加对象
	peoples.AddPeople("sqlManager", sqlManager)
	peoples.AddPeople("gateway", api.NewGateway(ctx, sqlManager, authService, sys))

	go initialize(ctx, peoples, sys)

	// 等待退出信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	println("App is done")
}

func initialize(ctx context.Context, peoples *worker.Peoples, sys *worker.SystemUsage) {
	// 初始化模块
	peoples.Initialize(ctx)
	// 每秒发布一次模块状态
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		// 当上下文被取消时，退出循环
		case <-ctx.Done():
			return
		// 当定时器触发时，打印当前时间
		case <-ticker.C:
			// fmt.Println("App Status:", time.Now().Format("2006-01-02 15:04:05"))
			sys.TickSystemUsage()
		}
	}
}
