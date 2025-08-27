#!/bin/bash

# Net-Doctor 构建脚本 - Linux AMD64 版本
# 版本: 1.0.0

echo "🚀 开始构建 Net-Doctor (Linux AMD64)..."

# 检查Go是否安装
if ! command -v go &> /dev/null; then
    echo "❌ 错误: 未找到Go编译器，请先安装Go"
    exit 1
fi

# 检查Go版本
GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
REQUIRED_VERSION="1.21"

if [ "$(printf '%s\n' "$REQUIRED_VERSION" "$GO_VERSION" | sort -V | head -n1)" != "$REQUIRED_VERSION" ]; then
    echo "❌ 错误: Go版本需要 >= $REQUIRED_VERSION，当前版本: $GO_VERSION"
    exit 1
fi

echo "✅ Go版本检查通过: $GO_VERSION"

# 设置输出文件名
OUTPUT_FILE="net-doctor-linux-amd64"

# 清理旧构建
if [ -f "$OUTPUT_FILE" ]; then
    rm -f "$OUTPUT_FILE"
    echo "🧹 已清理旧构建文件"
fi

# 下载依赖
echo "📦 下载依赖..."
go mod download

# 交叉编译 Linux AMD64
echo "🔨 构建 Net-Doctor (Linux AMD64)..."
export GOOS=linux
export GOARCH=amd64
export CGO_ENABLED=0

if go build -ldflags="-s -w" -o "$OUTPUT_FILE" ./cmd/net-doctor; then
    echo "✅ 构建成功!"
    
    # 显示构建信息
    echo ""
    echo "📋 构建信息:"
    echo "   二进制文件: $(pwd)/$OUTPUT_FILE"
    echo "   文件大小: $(du -h $OUTPUT_FILE | awk '{print $1}')"
    echo "   目标平台: Linux AMD64"
    echo "   Go版本: $GO_VERSION"
    echo ""
    echo "🎉 Net-Doctor Linux AMD64 构建完成!"
    echo ""
    echo "使用说明:"
    echo "  1. 上传到 Linux 服务器"
    echo "  2. 添加执行权限: chmod +x $OUTPUT_FILE"
    echo "  3. 运行: ./$OUTPUT_FILE <host:port> [--tcp-interval 10m]"
    echo "  4. 获取帮助: ./$OUTPUT_FILE --help"
else
    echo "❌ 构建失败"
    exit 1
fi