APP      := leaf
BIN_DIR  := bin
IMAGE    ?= leaf:latest
GOFLAGS  := -trimpath
LDFLAGS  := -s -w

.PHONY: all build run test cover vet fmt tidy docker docker-run clean help

all: build

## build: 编译静态二进制到 bin/
build:
	mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(APP) ./cmd

## run: 本地运行（测试模式，无需 K8s/Redis）
run:
	go run ./cmd/main.go

## test: 运行全部单测
test:
	go test ./... -count=1

## cover: 生成覆盖率报告 coverage.out
cover:
	go test ./... -count=1 -coverprofile=coverage.out
	go tool cover -func=coverage.out

## vet: 静态检查
vet:
	go vet ./...

## fmt: 格式化
fmt:
	gofmt -l -w .

## tidy: 整理依赖
tidy:
	go mod tidy

## docker: 构建镜像
docker:
	docker build -t $(IMAGE) .

## docker-run: 本地起容器，映射业务与指标端口
docker-run:
	docker run --rm -p 8080:8080 -p 9090:9090 $(IMAGE)

## clean: 清理产物
clean:
	go clean
	rm -rf $(BIN_DIR) coverage.out

## help: 列出可用目标
help:
	@echo "用法: make <target>"
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## /  /'
