# 应用名称
APP_NAME=suigate-admin

# 入口文件
MAIN=main.go

# 编译输出目录
BUILD_DIR=build

# Go 参数
GO=go

.PHONY: help run build clean fmt vet test tidy dev

help:
	@echo "Available commands:"
	@echo "  make run      - 运行项目"
	@echo "  make dev      - 热更新运行(air)"
	@echo "  make build    - 编译项目"
	@echo "  make clean    - 删除编译文件"
	@echo "  make fmt      - 格式化代码"
	@echo "  make vet      - 静态检查"
	@echo "  make test     - 执行测试"
	@echo "  make tidy     - 整理依赖"

# 直接运行
run:
	$(GO) run $(MAIN)

# 使用 air 热更新
dev:
	air

# 编译
build:
	@mkdir -p $(BUILD_DIR)
	$(GO) build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN)

# 删除编译文件
clean:
	rm -rf $(BUILD_DIR)

# 格式化
fmt:
	$(GO) fmt ./...

# 静态检查
vet:
	$(GO) vet ./...

# 测试
test:
	$(GO) test ./...

# 整理依赖
tidy:
	$(GO) mod tidy

# Linux 发布
linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
	go build -ldflags="-s -w" \
	-o build/$(APP_NAME) $(MAIN)

# Windows 发布
windows:
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
	go build -ldflags="-s -w" \
	-o build/$(APP_NAME).exe $(MAIN)