.PHONY: run build test clean deps

# 运行服务
run:
	go run main.go

# 编译
build:
	go build -o qiaopan main.go

# 测试
test:
	go test ./...

# 清理
clean:
	rm -f qiaopan
	rm -rf data/*.db

# 安装依赖
deps:
	go mod download
	go mod tidy

# 格式化代码
fmt:
	go fmt ./...

# 代码检查
lint:
	golangci-lint run

# 初始化数据库
init-db:
	go run main.go

