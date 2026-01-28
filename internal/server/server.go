package server

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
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
	ID       int
	Type     string // "bot" or "web"
	Code     string // Auth code (only for bots)
	Conn     *websocket.Conn
	Send     chan []byte
	Server   *Server
	Paired   bool
	PairedID int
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
			log.Printf("[SERVER] Client #%d registered (type: %s)", client.ID, client.Type)
			s.mu.Unlock()

			// If bot, generate auth code
			if client.Type == "bot" {
				code := generateCode()
				client.Code = code
				s.mu.Lock()
				s.pairCode[code] = client.ID
				s.mu.Unlock()

				msg := map[string]interface{}{
					"type":   MessageTypeAuth,
					"code":   code,
					"bot_id": client.ID,
					"message": "Your auth code",
				}
				client.Send <- encodeJSON(msg)
				log.Printf("[SERVER] Bot #%d auth code: %s", client.ID, code)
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

	client := &Client{
		ID:     clientID,
		Type:   clientType,
		Conn:   conn,
		Send:   make(chan []byte, 256),
		Server: s,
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
	successMsg := map[string]interface{}{
		"type":    MessageTypeStatus,
		"status":  "paired",
		"message": "Successfully paired",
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

func encodeJSON(msg map[string]interface{}) []byte {
	data, _ := json.Marshal(msg)
	return data
}
