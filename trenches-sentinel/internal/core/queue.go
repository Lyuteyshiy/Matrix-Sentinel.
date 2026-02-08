package core

import "sync"

type Task struct {
	ID      string
	Payload []byte
	Type    string
}

type WorkerPool struct {
	Tasks   chan Task
	Results chan string
	WG      sync.WaitGroup
}

func NewPool(workers int) *WorkerPool {
	return &WorkerPool{
		Tasks:   make(chan Task, 100),
		Results: make(chan string, 100),
	}
}

func (p *WorkerPool) Start(workerFunc func(Task) string) {
	for i := 0; i < 5; i++ {
		p.WG.Add(1)
		go func() {
			defer p.WG.Done()
			for task := range p.Tasks {
				p.Results <- workerFunc(task)
			}
		}()
	}
}
