#!/bin/bash
# 启动Clawd Bot

# 切换到Node 22
echo "切换到Node 22..."
export NVM_DIR="$HOME/.nvm"
[ -s "$NVM_DIR/nvm.sh" ] && \. "$NVM_DIR/nvm.sh"
nvm use 22

# 切换到真正的clawdbot目录（不是submodule）
cd /Users/liuxin/work/clawdbot

echo "=========================================="
echo "启动Clawd Bot (Gateway模式)"
echo "=========================================="

# 检查是否已有bot在运行
if pgrep -f "run-node.mjs gateway" > /dev/null; then
    echo "Bot已在运行，先关闭旧进程..."
    pkill -f "run-node.mjs gateway"
    sleep 2
fi

# 设置环境变量
export TELEGRAM_USE_WEBSOCKET=true
export TELEGRAM_WS_URL=ws://localhost:8081/bot

echo "正在编译Bot（如果需要）..."
if ! npm run build; then
    echo "❌ 编译失败，请检查错误"
    exit 1
fi

echo "正在启动Bot..."
npm run clawdbot gateway 2>&1 | tee /tmp/clawdbot-final.log &
BOT_PID=$!

echo "Bot已启动 (PID: $BOT_PID)"
echo "日志文件: /tmp/clawdbot-final.log"
echo "详细日志: /tmp/clawdbot/clawdbot-$(date +%Y-%m-%d).log"
echo ""
echo "等待Bot连接到Go服务器..."
sleep 5

# 显示认证码
echo "=========================================="
echo "认证码："
grep "Bot #" /tmp/clawdbot-final.log | tail -1
echo "=========================================="
echo ""
echo "按 Ctrl+C 停止Bot"

# 保存PID
echo $BOT_PID > .bot.pid

# 等待进程
wait $BOT_PID
