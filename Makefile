.PHONY: run build test tidy fmt vet clean help

APP := kubesage
PKG := ./...

# CGO_ENABLED=0：纯静态内部链接。
# 在较新的 macOS（Darwin 25+）上，CGO 默认外部链接会生成缺少 LC_UUID 的二进制，
# 被 dyld 拒绝执行；关闭 CGO 走内部链接即可规避。同时也有利于容器化部署。
export CGO_ENABLED := 0

## run: 本地运行（go run）
run:
	go run ./cmd/kubesage

## build: 编译二进制到 bin/
build:
	mkdir -p bin
	go build -o bin/$(APP) ./cmd/kubesage

## test: 跑测试
test:
	go test -race -cover $(PKG)

## tidy: 整理依赖
tidy:
	go mod tidy

## fmt: 格式化
fmt:
	gofmt -s -w .

## vet: 静态检查
vet:
	go vet $(PKG)

## clean: 清理产物
clean:
	rm -rf bin/ coverage.txt coverage.html

help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## //'
