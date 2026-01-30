package server

import (
	"crypto/md5"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Message types
const (
	MessageTypeChat   = "chat"
	MessageTypeAuth   = "auth"
	MessageTypeStatus  = "status"
	MessageTypeError  = "error"
	MessageTypeResponse = "response" // Bot回复消息
)

// Client represents a WebSocket client connection
type Client struct {
	ID         int
	Type       string // "bot" or "web"
	Code       string // Auth code (only for bots)
	BotID      string // Fixed Bot ID from client
	Conn       *websocket.Conn
	Send       chan []byte
	Server     *Server
	Paired     bool
	PairedID   int
	RemoteAddr string // Client IP:port
	UserAgent  string // Client User-Agent
}

// Server represents the WebSocket server
type Server struct {
	clients     map[int]*Client
	botClient   *Client
	register    chan *Client
	unregister  chan *Client
	pairCode    map[string]int // code -> bot ID
	nextID      int
	mu          sync.RWMutex
	upgrader    websocket.Upgrader
}

// NewServer creates a new WebSocket server
func NewServer() *Server {
	return &Server{
		clients:   make(map[int]*Client),
		register:  make(chan *Client),
		pairCode:  make(map[string]int),
		nextID:    1,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
	}
}

// Run starts the server
func (s *Server) Run() {
	for {
		select {
		case client := <-s.register:
			s.mu.Lock()
			s.clients[client.ID] = client

			// Extract IP from RemoteAddr
			clientIP := extractIP(client.RemoteAddr)

			// Log client info
			if client.Type == "bot" {
				log.Printf("[SERVER] 🤖 Bot #%d registered from %s (IP: %s)", client.ID, client.RemoteAddr, clientIP)
			} else {
				log.Printf("[SERVER] 💻 Web client #%d registered from %s (IP: %s)", client.ID, client.RemoteAddr, clientIP)
			}
			s.mu.Unlock()

			// If bot, wait for Bot ID before generating auth code
			if client.Type == "bot" {
				log.Printf("[SERVER] Bot #%d registered from %s (IP: %s), waiting for Bot ID", client.ID, client.RemoteAddr, clientIP)
			}
		case client := <-s.unregister:
			s.handleUnregister(client)
		}
	}
}

func (s *Server) handleUnregister(client *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.clients[client.ID]; ok {
		delete(s.clients, client.ID)
		close(client.Send)

		// Remove auth code
		if client.Code != "" {
			delete(s.pairCode, client.Code)
		}

		// Handle paired client
		if client.Paired {
			if pairedClient, ok := s.clients[client.PairedID]; ok {
				pairedClient.Paired = false
				pairedClient.PairedID = 0
				msg := map[string]interface{}{
					"type":    MessageTypeStatus,
					"status":  "disconnected",
					"message": "Paired client disconnected",
				}
				pairedClient.Send <- encodeJSON(msg)
			}
		}

		// Clear bot reference
		if s.botClient != nil && s.botClient.ID == client.ID {
			s.botClient = nil
		}

		log.Printf("[SERVER] Client #%d unregistered", client.ID)
	}
}

// HandleWebSocket handles web client connections
func (s *Server) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	s.handleConnection(w, r, "web")
}

// HandleBotConnection handles bot connections
func (s *Server) HandleBotConnection(w http.ResponseWriter, r *http.Request) {
	s.handleConnection(w, r, "bot")
}

func (s *Server) handleConnection(w http.ResponseWriter, r *http.Request, clientType string) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[ERROR] WebSocket upgrade failed: %v", err)
		return
	}

	s.mu.Lock()
	clientID := s.nextID
	s.nextID++
	s.mu.Unlock()

	// Get client information
	remoteAddr := r.RemoteAddr
	userAgent := r.Header.Get("User-Agent")

	// Shorten user agent if too long
	if len(userAgent) > 100 {
		userAgent = userAgent[:100] + "..."
	}

	client := &Client{
		ID:         clientID,
		Type:       clientType,
		Conn:       conn,
		Send:       make(chan []byte, 256),
		Server:     s,
		RemoteAddr: remoteAddr,
		UserAgent:  userAgent,
	}

	s.register <- client

	// Send client ID to web client
	if clientType == "web" {
		msg := map[string]interface{}{
			"type":      "connected",
			"client_id": clientID,
		}
		client.Send <- encodeJSON(msg)
	}

	go client.writePump()
	go client.readPump()
}

