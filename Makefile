# ===============================
# Makefile for react-go
# 适用于 MSYS2 / Git Bash / WSL / Linux / macOS
# （make 的 SHELL 需为 /bin/sh 兼容）
# ===============================

# ---- 变量配置 ----
# 可执行文件名（Windows 下加 .exe 后缀）
ifeq ($(OS),Windows_NT)
	EXE := app.exe
else
	EXE := app
endif

BIN_DIR := build/bin
WEB_DIR := build/web
GO_MAIN := ./cmd
GO_FLAGS := -ldflags="-s -w"
GO_OUTPUT := $(BIN_DIR)/$(EXE)
WEB_SRC := web

.PHONY: all build go-build web-build web-deps clean run run-web help

# ---- 默认目标 ----
all: build

## 构建全部：Go 后端 + Web 前端
build: go-build web-build

# ===============================
# Go 后端构建
# ===============================

## 编译 Go 后端，输出到 build/bin（目录不存在则自动创建）
go-build:
	@echo "==> Building Go backend..."
	@mkdir -p "$(BIN_DIR)"
	go build $(GO_FLAGS) -o "$(GO_OUTPUT)" "$(GO_MAIN)"
	@echo "==> Go backend built: $(GO_OUTPUT)"

# ===============================
# Web 前端构建
# ===============================

## 安装前端依赖（如未安装）
web-deps:
	@echo "==> Installing web dependencies..."
	cd $(WEB_SRC) && npm install

## 编译 Web 前端，输出到 build/web（可直接部署的静态文件）
web-build: web-deps
	@echo "==> Building web frontend..."
	@mkdir -p "$(WEB_DIR)"
	cd $(WEB_SRC) && npx tsc -b && npx vite build --outDir "../build/web" --emptyOutDir
	@echo "==> Web frontend built: build/web"

# ===============================
# 运行
# ===============================

## 编译并运行 Go 后端
run: go-build
	@echo "==> Running Go backend..."
	"$(GO_OUTPUT)"

## 开发模式：前端热更新（vite dev）
run-web:
	@echo "==> Starting web dev server..."
	cd $(WEB_SRC) && npm run dev

# ===============================
# 清理
# ===============================

## 清理 build 目录下的产物
clean:
	@echo "==> Cleaning build directory..."
	@rm -rf build/bin build/web
	@echo "==> Clean done."

# ===============================
# 帮助
# ===============================

help:
	@echo "Available targets:"
	@echo "  make build      - 构建全部（Go + Web）"
	@echo "  make go-build   - 仅编译 Go 后端到 build/bin"
	@echo "  make web-build  - 仅构建 Web 前端到 build/web"
	@echo "  make web-deps   - 安装 Web 前端依赖"
	@echo "  make run        - 编译并运行 Go 后端"
	@echo "  make run-web    - 启动 Web 前端开发服务器（热更新）"
	@echo "  make clean      - 清理 build 目录产物"
	@echo "  make help       - 显示此帮助信息"
