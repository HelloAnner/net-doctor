#!/bin/bash

# Net-Doctor 安装脚本
# 版本: 1.0.0

set -e

# 默认安装路径
INSTALL_DIR="/usr/local/bin"
CONFIG_DIR="/etc/net-doctor"
LOG_DIR="/var/log/net-doctor"

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}🚀 开始安装 Net-Doctor...${NC}"

# 检查权限
if [ "$EUID" -ne 0 ]; then
    echo -e "${YELLOW}⚠️  需要root权限进行安装，请使用sudo运行此脚本${NC}"
    exit 1
fi

# 检查是否已构建
if [ ! -f "net-doctor" ]; then
    echo -e "${RED}❌ 错误: 未找到net-doctor二进制文件，请先运行构建脚本${NC}"
    echo -e "   运行: ./scripts/build.sh"
    exit 1
fi

# 创建目录
echo "📁 创建目录..."
mkdir -p "$CONFIG_DIR"
mkdir -p "$LOG_DIR"

# 安装二进制文件
echo "📦 安装二进制文件..."
cp net-doctor "$INSTALL_DIR/"
chmod 755 "$INSTALL_DIR/net-doctor"

# 安装配置文件
echo "📄 安装配置文件..."
if [ -d "configs" ]; then
    cp configs/example.yaml "$CONFIG_DIR/"
    chmod 644 "$CONFIG_DIR/example.yaml"
fi

# 创建日志文件
echo "📝 设置日志文件..."
touch "$LOG_DIR/net-doctor.log"
chmod 644 "$LOG_DIR/net-doctor.log"

# 创建systemd服务文件（如果systemd可用）
if command -v systemctl &> /dev/null; then
    echo "🔧 创建systemd服务..."
    
    cat > /etc/systemd/system/net-doctor.service << EOF
[Unit]
Description=Net-Doctor Network Diagnostic Tool
After=network.target

[Service]
Type=simple
User=root
ExecStart=$INSTALL_DIR/net-doctor --config $CONFIG_DIR/example.yaml
Restart=always
RestartSec=5

# 日志配置
StandardOutput=append:$LOG_DIR/net-doctor.log
StandardError=append:$LOG_DIR/net-doctor.log

# 资源限制
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
EOF

    # 重新加载systemd
    systemctl daemon-reload
    
    echo -e "${GREEN}✅ systemd服务已创建${NC}"
    echo -e "   启动服务: systemctl start net-doctor"
    echo -e "   开机自启: systemctl enable net-doctor"
    echo -e "   查看日志: journalctl -u net-doctor -f"
fi

# 显示安装完成信息
echo ""
echo -e "${GREEN}🎉 Net-Doctor 安装完成!${NC}"
echo ""
echo "📋 安装详情:"
echo "   二进制文件: $INSTALL_DIR/net-doctor"
echo "   配置文件: $CONFIG_DIR/example.yaml"
echo "   日志文件: $LOG_DIR/net-doctor.log"
echo ""
echo "🚀 使用方法:"
echo "   1. 直接运行: net-doctor google.com:80"
echo "   2. 使用配置: net-doctor --config $CONFIG_DIR/example.yaml"
echo "   3. 查看帮助: net-doctor --help"
echo ""

if command -v systemctl &> /dev/null; then
    echo "🔧 服务管理:"
    echo "   启动服务: systemctl start net-doctor"
    echo "   停止服务: systemctl stop net-doctor"
    echo "   查看状态: systemctl status net-doctor"
    echo "   查看日志: journalctl -u net-doctor -f"
    echo ""
fi

echo -e "${GREEN}✅ 安装完成!${NC}"