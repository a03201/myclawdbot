/**
 * Clawd Bot Gateway Bridge
 * 桥接 Clawd Bot Gateway 和 Go WebSocket 服务器
 *
 * 这个程序会：
 * 1. 连接到 Clawd Bot Gateway (ws://localhost:18789)
 * 2. 连接到 Go WebSocket 服务器 (ws://localhost:8081/bot)
 * 3. 双向转发消息
 */

import WebSocket from 'ws';

const CLAWDBOT_GATEWAY = 'ws://127.0.0.1:18789';
const GO_SERVER = 'ws://localhost:8081/bot';
const GATEWAY_TOKEN = 'my-secret-token-123';

console.log('🦞 Clawd Bot Gateway Bridge');
console.log('=====================================');
console.log('');
console.log(`Clawd Bot Gateway: ${CLAWDBOT_GATEWAY}`);
console.log(`Go WebSocket Server: ${GO_SERVER}`);
console.log('');
console.log('Starting bridge...');
console.log('');

let clawdbotWs = null;
let goServerWs = null;
let clawdbotAuthCode = null;

// 连接到 Clawd Bot Gateway
function connectToClawdbot() {
  const url = `${CLAWDBOT_GATEWAY}?token=${GATEWAY_TOKEN}`;
  console.log(`[1/2] Connecting to Clawd Bot Gateway...`);

  clawdbotWs = new WebSocket(url);

  clawdbotWs.on('open', () => {
    console.log('✅ Connected to Clawd Bot Gateway');
    console.log('');

    // 请求会话列表
    sendToClawdbot({
      type: 'sessions/list',
      id: generateId()
    });
  });

  clawdbotWs.on('message', (data) => {
    try {
      const msg = JSON.parse(data.toString());
      handleClawdbotMessage(msg);
    } catch (e) {
      console.error('[ClawdBot] Failed to parse:', e);
    }
  });

  clawdbotWs.on('error', (error) => {
    console.error('[ClawdBot] Error:', error.message);
  });

  clawdbotWs.on('close', () => {
    console.log('[ClawdBot] Connection closed, reconnecting in 5s...');
    setTimeout(connectToClawdbot, 5000);
  });
}

// 连接到 Go 服务器
function connectToGoServer() {
  console.log(`[2/2] Connecting to Go WebSocket Server...`);

  goServerWs = new WebSocket(GO_SERVER);

  goServerWs.on('open', () => {
    console.log('✅ Connected to Go WebSocket Server');
    console.log('');
    console.log('=====================================');
    console.log('🎉 Bridge is ready!');
    console.log('=====================================');
    console.log('');
  });

  goServerWs.on('message', (data) => {
    try {
      const msg = JSON.parse(data.toString());
      handleGoServerMessage(msg);
    } catch (e) {
      console.error('[GoServer] Failed to parse:', e);
    }
  });

  goServerWs.on('error', (error) => {
    console.error('[GoServer] Error:', error.message);
  });

  goServerWs.on('close', () => {
    console.log('[GoServer] Connection closed, reconnecting in 5s...');
    setTimeout(connectToGoServer, 5000);
  });
}

// 处理来自 Clawd Bot 的消息
function handleClawdbotMessage(msg) {
  switch (msg.type) {
    case 'auth':
      clawdbotAuthCode = msg.code;
      console.log('========================================');
      console.log(`  🔐 AUTH CODE: ${clawdbotAuthCode}`);
      console.log('========================================');
      console.log('  请打开: http://localhost:8081');
      console.log('  输入上面的配对码');
      console.log('========================================');
      console.log('');
      break;

    case 'status':
      if (msg.status === 'paired') {
        console.log('✅ Web 客户端已配对！可以开始聊天了');
        console.log('');
      }
      break;

    case 'chat':
      // 收到 Go 服务器的消息，转发到 Clawd Bot
      if (msg.text) {
        console.log(`[Go -> ClawdBot] "${msg.text}"`);

        // 发送到 Clawd Bot 的 main session
        sendToClawdbot({
          type: 'sessions_send',
          id: generateId(),
          payload: {
            targetSessionId: 'main',
            text: msg.text
          }
        });
      }
      break;
  }
}

// 处理来自 Go 服务器的消息
function handleGoServerMessage(msg) {
  switch (msg.type) {
    case 'chat':
      // 收到来自 Web 客户端的消息
      if (msg.text) {
        console.log(`[Web -> ClawdBot] "${msg.text}"`);

        // 转发到 Clawd Bot
        sendToClawdbot({
          type: 'chat',
          sessionId: 'main',
          id: generateId(),
          payload: {
            text: msg.text
          }
        });
      }
      break;

    case 'status':
      if (msg.status === 'paired') {
        console.log('✅ 已与 Web 客户端配对');
        console.log('');
      }
      break;
  }
}

// 处理来自 Clawd Bot Gateway 的响应
function handleClawdbotResponse(msg) {
  if (msg.type === 'chat' && msg.payload?.text) {
    // Clawd Bot 的响应，转发到 Go 服务器
    const text = msg.payload.text;
    console.log(`[ClawdBot -> Go] "${text}"`);

    if (goServerWs && goServerWs.readyState === WebSocket.OPEN) {
      goServerWs.send(JSON.stringify({
        type: 'chat',
        text: text,
        timestamp: Date.now()
      }));
    }
  }
}

// 发送消息到 Clawd Bot
function sendToClawdbot(msg) {
  if (clawdbotWs && clawdbotWs.readyState === WebSocket.OPEN) {
    clawdbotWs.send(JSON.stringify(msg));
  }
}

// 生成随机 ID
function generateId() {
  return Math.random().toString(36).substring(2, 15);
}

// 启动桥接
connectToClawdbot();
setTimeout(connectToGoServer, 2000);

// 优雅退出
process.on('SIGINT', () => {
  console.log('');
  console.log('👋 Shutting down bridge...');
  if (clawdbotWs) clawdbotWs.close();
  if (goServerWs) goServerWs.close();
  process.exit(0);
});
