package main

import (
	"fmt"
	"log"
	"net/http"

	"tss20/internal/config"
	"tss20/internal/network"
)

func main() {
	if err := config.LoadConfig("config.yaml"); err != nil {
		log.Printf("Warning: Failed to load config: %v", err)
	}

	gameServer := network.NewGameServer(config.AppConfig.Game.MaxMatches)

	http.HandleFunc("/ws", gameServer.ServeWS)

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "OK")
	})

	http.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Sessions: %d, Matches: %d",
			gameServer.GetSessionManager().SessionCount(),
			gameServer.GetMatchManager().GetActiveMatchCount())
	})

	addr := config.AppConfig.Server.Address()
	log.Printf("Server starting on %s", addr)
	log.Printf("WebSocket endpoint: ws://%s/ws", addr)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
