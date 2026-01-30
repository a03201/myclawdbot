# MyClawdBot - Go WebSocket Server for Clawd Bot

🦞 为中国用户提供的高性能 Clawd Bot 替代方案

## 项目简介

MyClawdBot 是一个用 Go 语言开发的即时通讯服务器，用于替代 Clawd Bot 原本使用的 Telegram。由于 Telegram 在中国无法访问，本项目提供了一个简单、高效的替代方案。

### 核心特性

- ✅ **简单配对**：8 位数字凭证，输入即可连接
- ✅ **固定认证码**：Bot 基于 Bot ID 生成固定认证码，重启后保持不变
- ✅ **WebSocket 通信**：实时双向消息传输
- ✅ **Web 客户端**：打开浏览器即可使用，支持移动端
- ✅ **高性能**：Go 语言实现，轻量快速
- ✅ **安全可靠**：点对点配对，消息加密传输
- ✅ **易于部署**：提供自动化部署脚本，一键部署 Bot

## 架构设计

```
┌─────────────┐         WebSocket         ┌──────────────┐
│  Clawd Bot  │ ◄───────────────────────► │ Go Server    │
│  (Bot端)    │     /bot 端点              │  :8080       │
└─────────────┘                           └──────┬───────┘
                                                 │
                                                 │ 配对后转发消息
                                                 │
                                          ┌──────▼───────┐
                                          │ Web Browser  │
                                          │  /ws 端点     │
                                          └──────────────┘
```

### 工作流程

1. **启动 Go 服务器**
   ```bash
   go run cmd/server/main.go -port 80
   ```

2. **Clawd Bot 连接**
   - 连接到 `ws://hd.ipfsalbum.com/bot`
   - Bot 首次启动时生成唯一 Bot ID（保存在 `~/.clawdbot-bot-id`）
   - 服务器基于 Bot ID 生成固定 8 位认证码
   - 认证码保存在 `~/认证码.XXXXXXXX.txt`

3. **Web 客户端配对**
   - 打开浏览器访问 `https://gas.ipfsalbum.com`
   - 输入 8 位数字认证码
   - 配对成功后即可双向通讯
   - 认证码会显示在页面顶部，方便下次使用

## 快速开始

### 1. 安装依赖

```bash
go mod download
```

### 2. 启动服务器

```bash
go run cmd/server/main.go
```

默认运行在 `http://localhost:8080`

### 3. 在 Clawd Bot 中集成

使用提供的 TypeScript 适配器：

```typescript
import { ClawdBotGoIntegration } from './clawdbot-adapter';

const bot = new ClawdBotGoIntegration('ws://localhost:8080/bot');
await bot.start();
```

查看 `examples/clawdbot-adapter.ts` 获取完整示例。

### 4. 打开 Web 客户端

在浏览器中打开 `http://localhost:8080`，输入 Clawd Bot 显示的 8 位数字凭证即可连接。

## 配置选项

### 服务器配置

```bash
# 指定端口
go run cmd/server/main.go -port 9000
```

### Clawd Bot 配置

在 `~/.clawdbot/clawdbot.json` 中添加：

```json
{
  "channels": {
    "gows": {
      "enabled": true,
      "serverUrl": "ws://localhost:8080/bot"
    }
  }
}
```

## 项目结构

```
myclawdbot/
├── cmd/
│   └── server/
│       └── main.go          # 服务器入口
├── internal/
│   └── server/
│       ├── server.go        # WebSocket 服务器核心
│       └── http.go          # HTTP 处理
├── web/
│   └── index.html           # Web 客户端界面
├── examples/
│   └── clawdbot-adapter.ts  # Clawd Bot 适配器示例
├── go.mod
└── README.md
```

## API 端点

| 端点 | 方法 | 描述 |
|------|------|------|
| `/ws` | WebSocket | Web 客户端连接端点 |
| `/bot` | WebSocket | Bot 连接端点 |
| `/api/pair` | POST | 配对 API |
| `/api/status` | GET | 服务器状态 |
| `/` | GET | Web 界面 |
| `/health` | GET | 健康检查 |

## 消息格式

### 客户端 → 服务器

```json
{
  "type": "chat",
  "text": "Hello, Clawd Bot!",
  "timestamp": 1706377200000
}
```

### 服务器 → 客户端

```json
{
  "type": "chat",
  "text": "Hi there!",
  "timestamp": 1706377201000
}
```

### 认证消息（Bot → Server）

```json
{
  "type": "auth",
  "code": "12345678",
  "message": "Your auth code"
}
```

## 安全性

- ✅ 配对码定期更新（可在配置中调整）
- ✅ WebSocket 支持 TLS/WSS 加密
- ✅ 点对点配对，消息只转发给已配对的客户端
- ✅ 默认只监听 localhost，避免外网访问

## 生产部署建议

### 1. 使用反向代理（Nginx）

```nginx
location /bot {
    proxy_pass http://localhost:8080/bot;
    proxy_http_version 1.1;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
}

location /ws {
    proxy_pass http://localhost:8080/ws;
    proxy_http_version 1.1;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
}
```

### 2. 使用 systemd 服务

创建 `/etc/systemd/system/myclawdbot.service`：

```ini
[Unit]
Description=MyClawdBot WebSocket Server
After=network.target

[Service]
Type=simple
User=your-user
WorkingDirectory=/path/to/myclawdbot
ExecStart=/path/to/myclawdbot/bin/server -port 8080
Restart=always

[Install]
WantedBy=multi-user.target
```

启动服务：

```bash
sudo systemctl enable myclawdbot
sudo systemctl start myclawdbot
```

### 3. 使用 Docker

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o server cmd/server/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/server .
COPY --from=builder /app/web ./web
EXPOSE 8080
CMD ["./server"]
```

## 故障排查

### 问题：无法连接到服务器

**解决方法**：
1. 确认服务器正在运行：`curl http://localhost:8080/health`
2. 检查防火墙设置
3. 确认端口未被占用

### 问题：配对失败

**解决方法**：
1. 确认输入的 8 位数字正确
2. 确认 Clawd Bot 已连接到服务器
3. 检查服务器日志

### 问题：消息无法发送

**解决方法**：
1. 确认配对成功
2. 检查 WebSocket 连接状态
3. 查看浏览器控制台错误信息

## 开发计划

- [ ] 添加群组支持
- [ ] 支持文件传输
- [ ] 添加语音消息
- [ ] 实现消息历史记录
- [ ] 添加用户认证
- [ ] 支持多 Bot 实例
- [ ] 提供 Docker Compose 配置

## 贡献指南

欢迎提交 Issue 和 Pull Request！

## 许可证

MIT License

## 相关链接

- [Clawd Bot 官方仓库](https://github.com/clawdbot/clawdbot)
- [Clawd Bot 官方文档](https://docs.clawd.bot)

## 鸣谢

感谢 [Clawd Bot](https://github.com/clawdbot/clawdbot) 项目提供的灵感！

---

**Made with 🦞 for Chinese users**
