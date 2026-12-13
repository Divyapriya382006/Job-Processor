
package worker

import (
	"context"
	"log"
	"time"
	"github.com/Divyapriya382006/concurrent-job-processor/internal/job"
	"github.com/Divyapriya382006/concurrent-job-processor/internal/queue"
)

type Worker struct{
	ID int
	Queue *queue.Queue
	Manager *job.Manager
}

func NewWorker(id int, q *queue.Queue, m *job.Manager)*Worker{
	return &Worker{
		ID:id,
		Queue:q,
		Manager:m,
	}
}

func (w *Worker) Start(ctx context.Context) {
	for {
		j, err := w.Queue.Dequeue(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			return
		}

		if ctx.Err() != nil {
			return
		}

		log.Printf("Worker %d processing job %s", w.ID, j.ID)

		_ = w.Manager.UpdateJob(j.ID, job.Processing)

		err = Process(ctx, j)

		if err == nil {
			_ = w.Manager.UpdateJob(j.ID, job.Completed)
			log.Printf("Worker %d completed job %s", w.ID, j.ID)
			continue
		}

		j.Attempts++
		j.Error = err.Error()
		j.UpdatedAt = time.Now()

		if j.Attempts <= j.MaxRetries && ctx.Err() == nil {
			_ = w.Manager.UpdateJob(j)
			log.Printf("Worker %d retrying job %s", w.ID, j.ID)

			select {
			case <-time.After(time.Second):
				if err := w.Queue.Enqueue(ctx, j); err != nil {
					log.Printf("Worker %d could not requeue job %s: %v", w.ID, j.ID, err)
				}
			case <-ctx.Done():
				return
			}
		} else {
			_ = w.Manager.UpdateJob(j)
			_ = w.Manager.UpdateStatus(j.ID, job.Failed)
			log.Printf("Worker %d failed job %s: %v", w.ID, j.ID, err)
		}
	}
}