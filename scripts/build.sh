#!/bin/bash
# Linux/macOS 构建脚本
# 类似 .NET 的 dotnet build

echo "Building Go project..."

# 创建输出目录
mkdir -p bin

# 编译项目
go build -o bin/server cmd/server/main.go

if [ $? -eq 0 ]; then
    echo "Build successful!"
    echo "Output: bin/server"
else
    echo "Build failed!"
    exit 1
fi
