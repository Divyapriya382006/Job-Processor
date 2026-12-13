
package worker

import (
	"context"
	"sync"
	"github.com/Divyapriya382006/concurrent-job-processor/internal/job"
	"github.com/Divyapriya382006/concurrent-job-processor/internal/queue"
)

type Pool struct {
	workers []*Worker
	wg      sync.WaitGroup
}

func NewPool(size int, q *queue.Queue, manager *job.Manager) *Pool {
	p := &Pool{
		workers: make([]*Worker, 0, size),
	}

	for i := 1; i <= size; i++ {
		p.workers = append(p.workers, NewWorker(i, q, manager))
	}

	return p
}

func (p *Pool) Start(ctx context.Context) {
	for _, w := range p.workers {
		p.wg.Add(1)

		go func(worker *Worker) {
			defer p.wg.Done()
			worker.Start(ctx)
		}(w)
	}
}

func (p *Pool) Wait() {
	p.wg.Wait()
}
