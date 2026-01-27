#!/bin/bash
# 停止所有服务

cd "$(dirname "$0")/.."

echo "=========================================="
echo "停止Clawd Bot系统"
echo "=========================================="

# 停止Bot
echo "停止Clawd Bot..."
if [ -f .bot.pid ]; then
    kill $(cat .bot.pid) 2>/dev/null
    rm .bot.pid
fi
pkill -f "run-node.mjs gateway" 2>/dev/null

# 停止Go服务器
echo "停止Go服务器..."
if [ -f .server.pid ]; then
    kill $(cat .server.pid) 2>/dev/null
    rm .server.pid
fi
lsof -ti:8081 | xargs kill -9 2>/dev/null

echo ""
echo "所有服务已停止。"
echo "=========================================="
