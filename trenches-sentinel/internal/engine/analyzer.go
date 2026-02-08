package engine

import (
	"sync"
	"time"
)

type RiskLevel string

const (
	Critical RiskLevel = "CRITICAL" // rugpull
	High     RiskLevel = "HIGH"     // drain
)

type Report struct {
	Target string
	Risk   RiskLevel
	Score  float64
}

type Sentinel struct {
	Jobs    chan string
	Results chan Report
	Wg      *sync.WaitGroup
}

func NewSentinel(workers int) *Sentinel {
	return &Sentinel{
		Jobs:    make(chan string, 100),
		Results: make(chan Report, 100),
		Wg:      &sync.WaitGroup{},
	}
}

func (s *Sentinel) Spawn(id int) {
	defer s.Wg.Done()
	for target := range s.Jobs {
		// heavy lifting here
		time.Sleep(10 * time.Millisecond)
		s.Results <- Report{Target: target, Risk: High, Score: 0.98}
	}
}
