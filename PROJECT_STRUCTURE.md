# 📁 项目文件结构详解

## 完整目录树

```
myclawdbot/                          # 你的主项目根目录
│
├── 📄 配置文件
│   ├── .gitignore                   # Git忽略规则
│   ├── .gitmodules                  # Submodule配置
│   ├── go.mod                       # Go模块定义
│   ├── go.sum                       # Go依赖锁定
│   ├── package.json                 # Node.js配置
│   └── package-lock.json
│
├── 📚 文档
│   ├── README.md                    # 项目说明
│   ├── DEPLOY.md                    # 部署文档
│   ├── GIT_SETUP.md                 # Git管理方案
│   ├── NEXT_STEPS.md                # 下一步操作指南
│   ├── QUICKSTART.md                # 快速开始
│   └── PROJECT_STRUCTURE.md         # 本文档
│
├── 🐹 Go代码 (自定义编写)
│   ├── cmd/
│   │   └── server/
│   │       └── main.go              # 🚀 服务器入口
│   │                                 - 解析命令行参数
│   │                                 - 创建WebSocket服务器
│   │                                 - 启动HTTP服务
│   │
│   └── internal/
│       └── server/
│           └── server.go           # ⭐ WebSocket核心逻辑
│                                     - Client管理
│                                     - 消息路由
│                                     - 认证码生成
│                                     - 配对逻辑
│
├── 🌐 前端界面
│   └── web/
│       └── index.html               # Web聊天界面
│         - WebSocket连接
│         - 认证码输入
│         - 消息收发
│         - HTML渲染
│
├── 🔧 脚本工具
│   └── scripts/
│       ├── start-all.sh             # ⭐ 一键启动所有服务
│       ├── start-server.sh          # 启动Go服务器
│       ├── start-bot.sh             # 启动Clawd Bot
│       ├── stop-all.sh              # 停止所有服务
│       └── init-git.sh              # Git仓库初始化
│
├── 📦 补丁文件
│   └── patches/
│       └── clawdbot-telegram-websocket.patch  # ⭐ WebSocket支持补丁
│         - 275行修改
│         - 新增WebSocket监控模式
│         - 拦截sendMessage/sendPhoto
│         - 转发消息到WebSocket
│
├── 🤖 Clawd Bot (Git Submodule)
│   └── clawdbot/                    # ← 指向 https://github.com/clawdbot/clawdbot
│       ├── src/
│       │   ├── telegram/
│       │   │   └── monitor.ts      # 🔧 被patch修改的文件
│       │   │                         - 原本只支持Telegram API
│       │   │                         - patch添加了WebSocket支持
│       │   │
│       │   ├── agents/              # Agent配置
│       │   │   └── defaults.ts      # 默认模型：zai/glm-4.7
│       │   │
│       │   └── ...
│       │
│       ├── dist/                    # 编译输出
│       ├── node_modules/            # NPM依赖
│       ├── package.json
│       └── ...
│
└── 📁 其他
    ├── bin/                         # 编译后的二进制
    ├── examples/                    # 示例代码
    │   └── clawdbot-adapter.ts
    ├── static/                      # 静态资源
    └── logs/                        # 运行日志
```

---

## 🔍 关键文件详解

### 1️⃣ Go服务器 (你的代码)

#### `cmd/server/main.go`
**作用**：服务器启动入口

**关键代码**：
```go
func main() {
    port := flag.String("port", "8080", "Server port")
    flag.Parse()

    // 创建WebSocket服务器
    wsServer := server.NewServer()
    go wsServer.Run()

    // 启动HTTP服务器
    httpServer := server.NewHTTPServer(wsServer)
    mux := http.NewServeMux()
    httpServer.RegisterRoutes(mux)

    // 监听端口
    addr := ":" + *port
    log.Printf("[SERVER] Starting server on %s", addr)
    http.ListenAndServe(addr, mux)
}
```

#### `internal/server/server.go`
**作用**：WebSocket核心逻辑

**关键功能**：
- ✅ 支持多个Bot和多个Web客户端
- ✅ 为每个Bot生成8位认证码
- ✅ 通过认证码配对Bot和Web客户端
- ✅ 双向消息路由

**核心数据结构**：
```go
type Client struct {
    ID       int              // 客户端唯一ID
    Type     string          // "bot" 或 "web"
    Code     string          // 认证码 (仅bot)
    Conn     *websocket.Conn  // WebSocket连接
    Send     chan []byte      // 发送通道
    Paired   bool            // 是否已配对
    PairedID int             // 配对的客户端ID
}

type Server struct {
    clients   map[int]*Client     // 所有客户端
    pairCode  map[string]int      // 认证码 -> Bot ID
    register  chan *Client        // 注册通道
    unregister chan *Client       // 注销通道
}
```

---

### 2️⃣ Patch文件 (你的修改)

#### `patches/clawdbot-telegram-websocket.patch`

