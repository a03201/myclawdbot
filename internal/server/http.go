package server

import (
	"encoding/json"
	"net/http"
)

// HTTPServer handles HTTP requests
type HTTPServer struct {
	wsServer *Server
}

// NewHTTPServer creates a new HTTP server
func NewHTTPServer(wsServer *Server) *HTTPServer {
	return &HTTPServer{
		wsServer: wsServer,
	}
}

// RegisterRoutes registers HTTP routes
func (h *HTTPServer) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/ws", h.wsServer.HandleWebSocket)
	mux.HandleFunc("/bot", h.wsServer.HandleBotConnection)
	mux.HandleFunc("/api/pair", h.handlePair)
	mux.HandleFunc("/api/auth-code", h.handleAuthCode)
	mux.HandleFunc("/api/status", h.handleStatus)
	mux.HandleFunc("/", h.handleIndex)
	mux.HandleFunc("/health", h.handleHealth)
}

func (h *HTTPServer) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, "web/index.html")
}

func (h *HTTPServer) handlePair(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ClientID int    `json:"client_id"`
		Code     string `json:"code"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if h.wsServer.PairClient(req.ClientID, req.Code) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "success",
			"message": "Successfully paired",
		})
	} else {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "error",
			"message": "Invalid code",
		})
	}
}

func (h *HTTPServer) handleStatus(w http.ResponseWriter, r *http.Request) {
	h.wsServer.mu.RLock()
	defer h.wsServer.mu.RUnlock()

	status := map[string]interface{}{
		"clients":       len(h.wsServer.clients),
		"bot_connected": h.wsServer.botClient != nil,
	}

	json.NewEncoder(w).Encode(status)
}

func (h *HTTPServer) handleAuthCode(w http.ResponseWriter, r *http.Request) {
	h.wsServer.mu.RLock()
	defer h.wsServer.mu.RUnlock()

	if h.wsServer.botClient == nil {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "error",
			"message": "No bot connected",
		})
		return
	}

	code := h.wsServer.botClient.Code
	if code == "" {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "error",
			"message": "Bot has no auth code yet",
		})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"code":    code,
		"bot_id":  h.wsServer.botClient.ID,
	})
}

func (h *HTTPServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
