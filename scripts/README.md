# Clawd Bot 部署脚本

本目录包含部署和运行 Clawd Bot 的脚本。

## 脚本说明

### 1. start-remote-server.sh - 部署远程服务器

**用途**: 编译并部署 Go WebSocket 服务器到远程生产服务器

**执行步骤**:
1. 编译 Go 服务器（Linux x86_64）
2. 上传二进制文件到服务器
3. 上传 web 目录
4. 停止旧服务
5. 启动新服务
6. 测试服务是否正常运行

**使用方法**:
```bash
cd /Users/liuxin/work/myclawdbot
./scripts/start-remote-server.sh
```

**服务器信息**:
- 服务器: root@hd.ipfsalbum.com
- 部署目录: /opt/myclawdbot
- HTTP: http://hd.ipfsalbum.com
- HTTPS: https://gas.ipfsalbum.com (Cloudflare代理)

### 2. start-bot.sh - 启动本地 Bot

**用途**: 启动本地 Clawd Bot 并连接到远程 WebSocket 服务器

**执行步骤**:
1. 切换到 Node 22
2. 切换到 clawdbot 目录
3. 停止旧进程（如果存在）
4. 编译 Bot
5. 启动 Bot（连接到 ws://gas.ipfsalbum.com/bot）
6. 显示认证码

**使用方法**:
```bash
cd /Users/liuxin/work/myclawdbot
./scripts/start-bot.sh
```

**日志文件**:
- 主日志: /tmp/clawdbot-final.log
- 详细日志: /tmp/clawdbot/clawdbot-YYYY-MM-DD.log

## 完整部署流程

1. **部署服务器** (首次或更新服务器代码):
   ```bash
   ./scripts/start-remote-server.sh
   ```

2. **启动 Bot** (连接到远程服务器):
   ```bash
   ./scripts/start-bot.sh
   ```

3. **浏览器配对**:
   - 打开浏览器访问: https://gas.ipfsalbum.com
   - 等待 Bot 显示认证码（8位数字）
   - 在网页中输入认证码进行配对
   - 开始使用！

## 查看日志

**服务器日志**:
```bash
ssh root@hd.ipfsalbum.com 'tail -f /tmp/clawdbot-server.log'
```

**Bot 日志**:
```bash
tail -f /tmp/clawdbot-final.log
```

## 停止 Bot

按 `Ctrl+C` 停止 Bot，或手动杀掉进程:
```bash
pkill -f "run-node.mjs gateway"
```
