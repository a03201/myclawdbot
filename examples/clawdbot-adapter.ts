/**
 * Clawd Bot Adapter for Go WebSocket Server
 *
 * This is an example channel adapter for Clawd Bot that connects to
 * the Go WebSocket server instead of Telegram.
 *
 * Installation:
 * 1. Place this file in your Clawd Bot channels directory
 * 2. Configure in ~/.clawdbot/clawdbot.json
 */

import { WebSocket } from 'ws';
import { EventEmitter } from 'events';

interface GoChannelConfig {
  serverUrl: string; // e.g., 'ws://localhost:8080/bot'
  reconnectInterval?: number;
}

interface Message {
  type: string;
  text?: string;
  code?: string;
  timestamp?: number;
}

export class GoChannel extends EventEmitter {
  private ws: WebSocket | null = null;
  private config: GoChannelConfig;
  private reconnectTimer: NodeJS.Timeout | null = null;
  private authCode: string | null = null;

  constructor(config: GoChannelConfig) {
    super();
    this.config = {
      reconnectInterval: 5000,
      ...config
    };
  }

  /**
   * Connect to the Go WebSocket server
   */
  async connect(): Promise<void> {
    return new Promise((resolve, reject) => {
      try {
        this.ws = new WebSocket(this.config.serverUrl);

        this.ws.on('open', () => {
          console.log('[GoChannel] Connected to server');
          this.clearReconnectTimer();
          resolve();
        });

        this.ws.on('message', (data: Buffer) => {
          try {
            const message: Message = JSON.parse(data.toString());
            this.handleMessage(message);
          } catch (error) {
            console.error('[GoChannel] Failed to parse message:', error);
          }
        });

        this.ws.on('error', (error) => {
          console.error('[GoChannel] WebSocket error:', error);
          this.emit('error', error);
        });

        this.ws.on('close', () => {
          console.log('[GoChannel] Connection closed');
          this.scheduleReconnect();
        });

      } catch (error) {
        reject(error);
      }
    });
  }

  /**
   * Disconnect from the server
   */
  disconnect(): void {
    this.clearReconnectTimer();
    if (this.ws) {
      this.ws.close();
      this.ws = null;
    }
  }

  /**
   * Send a message to the paired web client
   */
  sendMessage(text: string): void {
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
      throw new Error('Not connected to server');
    }

    const message: Message = {
      type: 'chat',
      text: text,
      timestamp: Date.now()
    };

    this.ws.send(JSON.stringify(message));
  }

  /**
   * Handle incoming messages from the server
   */
  private handleMessage(message: Message): void {
    switch (message.type) {
      case 'auth':
        // Receive auth code
        this.authCode = message.code || null;
        console.log(`[GoChannel] Auth code received: ${this.authCode}`);
        console.log('[GoChannel] Please use this code in the web client to pair');
        this.emit('auth', this.authCode);
        break;

      case 'chat':
        // Receive chat message from web client
        if (message.text) {
          console.log(`[GoChannel] Received message: ${message.text}`);
          this.emit('message', {
            text: message.text,
            timestamp: message.timestamp || Date.now()
          });
        }
        break;

      case 'status':
        if (message.status === 'paired') {
          console.log('[GoChannel] Successfully paired with web client');
          this.emit('paired');
        } else if (message.status === 'disconnected') {
          console.log('[GoChannel] Web client disconnected');
          this.emit('unpaired');
        }
        break;

      case 'error':
        console.error('[GoChannel] Server error:', message.message);
        this.emit('error', message.message);
        break;
    }
  }

  /**
   * Schedule reconnection attempt
   */
  private scheduleReconnect(): void {
    if (this.reconnectTimer) return;

    this.reconnectTimer = setTimeout(() => {
      console.log('[GoChannel] Attempting to reconnect...');
      this.connect().catch(err => {
        console.error('[GoChannel] Reconnection failed:', err);
        this.scheduleReconnect();
      });
    }, this.config.reconnectInterval);
  }

  /**
   * Clear reconnection timer
   */
  private clearReconnectTimer(): void {
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
  }

  /**
   * Get the current auth code
   */
  getAuthCode(): string | null {
    return this.authCode;
  }
}

// Example usage
async function example() {
  const channel = new GoChannel({
    serverUrl: 'ws://localhost:8080/bot'
  });

  // Listen for events
  channel.on('auth', (code: string) => {
    console.log(`Your auth code is: ${code}`);
    console.log('Enter this code in the web client to pair');
  });

  channel.on('message', (msg) => {
    console.log(`Received: ${msg.text}`);

    // Process with AI and send response
    // ... (your AI processing logic here)

    // Send response back
    channel.sendMessage('This is a response from the bot');
  });

  channel.on('paired', () => {
    console.log('Web client paired successfully');
  });

  channel.on('unpaired', () => {
    console.log('Web client disconnected');
  });

  channel.on('error', (error) => {
    console.error('Channel error:', error);
  });

  // Connect to server
  await channel.connect();
}

// Export for use in Clawd Bot
export default GoChannel;

// Example Clawd Bot integration
export class ClawdBotGoIntegration {
  private channel: GoChannel;

  constructor(serverUrl: string) {
    this.channel = new GoChannel({ serverUrl });
    this.setupEventHandlers();
  }

  private setupEventHandlers(): void {
    // Handle auth code - display to user
    this.channel.on('auth', (code: string) => {
      console.log('========================================');
      console.log('  CLAWD BOT AUTH CODE');
      console.log('========================================');
      console.log(`  ${code}`);
      console.log('========================================');
      console.log('Use this code in the web client to pair');
      console.log('========================================');
    });

    // Handle incoming messages from web client
    this.channel.on('message', async (msg) => {
      console.log(`[ClawdBot] Received: ${msg.text}`);

      // Process with your AI/model
      const response = await this.processWithAI(msg.text);

      // Send response back
      this.channel.sendMessage(response);
    });

    this.channel.on('paired', () => {
      console.log('[ClawdBot] Web client paired - ready to chat!');
    });
  }

  private async processWithAI(text: string): Promise<string> {
    // Replace this with your actual AI/model integration
    // For example, calling Claude, GPT-4, etc.

    // Placeholder response
    return `Echo: ${text}`;
  }

  async start(): Promise<void> {
    await this.channel.connect();
    console.log('[ClawdBot] Started successfully');
  }

  stop(): void {
    this.channel.disconnect();
  }
}
