#!/bin/bash
# 一键启动所有服务

cd "$(dirname "$0")/.."

echo "=========================================="
echo "一键启动Clawd Bot系统"
echo "=========================================="
echo ""

# 创建logs目录
mkdir -p logs

# 1. 启动Go服务器
echo "[1/2] 启动Go WebSocket服务器..."
./scripts/start-server.sh &
SERVER_PID=$!
sleep 3

# 2. 启动Clawd Bot
echo ""
echo "[2/2] 启动Clawd Bot..."
./scripts/start-bot.sh &
BOT_PID=$!

echo ""
echo "=========================================="
echo "所有服务已启动！"
echo "=========================================="
echo ""
echo "服务信息："
echo "  - Go服务器: http://localhost:8081"
echo "  - Bot日志: /tmp/clawdbot-final.log"
echo "  - 服务器日志: logs/server.log"
echo ""
echo "使用方法："
echo "  1. 在浏览器打开 http://localhost:8081"
echo "  2. 查看Bot认证码并输入"
echo "  3. 开始聊天"
echo ""
echo "停止服务："
echo "  ./scripts/stop-all.sh"
echo "=========================================="

# 保存PIDs
echo $SERVER_PID > .server.pid
echo $BOT_PID > .bot.pid

# 等待信号
wait
