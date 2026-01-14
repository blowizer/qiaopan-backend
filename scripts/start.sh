#!/bin/bash

# 桥畔系统后端启动脚本

set -e

cd "$(dirname "$0")/.."

echo "=========================================="
echo "桥畔系统后端服务"
echo "=========================================="

# 检查 Go 是否安装
if ! command -v go &> /dev/null; then
    echo "错误: 未找到 Go，请先安装 Go 1.21+"
    exit 1
fi

# 检查依赖
if [ ! -f "go.mod" ]; then
    echo "初始化 Go 模块..."
    go mod init qiaopan/backend
fi

echo "安装依赖..."
go mod download

# 创建数据目录
mkdir -p data

# 检查环境变量文件
if [ ! -f ".env" ]; then
    if [ -f ".env.example" ]; then
        echo "复制 .env.example 为 .env..."
        cp .env.example .env
        echo "请编辑 .env 文件配置数据库等信息"
    fi
fi

echo "启动服务..."
go run main.go

