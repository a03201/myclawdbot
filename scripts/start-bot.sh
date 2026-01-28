#!/bin/bash
# 启动Clawd Bot

# 切换到Node 22
echo "切换到Node 22..."
export NVM_DIR="$HOME/.nvm"
[ -s "$NVM_DIR/nvm.sh" ] && \. "$NVM_DIR/nvm.sh"
nvm use 22

# 获取脚本所在目录的父目录（项目根目录）
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
CLAWDBOT_DIR="$PROJECT_DIR/clawdbot"

# 检查clawdbot目录是否存在
if [ ! -d "$CLAWDBOT_DIR" ]; then
    echo "❌ 错误: 找不到 clawdbot 目录: $CLAWDBOT_DIR"
    exit 1
fi

# 切换到clawdbot目录
echo "切换到clawdbot目录: $CLAWDBOT_DIR"
cd "$CLAWDBOT_DIR"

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
export TELEGRAM_WS_URL=ws://gas.ipfsalbum.com/bot

# 加载 .env 文件
if [ -f .env ]; then
    echo "加载 .env 文件..."
    export $(grep -v '^#' .env | xargs)
fi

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
