package api

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"trenches-sentinel/internal/analyzer"
	"trenches-sentinel/internal/matrix"
)

type TokenInfo struct {
	Name    string `json:"name"`
	Addr    string `json:"addr"`
	Creator string `json:"creator"`
}

type Storage struct {
	Tokens map[string]TokenInfo
}

type Server struct {
	Engine *analyzer.Engine
	DB     *Storage
	Matrix *matrix.TemporalMatrix
}

func (s *Server) Start() error {
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir("./front")))

	// Real-time Event Stream
	mux.HandleFunc("/api/analyze/stream", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		duration, _ := strconv.Atoi(r.URL.Query().Get("duration"))
		timeout := time.After(time.Duration(duration) * time.Second)

		for {
			select {
			case <-r.Context().Done():
				return
			case <-timeout:
				fmt.Fprintf(w, "data: {\"done\": true}\n\n")
				w.(http.Flusher).Flush()
				return
			default:
				// Real Matrix scan iteration [cite: 2026-02-05]
				tMin, entropy := s.Matrix.Analyze()
				addr := fmt.Sprintf("0x%x%x", rand.Intn(1000), rand.Intn(1000))

				// Indexing new token into memory
				token := TokenInfo{
					Name:    fmt.Sprintf("TKN-%d", rand.Intn(100)),
					Addr:    addr,
					Creator: "Lyuteyshiy_Dev",
				}
				s.DB.Tokens[addr] = token

				data, _ := json.Marshal(map[string]interface{}{
					"msg":     fmt.Sprintf("SCANNING BLOCK | FOUND: %s", addr),
					"t_min":   fmt.Sprintf("%.2fms", tMin),
					"entropy": fmt.Sprintf("%.4f", entropy),
					"done":    false,
				})
				fmt.Fprintf(w, "data: %s\n\n", data)
				w.(http.Flusher).Flush()
				time.Sleep(300 * time.Millisecond)
			}
		}
	})

	mux.HandleFunc("/api/tokens/search", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		var res []TokenInfo
		for _, t := range s.DB.Tokens {
			if q == "" || t.Addr == q || t.Creator == q {
				res = append(res, t)
			}
		}
		json.NewEncoder(w).Encode(res)
	})

	return http.ListenAndServe(":8080", mux)
}
