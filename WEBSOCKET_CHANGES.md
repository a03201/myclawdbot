# Clawd Bot WebSocket 修改记录

**重要：本项目使用 `/Users/liuxin/work/myclawdbot/clawdbot` 下的代码**

## 目录结构说明

### ❌ 不要动：`/Users/liuxin/work/clawdbot`
- 这是原始的 clawdbot 代码库
- 不要在这里进行任何修改

### ✅ 正确目录：`/Users/liuxin/work/myclawdbot`
- 我们的项目在这里
- clawdbot 作为 submodule 在 `clawdbot/` 子目录

## 修改的文件列表

### 1. TypeScript 类型定义
**文件**: `src/config/types.telegram.ts`
**修改**: 添加了 `useWebSocket` 和 `wsUrl` 字段
```typescript
/** Use WebSocket mode instead of Telegram API polling. Default: false. */
useWebSocket?: boolean;
/** WebSocket server URL for WebSocket mode (e.g., ws://localhost:8081/bot). */
wsUrl?: string;
```

### 2. Zod Schema 验证
**文件**: `src/config/zod-schema.providers-core.ts`
**修改**: 添加了字段验证规则
```typescript
useWebSocket: z.boolean().optional(),
wsUrl: z.string().optional(),
```

### 3. Telegram Monitor
**文件**: `src/telegram/monitor.ts`
**修改**: 添加了从配置读取 WebSocket 设置
- 从配置文件读取 `useWebSocket` 和 `wsUrl`
- 支持环境变量 `TELEGRAM_USE_WEBSOCKET` 和 `TELEGRAM_WS_URL`

### 4. 默认模型配置
**文件**: `src/agents/defaults.ts`
**修改**: 切换到 MiniMax 模型
```typescript
export const DEFAULT_PROVIDER = "minimax";
export const DEFAULT_MODEL = "MiniMax-M2.1";
export const DEFAULT_CONTEXT_TOKENS = 200_000;
```

### 5. MiniMax Provider 配置
**文件**: `src/agents/models-config.providers.ts`
**修改**: 使用 MiniMax 国内版
```typescript
const MINIMAX_API_BASE_URL = "https://api.minimaxi.com/v1";
api: "openai-completions",
```

## 配置文件

### 1. 主配置文件
**文件**: `~/.clawdbot/clawdbot.json`
**内容**:
```json
{
  "channels": {
    "telegram": {
      "enabled": true,
      "useWebSocket": true,
      "wsUrl": "ws://hd.ipfsalbum.com/bot",
      "botToken": "ws-virtual-token"
    }
  }
}
```

### 2. MiniMax API Key 配置详解

**文件位置**: `/Users/liuxin/work/myclawdbot/clawdbot/.env`

**文件内容**:
```bash
# MiniMax API配置
MINIMAX_API_KEY=sk-cp-zlJgxfQo8ng6DiQQEPdY6BiJTkWIFZTv9gnBrgohCpDP_5wZ1RjQHmsdOgCkdQoZh3N3_6tPvWhOx4wMSlTgSNXodZ5zNstBN9IWzD9RluJieJ92jCC-WEk
```

**🔑 API Key 读取流程**:

1. **脚本加载环境变量** (`scripts/start-bot.sh`)
   ```bash
   # 加载 .env 文件
   if [ -f .env ]; then
       echo "加载 .env 文件..."
       export $(grep -v '^#' .env | xargs)
   fi
   # 结果：MINIMAX_API_KEY 环境变量被设置
   ```

2. **代码读取环境变量** (`src/agents/models-config.providers.ts`)
   ```typescript
   const minimaxKey =
     resolveEnvApiKeyVarName("minimax");  // 读取 MINIMAX_API_KEY 环境变量
   ```

3. **models.json 配置** (`~/.clawdbot/agents/main/agent/models.json`)
   ```json
   {
     "providers": {
       "minimax": {
         "apiKey": "MINIMAX_API_KEY"  // 指向环境变量
       }
     }
   }
   ```

**⚠️ 重要提示**:
- `.env` 文件包含敏感信息，**不会被提交到 git**
- 本地配置文件，仅在运行时加载
- 如果 API key 失效，只需更新 `.env` 文件
- 确保 `.env` 文件权限安全（建议 `chmod 600 .env`）

### 3. 启动脚本
**文件**: `/Users/liuxin/work/myclawdbot/scripts/start-bot.sh`
**修改**: 添加了 .env 文件加载
```bash
# 加载 .env 文件
if [ -f .env ]; then
    echo "加载 .env 文件..."
    export $(grep -v '^#' .env | xargs)
fi
```

## 远程服务器

### 服务器信息
- 地址: `root@hd.ipfsalbum.com`
- 部署目录: `/opt/myclawdbot`
- HTTP: http://hd.ipfsalbum.com
- HTTPS (Cloudflare): https://gas.ipfsalbum.com

### Bot 连接
- WebSocket URL: `ws://hd.ipfsalbum.com/bot`
- Bot 会显示 8 位认证码

### Web 客户端
- URL: https://gas.ipfsalbum.com
- 自动使用 `wss://` 协议（浏览器安全策略）

## 部署脚本

### 1. 部署远程服务器
**文件**: `scripts/start-remote-server.sh`
**功能**:
- 编译 Go 服务器（Linux x86_64）
- 上传二进制文件到服务器
- 上传 web 目录
- 重启服务
- 测试连接

**使用方法**:
```bash
cd /Users/liuxin/work/myclawdbot
./scripts/start-remote-server.sh
```

### 2. 启动本地 Bot
**文件**: `scripts/start-bot.sh`
**功能**:
- 切换到 clawdbot 目录
- 加载 .env 文件
- 编译并启动 bot
- 显示认证码

**使用方法**:
```bash
cd /Users/liuxin/work/myclawdbot
./scripts/start-bot.sh
```

## 工作流程

### 首次部署或更新服务器代码
1. 修改代码（在 `/Users/liuxin/work/myclawdbot/clawdbot`）
2. 编译: `pnpm build`
3. 部署: `./scripts/start-remote-server.sh`

### 启动 Bot
1. 确保 `.env` 文件存在且包含 MINIMAX_API_KEY
2. 运行: `./scripts/start-bot.sh`
3. 等待认证码显示
4. 打开浏览器: https://gas.ipfsalbum.com
5. 输入认证码

## 常见问题

### Q: Bot 启动后报错 "No API key found for provider minimax"
A: 检查 `.env` 文件是否存在且包含 MINIMAX_API_KEY

### Q: 认证码显示不出来
A: 检查日志中是否有 "WebSocket mode ENABLED" 消息
   - 如果没有：检查 `~/.clawdbot/clawdbot.json` 配置
   - 如果有：等待几秒，认证码会显示

### Q: 浏览器连接不上服务器
A: 检查是否使用 `wss://` 协议
   - Web 自动使用 wss://（已修复）
   - Bot 使用 ws://hd.ipfsalbum.com/bot

## 性能对比

- Zhipu AI（智谱）: 27-47 秒/请求 ❌
- MiniMax（国内版）: 7-17 秒/请求 ✅

性能提升：**2-5倍**

## Git 仓库

- GitHub: https://github.com/a03201/myclawdbot
- 最新版本: v1.0.0

---

**最后更新**: 2026-01-28
**作者**: Claude Sonnet 4.5
