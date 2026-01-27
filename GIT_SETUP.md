# Clawd Bot 项目Git管理方案

## 推荐架构：Git Submodule + 你的独立仓库

### 为什么用 Submodule？

```
myclawdbot (你的仓库)
    ↓ git submodule
clawdbot (开源项目，可独立更新)
```

**好处：**
1. 🔁 原项目更新时，你只需 `git submodule update`
2. 📝 你的代码和原项目分离，清晰
3. 🤝 可以方便地把你的改进贡献回原项目

---

## 方案A：使用原项目作为 Submodule（推荐）

### 步骤1：初始化你的仓库

```bash
cd /Users/liuxin/work/myclawdbot

# 初始化git
git init

# 添加 .gitignore（如果还没有）
cat > .gitignore << 'EOF'
# Go编译产物
*.exe
*.dll
*.so
*.dylib
bin/
dist/

# Node
node_modules/

# 日志
*.log
logs/

# 临时文件
tmp/
temp/
.DS_Store

# PIDs
*.pid

# 敏感配置
.env
*.local
auth-profiles.json

# 但保留示例配置
!auth-profiles.json.example
EOF

# 提交你的代码
git add .
git commit -m "Initial commit: WebSocket replacement for Clawd Bot"
```

### 步骤2：移除当前的符号链接

```bash
# 删除符号链接
rm clawdbot

# 创建submodule，指向原始clawdbot项目
git submodule add https://github.com/mariozechner/clawdbot.git clawdbot
```

### 步骤3：处理你的修改

**重要：** 你修改了 `clawdbot/src/telegram/monitor.ts` 等文件

```bash
cd clawdbot

# 查看你做了哪些修改
git diff src/telegram/monitor.ts

# 选项1：提交到你的fork（见方案B）
# 选项2：保存为patch文件
git diff > ../patches/clawdbot-websocket-support.patch

cd ..
```

### 步骤4：创建 patches 目录

```bash
mkdir -p patches

# 保存所有修改
cd clawdbot
git diff > ../patches/clawdbot-websocket-support.patch
cd ..

# 提交patch
git add patches/
git commit -m "Add: Clawd Bot WebSocket support patch"
```

### 步骤5：推送到GitHub

```bash
# 在GitHub创建新仓库：myclawdbot

git remote add origin git@github.com:你的用户名/myclawdbot.git
git branch -M main
git push -u origin main
```

### 步骤6：以后更新上游

```bash
# 更新clawdbot到最新版本
git submodule update --remote clawdbot

# 如果有冲突，重新应用你的patch
cd clawdbot
git apply ../patches/clawdbot-websocket-support.patch
cd ..

git add clawdbot patches/
git commit -m "Update: Clawd Bot to latest version"
```

---

## 方案B：Fork + 你的Submodule

### 适合情况：
- 你对原项目有大量修改
- 想要长期维护自己的版本

### 步骤：

```bash
# 1. 在GitHub上 fork clawdbot项目
# https://github.com/mariozechner/clawdbot -> fork到你的账号

# 2. 克隆你的fork
rm -rf clawdbot
git submodule add git@github.com:你的用户名/clawdbot.git clawdbot

# 3. 在 clawdbot 目录中提交你的修改
cd clawdbot
git checkout -b feature/websocket-support
# ... 你的修改 ...
git add .
git commit -m "feat: Add WebSocket support for Telegram replacement"
git push -u origin feature/websocket-support

# 4. 提交PR给原项目
# 在GitHub上创建 Pull Request

# 5. 合并后，从上游同步
git remote add upstream https://github.com/mariozechner/clawdbot.git
git fetch upstream
git merge upstream/main
git push
```

---

## 方案C：完全独立（简单但不够优雅）

```bash
# 直接把修改后的代码包含在你的仓库中

# 1. 复制clawdbot代码（不是符号链接）
cp -r /Users/liuxin/work/clawdbot ./clawdbot-src

# 2. 从.gitignore移除clawdbot相关规则
# 3. 提交
git add clawdbot-src/
git commit -m "Add: Modified Clawd Bot source"

# 缺点：无法方便地更新上游
```

---

## 工作流程示例

### 日常开发

```bash
# 1. 拉取最新代码
git pull origin main

# 2. 更新submodule（如果上游有更新）
git submodule update --remote clawdbot

# 3. 开发你的功能
vim internal/server/server.go

# 4. 测试
./scripts/start-all.sh

# 5. 提交
git add .
git commit -m "feat: 添加XXX功能"
git push
```

### 发布新版本

```bash
# 打标签
git tag v1.0.0
git push origin v1.0.0

# 也记录submodule版本
cd clawdbot
git tag v1.0.0-clawdbot
cd ..
git add clawdbot
git commit -m "chore: Pin Clawd Bot version"
```

---

## 推荐的最终结构

```
myclawdbot/                    # 你的主仓库
├── .gitmodules                # submodule配置
├── .gitignore
├── README.md                  # 项目说明
├── DEPLOY.md                  # 部署文档
├── GIT_SETUP.md               # 本文档
├── patches/                   # 你的修改补丁
│   └── clawdbot-websocket-support.patch
├── cmd/                       # 你的Go代码
├── internal/                  # 你的代码
├── web/                       # 前端
├── scripts/                   # 启动脚本
├── clawdbot/                  # ← Submodule（原项目）
└── examples/                  # 示例
```

---

## 自动化脚本

创建 `scripts/update-clawdbot.sh`：

```bash
#!/bin/bash
echo "更新Clawd Bot到最新版本..."

# 保存当前版本
cd clawdbot
OLD_VERSION=$(git describe --tags)
cd ..

# 更新submodule
git submodule update --remote clawdbot

# 获取新版本
cd clawdbot
NEW_VERSION=$(git describe --tags)
cd ..

echo "从 $OLD_VERSION 更新到 $NEW_VERSION"

# 重新应用patch
if [ -f "patches/clawdbot-websocket-support.patch" ]; then
    echo "重新应用patch..."
    cd clawdbot
    git apply ../patches/clawdbot-websocket-support.patch
    cd ..
fi

# 提交
git add clawdbot
git commit -m "chore: Update Clawd Bot from $OLD_VERSION to $NEW_VERSION"

echo "更新完成！"
```

---

## 总结

**推荐方案A（Submodule + Patch）**，因为：

1. ✅ 清晰分离你的代码和原项目
2. ✅ 方便更新上游
3. ✅ 可以把改进贡献回社区
4. ✅ 别人容易理解和复现

**下一步：** 执行方案A的步骤1-5，然后你就有了一个干净、可维护的项目结构！
