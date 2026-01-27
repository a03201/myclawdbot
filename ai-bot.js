/**
 * AI Bot with Claude Integration
 * 直接集成 Claude AI 的简单 Bot
 */

import WebSocket from 'ws';
import fetch from 'node-fetch';

const GO_SERVER = 'ws://localhost:8081/bot';
const CLAUDE_API_KEY = process.env.ANTHROPIC_API_KEY || '';

console.log('🤖 AI Bot with Claude Integration');
console.log('====================================');
console.log('');
console.log(`Go WebSocket Server: ${GO_SERVER}`);
console.log('');

if (!CLAUDE_API_KEY) {
  console.error('❌ ANTHROPIC_API_KEY not set!');
  console.log('   Please set: export ANTHROPIC_API_KEY=your_key_here');
  process.exit(1);
}

let goServerWs = null;
let authCode = null;

// 连接到 Go 服务器
function connectToGoServer() {
  console.log('[1/1] Connecting to Go WebSocket Server...');

  goServerWs = new WebSocket(GO_SERVER);

  goServerWs.on('open', () => {
    console.log('✅ Connected to Go WebSocket Server');
    console.log('');
  });

  goServerWs.on('message', async (data) => {
    try {
      const msg = JSON.parse(data.toString());
      await handleGoServerMessage(msg);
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

// 处理来自 Go 服务器的消息
async function handleGoServerMessage(msg) {
  switch (msg.type) {
    case 'auth':
      authCode = msg.code;
      console.log('========================================');
      console.log(`  🔐 AUTH CODE: ${authCode}`);
      console.log('========================================');
      console.log('  请打开: http://localhost:8081');
      console.log('  输入上面的配对码与 AI 助手聊天');
      console.log('========================================');
      console.log('');
      break;

    case 'status':
      if (msg.status === 'paired') {
        console.log('✅ Web 客户端已配对！可以开始聊天了');
        console.log('');
        console.log('💬 提示: 发送消息开始与 Claude 对话');
        console.log('');
      }
      break;

    case 'chat':
      // 收到来自 Web 客户端的消息
      if (msg.text) {
        console.log(`[User] "${msg.text}"`);

        // 调用 Claude API
        try {
          const response = await callClaude(msg.text);
          console.log(`[Claude] "${response}"`);

          // 发送回复到 Go 服务器
          if (goServerWs && goServerWs.readyState === WebSocket.OPEN) {
            goServerWs.send(JSON.stringify({
              type: 'chat',
              text: response,
              timestamp: Date.now()
            }));
          }
        } catch (error) {
          console.error('[Claude] API Error:', error.message);

          // 发送错误消息
          if (goServerWs && goServerWs.readyState === WebSocket.OPEN) {
            goServerWs.send(JSON.stringify({
              type: 'chat',
              text: `抱歉，我遇到了一些问题：${error.message}`,
              timestamp: Date.now()
            }));
          }
        }
      }
      break;
  }
}

// 调用 Claude API
async function callClaude(userMessage) {
  console.log('[Claude] Thinking...');

  const response = await fetch('https://api.anthropic.com/v1/messages', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'x-api-key': CLAUDE_API_KEY,
      'anthropic-version': '2023-06-01'
    },
    body: JSON.stringify({
      model: 'claude-3-5-sonnet-20241022',
      max_tokens: 1024,
      messages: [
        {
          role: 'user',
          content: userMessage
        }
      ]
    })
  });

  if (!response.ok) {
    const error = await response.text();
    throw new Error(`Claude API error: ${response.status} ${error}`);
  }

  const data = await response.json();
  return data.content[0].text;
}

// 启动
connectToGoServer();

// 优雅退出
process.on('SIGINT', () => {
  console.log('');
  console.log('👋 Shutting down...');
  if (goServerWs) goServerWs.close();
  process.exit(0);
});
