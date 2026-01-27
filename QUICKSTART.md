# 快速使用指南

## 5 分钟快速开始

### 步骤 1: 启动 Go 服务器

```bash
# 方式1: 使用启动脚本（推荐）
./start.sh

# 方式2: 手动编译并运行
go run cmd/server/main.go

# 方式3: 使用已编译的二进制文件
./bin/server
```

服务器启动后，你会看到：

```
[SERVER] Starting server on :8080
[SERVER] WebSocket endpoint: ws://localhost:8080/ws
[SERVER] Bot endpoint: ws://localhost:8080/bot
[SERVER] Web interface: http://localhost:8080
```

### 步骤 2: 运行测试 Bot（模拟 Clawd Bot）

打开一个新终端窗口：

```bash
# 首先安装依赖
npm install

# 运行测试 Bot
npm run test-bot
```

你会看到：

```
🦞 Test Bot - Connecting to Go WebSocket Server...
✅ Connected to server

========================================
  🔐 AUTH CODE RECEIVED
========================================
  Code: 12345678
========================================
```

### 步骤 3: 打开 Web 客户端

1. 在浏览器中打开：http://localhost:8080
2. 输入步骤 2 中显示的 8 位数字码（如：`12345678`）
3. 点击"连接"按钮

### 步骤 4: 开始聊天

配对成功后，你可以在 Web 界面中：
- 发送消息给 Bot
- 接收 Bot 的回复

---

## 实际集成到 Clawd Bot

### 方式 1: 使用 TypeScript 适配器

1. 将 `examples/clawdbot-adapter.ts` 复制到你的 Clawd Bot 项目
2. 安装依赖：`npm install ws`
3. 在你的 Clawd Bot 代码中集成：

```typescript
import { ClawdBotGoIntegration } from './clawdbot-adapter';

const bot = new ClawdBotGoIntegration('ws://localhost:8080/bot');
await bot.start();
```

### 方式 2: 作为 Clawd Bot Channel 扩展

如果你熟悉 Clawd Bot 的 Channel 机制：

1. 在 `~/.clawdbot/channels/` 创建自定义 channel
2. 实现标准的 Channel 接口
3. 在 `clawdbot.json` 中启用

---

## 常见问题

### Q: 如何修改端口号？

**A:** 使用 `-port` 参数：

```bash
./bin/server -port 9000
```

或设置环境变量：

```bash
PORT=9000 ./start.sh
```

### Q: 如何在生产环境部署？

**A:** 建议：
1. 使用 Nginx 作为反向代理
2. 启用 HTTPS/WSS
3. 使用 systemd 管理服务
4. 配置防火墙规则

详细说明请参考 [README.md](README.md#生产部署建议)

### Q: 支持多个 Web 客户端同时连接吗？

**A:** 当前版本每个 Bot 只能与一个 Web 客户端配对。多客户端支持正在开发中。

### Q: 消息会保存在服务器上吗？

**A:** 不会。服务器只负责转发消息，不存储历史记录。

### Q: 如何调试？

**A:** 查看服务器日志：
- 启动时的控制台输出包含所有重要信息
- WebSocket 连接、配对、消息都有日志记录

---

## 下一步

- 📖 阅读完整 [README.md](README.md)
- 🔧 查看 [examples/clawdbot-adapter.ts](examples/clawdbot-adapter.ts) 了解更多集成方式
- 🐛 发现问题？在 GitHub 提 Issue

---

**祝你使用愉快！🦞**
