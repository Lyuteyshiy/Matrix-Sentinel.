package matrix

import (
	"math"
	"sync"
)

type TemporalMatrix struct {
	mu      sync.RWMutex
	Metrics []float64
}

// Analyze calculates t-min and Shannon entropy for the network state
func (m *TemporalMatrix) Analyze() (float64, float64) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if len(m.Metrics) == 0 {
		return 0, 0
	}

	tMin := math.MaxFloat64
	var sum, entropy float64

	// Search for the smallest time (t-min) [2026-02-05]
	for _, v := range m.Metrics {
		if v < tMin && v > 0 {
			tMin = v
		}
		sum += v
	}

	for _, v := range m.Metrics {
		p := v / (sum + 1e-9)
		if p > 0 {
			entropy -= p * math.Log2(p)
		}
	}

	return tMin, entropy
}

// Push adds new telemetry data into the matrix stream
func (m *TemporalMatrix) Push(val float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Metrics = append(m.Metrics, val)
	if len(m.Metrics) > 100 {
		m.Metrics = m.Metrics[1:]
	}
}
