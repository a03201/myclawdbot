#!/bin/bash
# Clawd Bot 快速部署脚本
# 功能：本地编译 -> 上传 dist/ -> 直接运行
#
# 使用方法：
#   ./deploy-ubuntu.sh [远程用户@远程IP]
#
# 示例：
#   ./deploy-ubuntu.sh ok@192.168.100.206

set -e

echo "=========================================="
echo "🚀 Clawd Bot 快速部署脚本 v4.0"
echo "=========================================="
echo ""

# 检查参数
if [ $# -lt 1 ]; then
    echo "❌ 使用方法: $0 [用户@远程IP]"
    echo ""
    echo "示例:"
    echo "   $0 ok@192.168.100.206"
    exit 1
fi

REMOTE_HOST="$1"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
CLAWDBOT_DIR="$PROJECT_DIR/clawdbot"

echo "📋 部署信息："
echo "   远程主机: $REMOTE_HOST"
echo "   项目目录: $PROJECT_DIR"
echo "   Bot 目录: $CLAWDBOT_DIR"
echo ""

# 步骤1：本地编译
echo "=========================================="
echo "📦 步骤1: 本地编译"
echo "=========================================="
echo ""

cd "$CLAWDBOT_DIR"

echo "正在编译..."
pnpm build

echo "✅ 编译完成"
echo ""

# 步骤2：上传 dist 目录
echo "=========================================="
echo "📤 步骤2: 上传编译文件"
echo "=========================================="
echo ""

echo "正在上传 dist/ 目录到 $REMOTE_HOST..."
cd "$CLAWDBOT_DIR"
tar -czf - dist/ | ssh "$REMOTE_HOST" "cd ~/myclawdbot/clawdbot && tar -xzf -"

echo "✅ 上传完成"
echo ""

# 步骤3：在服务器上重启 Bot
echo "=========================================="
echo "🔧 步骤3: 重启 Bot"
echo "=========================================="
echo ""

ssh "$REMOTE_HOST" << 'ENDSSH'
set -e

cd ~/myclawdbot/clawdbot

echo "1. 检查依赖..."
if [ ! -d "node_modules" ] || [ ! -L "node_modules/chalk" ]; then
    echo "   ⚠️  依赖不完整，开始安装..."
    export PATH="/usr/local/nodejs/bin:$PATH"
    pnpm install --ignore-scripts
    echo "   ✅ 依赖安装完成"
else
    echo "   ✅ 依赖已存在"
fi

echo ""
echo "2. 检查并停止旧进程..."
pkill -9 -f "clawdbot" 2>/dev/null || true
pkill -9 -f "node.*entry" 2>/dev/null || true
pkill -9 -f "node.*gateway" 2>/dev/null || true
sleep 3
echo "   ✅ 所有进程已停止"

echo ""
echo "3. 清空旧日志和旧认证码..."
rm -f /tmp/clawdbot.log
rm -f ~/认证码.*.txt 2>/dev/null || true
echo "   ✅ 日志和旧认证码已清空"

echo ""
echo "4. 启动 Bot..."
export PATH="/usr/local/nodejs/bin:$PATH"
export $(grep -v '^#' .env | xargs 2>/dev/null || echo "")
export CLAWDBOT_GATEWAY_TOKEN=virtual-token

nohup node dist/entry.js gateway > /tmp/clawdbot.log 2>&1 &
BOT_PID=$!
echo "   Bot PID: $BOT_PID"
echo "   ✅ Bot 已启动"

ENDSSH

echo ""
echo "=========================================="
echo "⏳ 等待 Bot 启动..."
echo "=========================================="
echo ""

sleep 25

# 步骤4：获取认证码
echo "=========================================="
echo "📝 步骤4: 获取认证码"
echo "=========================================="
echo ""

AUTH_CODE=$(ssh "$REMOTE_HOST" "grep -oP '认证码: \\K[0-9]+' /tmp/clawdbot.log 2>/dev/null | tail -1" || echo "")

if [ -z "$AUTH_CODE" ] || [ "$AUTH_CODE" = "" ]; then
    echo "❌❌❌ 启动失败！未找到认证码 ❌❌❌"
    echo ""
    echo "可能的错误信息："
    ssh "$REMOTE_HOST" "tail -80 /tmp/clawdbot.log"
    echo ""
    echo "=========================================="
    exit 1
fi

# 保存认证码到远程服务器（文件名包含认证码）
ssh "$REMOTE_HOST" "echo '$AUTH_CODE' > ~/认证码.$AUTH_CODE.txt && chmod 644 ~/认证码.$AUTH_CODE.txt"

# 也保存到本地
echo "$AUTH_CODE" > "/tmp/clawdbot-auth-code.txt"

echo "💾 认证码已保存到: ~/认证码.$AUTH_CODE.txt"
echo ""
echo "✅ 部署成功！"
echo ""
echo "=========================================="
echo "🎉 认证信息"
echo "=========================================="
echo ""
echo "   认证码: $AUTH_CODE"
echo ""
echo "=========================================="
echo ""
echo "🔗 连接方式："
echo "   1. 打开浏览器: https://gas.ipfsalbum.com"
echo "   2. 输入认证码: $AUTH_CODE"
echo ""
echo "=========================================="
echo ""
echo "📋 服务器管理命令："
echo "   查看日志: ssh $REMOTE_HOST 'tail -f /tmp/clawdbot.log'"
echo "   查看认证码: ssh $REMOTE_HOST 'ls ~/认证码.*'"
echo "   停止 Bot: ssh $REMOTE_HOST 'pkill -f \"node.*entry.js\"'"
echo "   重启 Bot: ssh $REMOTE_HOST 'cd ~/myclawdbot/clawdbot && nohup node dist/entry.js gateway > /tmp/clawdbot.log 2>&1 &'"
echo ""
echo "=========================================="
