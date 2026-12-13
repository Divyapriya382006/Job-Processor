package tests

import (
	"context"
	"testing"
	"time"

	"github.com/Divyapriya382006/concurrent-job-processor/internal/job"
	"github.com/Divyapriya382006/concurrent-job-processor/internal/queue"
	"github.com/Divyapriya382006/concurrent-job-processor/internal/worker"
)

func TestWorkerCompletesJob(t *testing.T) {
	repo := job.NewRepository()
	manager := job.NewManager(repo)
	q := queue.NewQueue(5)

	j, err := manager.CreateJob("email", "Test email")
	if err != nil {
		t.Fatal(err)
	}

	if err := q.Enqueue(context.Background(), j); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	pool := worker.NewPool(1, q, manager)

	pool.Start(ctx)

	deadline := time.After(5 * time.Second)

	for {
		updated, err := manager.GetJob(j.ID)
		if err != nil {
			t.Fatal(err)
		}

		if updated.Status == job.Completed {
			break
		}

		select {
		case <-deadline:
			cancel()
			pool.Wait()
			t.Fatal("job did not complete within timeout")
		default:
			time.Sleep(50 * time.Millisecond)
		}
	}

	cancel()
	pool.Wait()
}