// PairClient pairs a web client with a bot using auth code
func (s *Server) PairClient(webClientID int, code string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Find bot with this code
	botID, exists := s.pairCode[code]
	if !exists {
		log.Printf("[SERVER] Invalid auth code: %s", code)
		return false
	}

	botClient, ok := s.clients[botID]
	if !ok || botClient.Type != "bot" {
		log.Printf("[SERVER] Bot not found for code: %s", code)
		return false
	}

	webClient, ok := s.clients[webClientID]
	if !ok {
		log.Printf("[SERVER] Web client not found: %d", webClientID)
		return false
	}

	// Pair them
	webClient.Paired = true
	webClient.PairedID = botID
	botClient.Paired = true
	botClient.PairedID = webClientID

	// Notify both
	// Extract Bot IP for display
	botIP := extractIP(botClient.RemoteAddr)

	successMsg := map[string]interface{}{
		"type":    MessageTypeStatus,
		"status":  "paired",
		"message": "Successfully paired",
		"bot_ip":  botIP,
	}

	webClient.Send <- encodeJSON(successMsg)
	botClient.Send <- encodeJSON(successMsg)

	log.Printf("[SERVER] Paired web client #%d with bot #%d", webClientID, botID)

	return true
}

// RouteMessage routes message from one client to its paired client
func (s *Server) RouteMessage(fromClientID int, data []byte) {
	log.Printf("[SERVER] RouteMessage: client #%d sent %d bytes", fromClientID, len(data))

	s.mu.RLock()
	client, ok := s.clients[fromClientID]
	s.mu.RUnlock()

	if !ok {
		log.Printf("[SERVER] RouteMessage: client #%d not found", fromClientID)
		return
	}

	if !client.Paired {
		log.Printf("[SERVER] RouteMessage: client #%d not paired", fromClientID)
		return
	}

	s.mu.RLock()
	pairedClient, ok := s.clients[client.PairedID]
	s.mu.RUnlock()

	if !ok {
		log.Printf("[SERVER] RouteMessage: paired client #%d not found", client.PairedID)
		return
	}

	log.Printf("[SERVER] RouteMessage: routing from #%d to #%d", fromClientID, client.PairedID)
	pairedClient.Send <- data
	log.Printf("[SERVER] RouteMessage: message sent to paired client")
}

func (c *Client) readPump() {
	defer func() {
		c.Server.handleUnregister(c)
		c.Conn.Close()
	}()

	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("[ERROR] WebSocket error: %v", err)
			}
			break
		}

		// 处理 Bot 的 register 消息
		if c.Type == "bot" && c.Code == "" {
			var msg map[string]interface{}
			if err := json.Unmarshal(message, &msg); err == nil {
				if msgType, ok := msg["type"].(string); ok && msgType == "register" {
					if botID, ok := msg["bot_id"].(string); ok && botID != "" {
						c.BotID = botID
						// 基于 Bot ID 生成固定认证码
						code := generateCodeForBotID(botID)
						c.Code = code

						c.Server.mu.Lock()
						c.Server.pairCode[code] = c.ID
						c.Server.botClient = c
						c.Server.mu.Unlock()

						authMsg := map[string]interface{}{
							"type":   MessageTypeAuth,
							"code":   code,
							"bot_id": c.ID,
							"message": "Your auth code",
						}
						c.Send <- encodeJSON(authMsg)
						log.Printf("[SERVER] Bot #%d registered with Bot ID: %s, auth code: %s", c.ID, botID, code)
						continue
					}
				}
			}
		}

		// Route to paired client
		c.Server.RouteMessage(c.ID, message)
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			n := len(c.Send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.Send)
			}

			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func generateCode() string {
	b := make([]byte, 4)
	rand.Read(b)
	code := fmt.Sprintf("%08d", (uint32(b[0])<<24|uint32(b[1])<<16|uint32(b[2])<<8|uint32(b[3]))%100000000)
	return code
}

// generateCodeForBotID generates a persistent auth code based on bot's ID
func generateCodeForBotID(botID string) string {
	// Use MD5 hash of botID to generate consistent code
	hash := md5.Sum([]byte(botID))
	// Convert first 4 bytes of hash to a number and format as 8 digits
	num := uint32(hash[0])<<24 | uint32(hash[1])<<16 | uint32(hash[2])<<8 | uint32(hash[3])
	code := fmt.Sprintf("%08d", num%100000000)
	return code
}

// generateCodeForBot generates a persistent auth code based on bot's IP:port
func generateCodeForBot(remoteAddr string) string {
	// Use MD5 hash of remoteAddr to generate consistent code
	hash := md5.Sum([]byte(remoteAddr))
	// Convert first 4 bytes of hash to a number and format as 8 digits
	num := uint32(hash[0])<<24 | uint32(hash[1])<<16 | uint32(hash[2])<<8 | uint32(hash[3])
	code := fmt.Sprintf("%08d", num%100000000)
	return code
}

// extractIP 从 RemoteAddr 中提取 IP 地址
// 支持 IPv4 (127.0.0.1:12345) 和 IPv6 ([::1]:8081 或 [2001:db8::1]:12345)
func extractIP(remoteAddr string) string {
	// 使用标准库解析 host:port
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		// 如果解析失败，返回原始地址
		return remoteAddr
	}

	// 如果是IPv6地址且包含在[]中，去掉方括号
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		return host[1 : len(host)-1]
	}

	return host
}

func encodeJSON(msg map[string]interface{}) []byte {
	data, _ := json.Marshal(msg)
	return data
}
