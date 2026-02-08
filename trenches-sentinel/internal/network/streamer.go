package network

import (
	"context"
	"math/rand"
	"time"
	"trenches-sentinel/internal/matrix"
)

type Streamer struct {
	Matrix *matrix.TemporalMatrix
}

// Run initiates the eternal data collection loop [2026-02-05]
func (s *Streamer) Run(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return // Graceful shutdown
			case <-ticker.C:
				// Simulate network latency data
				newData := rand.Float64() * 50
				s.Matrix.Push(newData)
			}
		}
	}()
}
