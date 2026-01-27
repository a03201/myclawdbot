#!/bin/bash
# 初始化Git仓库并设置Submodule

set -e

cd "$(dirname "$0")/.."

echo "=========================================="
echo "初始化Git仓库"
echo "=========================================="
echo ""

# 检查是否已经是git仓库
if [ -d .git ]; then
    echo "⚠️  已经是Git仓库，跳过初始化"
else
    echo "📦 初始化Git仓库..."
    git init
    echo "✅ Git仓库初始化完成"
fi

echo ""
echo "📝 保存你的Clawd Bot修改为补丁..."

# 创建patches目录
mkdir -p patches

# 如果clawdbot存在且是符号链接
if [ -L "clawdbot" ]; then
    REAL_PATH=$(readlink -f clawdbot)
    echo "检测到clawdbot是符号链接: $REAL_PATH"

    # 保存修改
    if [ -d "$REAL_PATH/.git" ]; then
        cd "$REAL_PATH"
        echo "生成patch文件..."
        git diff > ../../patches/clawdbot-websocket-support.patch || echo "没有修改需要保存"
        cd ../../

        # 移除符号链接
        rm clawdbot

        # 添加submodule
        echo "添加Git Submodule..."
        git submodule add https://github.com/mariozechner/clawdbot.git clawdbot

        # 应用patch
        if [ -s "patches/clawdbot-websocket-support.patch" ]; then
            echo "应用你的修改..."
            cd clawdbot
            git apply ../patches/clawdbot-websocket-support.patch
            cd ..
        fi
    fi
elif [ ! -d "clawdbot" ]; then
    echo "添加Clawd Bot作为Submodule..."
    git submodule add https://github.com/mariozechner/clawdbot.git clawdbot
fi

echo ""
echo "📄 提交代码..."

# 添加所有文件
git add .
git add .gitmodules

# 创建初始提交
git commit -m "Initial commit: WebSocket replacement for Clawd Bot

Features:
- Go WebSocket server with multi-bot support
- Clawd Bot integration via WebSocket
- Web interface for chat
- Scripts for easy deployment
- Zhipu AI (GLM-4.7) integration

Tech stack:
- Go 1.21 + gorilla/websocket
- Node.js 22
- Clawd Bot (submodule)
- TypeScript
"

echo "✅ 初始提交完成"
echo ""
echo "=========================================="
echo "下一步："
echo ""
echo "1. 在GitHub创建新仓库"
echo "   访问: https://github.com/new"
echo ""
echo "2. 添加远程仓库"
echo "   git remote add origin git@github.com:你的用户名/仓库名.git"
echo ""
echo "3. 推送到GitHub"
echo "   git branch -M main"
echo "   git push -u origin main"
echo ""
echo "4. 以后更新Clawd Bot"
echo "   git submodule update --remote clawdbot"
echo "   cd clawdbot && git apply ../patches/clawdbot-websocket-support.patch"
echo ""
echo "=========================================="
