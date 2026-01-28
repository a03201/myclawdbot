#!/bin/bash
# 部署Clawd Bot WebSocket服务器到远程服务器

set -e  # 遇到错误立即退出

SERVER="root@hd.ipfsalbum.com"
REMOTE_DIR="/opt/myclawdbot"
SERVER_BINARY="server-linux-amd64"
LOCAL_SERVER="./cmd/server"
BINARY_NAME="server"

echo "=========================================="
echo "🚀 Clawd Bot 远程服务器部署脚本"
echo "=========================================="
echo ""

# 步骤1: 编译Go服务器
echo "📦 步骤1: 编译Go服务器 (Linux x86_64)..."
if [ ! -f "$LOCAL_SERVER/main.go" ]; then
    echo "❌ 错误: 找不到 $LOCAL_SERVER/main.go"
    echo "   请在项目根目录运行此脚本"
    exit 1
fi

GO111MODULE=on GOOS=linux GOARCH=amd64 go build -o $SERVER_BINARY ./cmd/server

if [ ! -f "$SERVER_BINARY" ]; then
    echo "❌ 编译失败"
    exit 1
fi

echo "✅ 编译成功: $SERVER_BINARY"
echo ""

# 步骤2: 上传二进制文件
echo "📤 步骤2: 上传二进制文件到服务器..."
scp $SERVER_BINARY $SERVER:$REMOTE_DIR/$BINARY_NAME

if [ $? -ne 0 ]; then
    echo "❌ 上传失败"
    exit 1
fi

echo "✅ 二进制文件上传成功"
echo ""

# 步骤3: 上传web目录
echo "📤 步骤3: 上传web目录..."
scp -r web/ $SERVER:$REMOTE_DIR/

if [ $? -ne 0 ]; then
    echo "❌ 上传web目录失败"
    exit 1
fi

echo "✅ Web目录上传成功"
echo ""

# 步骤4: 停止旧服务（如果正在运行）
echo "🛑 步骤4: 停止旧服务..."
ssh $SERVER "cd $REMOTE_DIR && pkill -f '$BINARY_NAME' || true"

echo "✅ 旧服务已停止"
echo ""

# 步骤5: 启动新服务
echo "▶️  步骤5: 启动新服务..."
ssh $SERVER "cd $REMOTE_DIR && nohup ./$BINARY_NAME > /tmp/clawdbot-server.log 2>&1 &"

# 等待服务启动
echo "⏳ 等待服务启动..."
sleep 3

echo "✅ 服务已启动"
echo ""

# 步骤6: 测试服务是否可用
echo "🧪 步骤6: 测试服务..."
echo "   检查进程..."
ssh $SERVER "pgrep -f '$BINARY_NAME' && echo '✅ 进程运行中' || echo '❌ 进程未运行'"

echo ""
echo "   检查端口监听..."
ssh $SERVER "ss -ltnp | grep ':80 ' && echo '✅ 端口80正在监听' || echo '❌ 端口80未监听'"

echo ""
echo "   检查最新日志..."
ssh $SERVER "tail -20 /tmp/clawdbot-server.log"

echo ""
echo "=========================================="
echo "✅ 部署完成！"
echo "=========================================="
echo ""
echo "📍 服务器地址:"
echo "   - HTTP:  http://hd.ipfsalbum.com"
echo "   - HTTPS: https://gas.ipfsalbum.com (Cloudflare代理)"
echo ""
echo "🧪 测试步骤:"
echo "   1. 打开浏览器访问: https://gas.ipfsalbum.com"
echo "   2. 运行本地Bot: ./scripts/start-bot.sh"
echo "   3. 使用Bot显示的认证码进行配对"
echo ""
echo "📋 查看服务器日志:"
echo "   ssh $SERVER 'tail -f /tmp/clawdbot-server.log'"
echo ""
