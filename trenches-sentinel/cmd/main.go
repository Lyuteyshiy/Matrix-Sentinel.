package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"trenches-sentinel/api"
	"trenches-sentinel/internal/analyzer"
	"trenches-sentinel/internal/matrix"
	"trenches-sentinel/internal/network"
)

func main() {
	fmt.Println(">>> SENTINEL INITIALIZED")

	// Global context for matrix shutdown [cite: 2026-02-05]
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize components
	m := &matrix.TemporalMatrix{}
	db := &api.Storage{
		Tokens: make(map[string]api.TokenInfo),
	}

	// Seed data for search tests
	db.Tokens["0x1"] = api.TokenInfo{Name: "Sentinel", Addr: "0x123", Creator: "Dev_Alpha"}

	streamer := &network.Streamer{Matrix: m}
	streamer.Run(ctx)

	engine := &analyzer.Engine{
		ActiveTasks: make(map[string]*analyzer.AnalysisTask),
	}

	// Setup Server - fields match exported Capitalized names in api/server.go
	server := &api.Server{
		Engine: engine,
		DB:     db,
		Matrix: m,
	}

	go func() {
		if err := server.Start(); err != nil {
			fmt.Printf("[CRITICAL] Server failed: %v\n", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	fmt.Println("\n[SYSTEM] Shutdown. Eternal loop closing.")
	cancel() // Automatic call to matrix [cite: 2026-02-05]
	time.Sleep(1 * time.Second)
}
