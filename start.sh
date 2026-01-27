#!/bin/bash

# MyClawdBot 启动脚本

echo "🦞 MyClawdBot - Go WebSocket Server for Clawd Bot"
echo "=========================================="
echo ""

# 检查是否已编译
if [ ! -f "bin/server" ]; then
    echo "📦 首次运行，正在编译..."
    GO111MODULE=on go build -o bin/server cmd/server/main.go
    if [ $? -ne 0 ]; then
        echo "❌ 编译失败"
        exit 1
    fi
    echo "✅ 编译成功"
    echo ""
fi

# 默认端口
PORT=${PORT:-8080}

echo "🚀 启动服务器在端口 $PORT..."
echo ""
echo "📍 服务端点:"
echo "   - Web 界面:     http://localhost:$PORT"
echo "   - WebSocket:    ws://localhost:$PORT/ws"
echo "   - Bot 端点:     ws://localhost:$PORT/bot"
echo "   - 健康检查:     http://localhost:$PORT/health"
echo ""
echo "按 Ctrl+C 停止服务器"
echo "=========================================="
echo ""

# 启动服务器
./bin/server -port "$PORT"
