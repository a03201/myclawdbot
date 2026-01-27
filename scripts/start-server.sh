#!/bin/bash
# 启动Go WebSocket服务器

cd "$(dirname "$0")/.."

echo "=========================================="
echo "启动Go WebSocket服务器"
echo "=========================================="

# 检查是否已经有服务在运行
if lsof -Pi :8081 -sTCP:LISTEN -t >/dev/null 2>&1 ; then
    echo "端口8081已被占用，正在关闭旧进程..."
    lsof -ti:8081 | xargs kill -9 2>/dev/null
    sleep 1
fi

# 设置Go模块并启动
export GO111MODULE=on
export GOOS=darwin
export GOARCH=arm64

echo "正在启动服务器（端口8081）..."
go run cmd/server/main.go -port 8081 2>&1 | tee logs/server.log &
SERVER_PID=$!

echo "服务器已启动 (PID: $SERVER_PID)"
echo "日志文件: logs/server.log"
echo "WebSocket端点: ws://localhost:8081/ws"
echo "Bot端点: ws://localhost:8081/bot"
echo "Web界面: http://localhost:8081"
echo ""
echo "按 Ctrl+C 停止服务器"
echo "=========================================="

# 保存PID
echo $SERVER_PID > .server.pid

# 等待进程
wait $SERVER_PID