**修改位置**：`clawdbot/src/telegram/monitor.ts`

**主要改动**（275行）：

1. **新增WebSocket监控模式**
   ```typescript
   async function monitorTelegramWebSocket(opts: {
     bot: any;
     cfg: ClawdbotConfig;
     accountId: string;
     runtime?: RuntimeEnv;
     abortSignal?: AbortSignal;
     wsUrl?: string;  // WebSocket服务器地址
   })
   ```

2. **拦截Telegram API调用**
   ```typescript
   // 保存原始方法
   const originalSendMessage = opts.bot.api.sendMessage;
   const originalSendPhoto = opts.bot.api.sendPhoto;

   // 替换为WebSocket发送
   opts.bot.api.sendMessage = async function(chatId, text, other?) {
     // 通过WebSocket发送而不是调用Telegram API
     wsRef.current.send(JSON.stringify({
       type: "response",
       text: text,
       chatId: chatId,
       timestamp: Date.now()
     }));
   }
   ```

3. **环境变量支持**
   ```typescript
   // 检测环境变量
   if (process.env.TELEGRAM_USE_WEBSOCKET === "true") {
     wsUrl = process.env.TELEGRAM_WS_URL || "ws://localhost:8081/bot";
     // 使用WebSocket模式而不是Telegram API
   }
   ```

**为什么需要这个patch？**

原Clawd Bot只支持Telegram API：
```
用户 → Telegram服务器 → Clawd Bot
```

你的修改支持WebSocket：
```
用户 → Go服务器 → Clawd Bot
```

这样中国用户无法访问Telegram时也能使用Clawd Bot。

---

### 3️⃣ 脚本文件

#### `scripts/start-all.sh`
**作用**：一键启动所有服务

```bash
# 1. 启动Go服务器 (8081端口)
./scripts/start-server.sh &

# 2. 启动Clawd Bot (连接到Go服务器)
./scripts/start-bot.sh &

# 3. 显示认证码
grep "Bot #" /tmp/clawdbot-final.log
```

#### `scripts/start-server.sh`
**作用**：启动Go WebSocket服务器

```bash
export GO111MODULE=on
go run cmd/server/main.go -port 8081
```

#### `scripts/start-bot.sh`
**作用**：启动Clawd Bot (WebSocket模式)

```bash
# 切换到Node 22
nvm use 22

# 设置环境变量
export TELEGRAM_USE_WEBSOCKET=true
export TELEGRAM_WS_URL=ws://localhost:8081/bot

# 启动Bot
cd clawdbot
npm run clawdbot gateway
```

---

## 🔄 工作流程

### 启动流程

```mermaid
graph TD
    A[运行 start-all.sh] --> B[启动Go服务器]
    B --> C[监听8081端口]
    C --> D[启动Clawd Bot]
    D --> E[连接到 ws://localhost:8081/bot]
    E --> F[Bot注册生成认证码]
    F --> G[用户打开浏览器]
    G --> H[输入认证码]
    H --> I[Web客户端与Bot配对]
    I --> J[开始聊天]
```

### 消息流程

```
用户输入消息
  ↓
Web客户端 (浏览器)
  ↓ WebSocket
Go服务器 (路由)
  ↓ WebSocket
Clawd Bot (处理)
  ↓ AI API调用
智谱 GLM-4.7
  ↓ AI响应
Clawd Bot
  ↓ WebSocket (拦截sendMessage)
Go服务器 (路由)
  ↓ WebSocket
Web客户端
  ↓
用户看到回复
```

---

## 📊 代码统计

| 组件 | 语言 | 行数 | 说明 |
|-----|------|------|------|
| Go服务器 | Go | ~300行 | 完全自定义 |
| Web界面 | HTML/CSS/JS | ~400行 | 完全自定义 |
| Patch | TypeScript Diff | ~275行 | 修改monitor.ts |
| 脚本 | Bash | ~200行 | 自动化工具 |
| **总计** | | **~1,175行** | **你的核心代码** |

Clawd Bot原项目：~50,000+ 行（通过submodule引入）

---

## 🎯 下一步建议

1. **完善Go服务器**
   - 添加更多日志
   - 错误处理优化
   - 心跳检测

2. **改进Web界面**
   - 添加文件上传
   - 历史记录保存
   - 更好的UI设计

3. **优化Patch**
   - 提交PR给Clawd Bot项目
   - 让更多人受益

4. **文档完善**
   - 添加API文档
   - 部署指南
   - 故障排查

---

## 🔗 相关链接

- **Go服务器入口**：`cmd/server/main.go`
- **核心逻辑**：`internal/server/server.go`
- **Patch文件**：`patches/clawdbot-telegram-websocket.patch`
- **Web界面**：`web/index.html`
- **启动脚本**：`scripts/start-all.sh`

---

**总结**：你的核心代码就是Go服务器、Web界面和Patch这三个部分，总共约1,200行代码，非常精简！
