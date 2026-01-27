/**
 * Simple test bot for testing the Go WebSocket server
 *
 * This simulates a Clawd Bot connection for testing purposes.
 * Run with: npm install ws && node test-bot.js
 */

const WebSocket = require('ws');

const SERVER_URL = 'ws://localhost:8081/bot';

console.log('🦞 Test Bot - Connecting to Go WebSocket Server...');
console.log(`   URL: ${SERVER_URL}`);
console.log('');

const ws = new WebSocket(SERVER_URL);

ws.on('open', () => {
  console.log('✅ Connected to server');
  console.log('');
});

ws.on('message', (data) => {
  try {
    const msg = JSON.parse(data.toString());
    handleMessage(msg);
  } catch (e) {
    console.log('📩 Raw message:', data.toString());
  }
});

ws.on('error', (error) => {
  console.error('❌ WebSocket error:', error.message);
});

ws.on('close', () => {
  console.log('');
  console.log('🔌 Connection closed');
});

function handleMessage(msg) {
  switch (msg.type) {
    case 'auth':
      console.log('========================================');
      console.log('  🔐 AUTH CODE RECEIVED');
      console.log('========================================');
      console.log(`  Code: ${msg.code}`);
      console.log('========================================');
      console.log('  Use this code in the web client:');
      console.log('  1. Open http://localhost:8080');
      console.log('  2. Enter the code above');
      console.log('========================================');
      console.log('');
      console.log('Waiting for web client to pair...');
      break;

    case 'status':
      if (msg.status === 'paired') {
        console.log('');
        console.log('✅ Web client paired successfully!');
        console.log('📨 Ready to send/receive messages');
        console.log('');
      } else if (msg.status === 'disconnected') {
        console.log('');
        console.log('⚠️  Web client disconnected');
        console.log('');
      }
      break;

    case 'chat':
      if (msg.text) {
        console.log(`📩 Received from web client: "${msg.text}"`);

        // Echo back with a prefix
        setTimeout(() => {
          const response = JSON.stringify({
            type: 'chat',
            text: `[Bot Reply] ${msg.text}`,
            timestamp: Date.now()
          });
          ws.send(response);
          console.log(`📤 Sent reply: "${msg.text}"`);
        }, 500);
      }
      break;

    default:
      console.log('📩 Message:', msg);
  }
}

// Keep process alive
console.log('Press Ctrl+C to exit');
