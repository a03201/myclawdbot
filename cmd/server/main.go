package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"github.com/liuxin/myclawdbot/internal/server"
)

func main() {
	port := flag.String("port", "8080", "Server port")
	flag.Parse()

	// Create WebSocket server
	wsServer := server.NewServer()
	go wsServer.Run()

	// Create HTTP server
	httpServer := server.NewHTTPServer(wsServer)

	// Register routes
	mux := http.NewServeMux()
	httpServer.RegisterRoutes(mux)

	// Start server
	addr := ":" + *port
	log.Printf("[SERVER] Starting server on %s", addr)
	log.Printf("[SERVER] WebSocket endpoint: ws://localhost%s/ws", addr)
	log.Printf("[SERVER] Bot endpoint: ws://localhost%s/bot", addr)
	log.Printf("[SERVER] Web interface: http://localhost%s", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("[ERROR] Server failed: %v", err)
		os.Exit(1)
	}
}
