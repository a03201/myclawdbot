# Clawd Bot 开发项目

## 项目结构

```
myclawdbot/
├── cmd/server/main.go      # Go WebSocket服务器
├── internal/server/        # 服务器核心代码
├── web/                    # 前端界面
├── scripts/                # 启动脚本
│   ├── start-server.sh    # 启动Go服务器
│   ├── start-bot.sh       # 启动Clawd Bot
│   ├── start-all.sh       # 一键启动所有服务
│   └── stop-all.sh        # 停止所有服务
├── clawdbot/              # Clawd Bot源码（符号链接）
└── logs/                  # 日志目录
```

## 快速开始

### 方式1：一键启动（推荐）

```bash
./scripts/start-all.sh
```

### 方式2：分别启动

```bash
# 终端1：启动Go服务器
./scripts/start-server.sh

# 终端2：启动Bot
./scripts/start-bot.sh
```

### 停止服务

```bash
./scripts/stop-all.sh
```

## 访问界面

1. 打开浏览器访问: http://localhost:8081
2. 查看终端输出的认证码（例如：`Bot #3 auth code: 49679375`）
3. 在前端输入认证码并连接

## 功能说明

### ✅ 已实现

- **多Bot支持**: 服务器支持多个Bot实例同时运行
- **多客户端**: 支持多个Web客户端同时连接
- **自动配对**: Web客户端通过认证码与Bot配对
- **双向通信**: Web ↔ Go服务器 ↔ Clawd Bot
- **HTML渲染**: 支持Bot回复的HTML格式渲染
- **智谱AI**: 使用GLM-4.7模型（需要API key）

### 📝 技术栈

- **Go服务器**: gorilla/websocket
- **Bot框架**: Clawd Bot + TypeScript
- **AI模型**: 智谱 GLM-4.7
- **前端**: 原生HTML/CSS/JavaScript

## GitHub仓库建议

### 选项1：创建自己的私有仓库（推荐）

```bash
# 1. 在GitHub上创建一个新的私有仓库
# 例如：github.com/你的用户名/myclawdbot

# 2. 初始化git
cd /Users/liuxin/work/myclawdbot
git init

# 3. 创建.gitignore（已存在）
cat .gitignore

# 4. 提交代码
git add .
git commit -m "Initial commit: Clawd Bot with WebSocket support"

# 5. 推送到你的仓库
git remote add origin git@github.com:你的用户名/myclawdbot.git
git branch -M main
git push -u origin main
```

### 选项2：保持本地开发

不推送到GitHub，只在本地开发：

```bash
# 定期提交到本地git
git add .
git commit -m "Update: 描述你的更改"
```

### ⚠️ 注意事项

**不要上传的敏感信息：**
- API密钥（`~/.clawdbot/agents/main/agent/auth-profiles.json`）
- 个人配置文件
- 日志文件（`logs/`、`tmp/`）

这些已经在 `.gitignore` 中排除。

## 开发指南

### 修改代码后重新启动

```bash
# 停止服务
./scripts/stop-all.sh

# 重新启动
./scripts/start-all.sh
```

### 查看日志

```bash
# Bot日志
tail -f /tmp/clawdbot-final.log

# Go服务器日志
tail -f logs/server.log

# 详细的Bot日志
tail -f /tmp/clawdbot/clawdbot-$(date +%Y-%m-%d).log
```

### 切换Node版本

```bash
# 使用Node 22（推荐）
nvm use 22

# 或在脚本中自动切换
# 脚本已包含自动切换逻辑
```

## 故障排查

### 端口被占用

```bash
# 查看占用8081端口的进程
lsof -i:8081

# 关闭进程
lsof -ti:8081 | xargs kill -9
```

### Bot无法连接

1. 检查Go服务器是否运行: `lsof -i:8081`
2. 检查环境变量: `echo $TELEGRAM_WS_URL`
3. 查看Bot日志: `tail -f /tmp/clawdbot-final.log`

### 认证码不显示

检查Go服务器日志：
```bash
tail -f logs/server.log | grep "Bot #"
```

## 后续改进建议

- [ ] 添加用户认证系统
- [ ] 支持多个AI模型切换
- [ ] 添加聊天历史记录
- [ ] 实现文件上传功能
- [ ] 添加管理后台
- [ ] Docker容器化部署

## 许可证

本项目仅用于个人学习和开发。
