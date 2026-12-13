package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
	"github.com/Divyapriya382006/concurrent-job-processor/internal/api"
	"github.com/Divyapriya382006/concurrent-job-processor/internal/config"
	"github.com/Divyapriya382006/concurrent-job-processor/internal/job"
	"github.com/Divyapriya382006/concurrent-job-processor/internal/queue"
	"github.com/Divyapriya382006/concurrent-job-processor/internal/worker"
)

func main() {
	cfg := config.LoadConfig()

	// Initialize repository and manager.
	repo := job.NewRepository()
	manager := job.NewManager(repo)

	// Initialize job queue.
	q := queue.NewQueue(cfg.QueueCapacity)

	// Create worker pool.
	pool := worker.NewPool(cfg.WorkerCount, q, manager)

	// Start workers.
	workerCtx, stopWorkers := context.WithCancel(context.Background())
	pool.Start(workerCtx)

	// Initialize API server.
	server := api.NewServer(":"+cfg.ServerPort, manager, q)

	// Listen for shutdown signals.
	signalCtx, stopSignal := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	serverErr := make(chan error, 1)

	go func() {
		log.Printf("Server starting on port %s", cfg.ServerPort)
		serverErr <- server.Start()
	}()

	select {
	case err := <-serverErr:
		if err != nil {
			log.Fatalf("Server error: %v", err)
		}
	case <-signalCtx.Done():
		log.Println("Shutdown signal received")
	}

	// Stop accepting new HTTP requests.
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
	}

	cancel()
	stopSignal()

	// Stop workers and wait for them.
	stopWorkers()
	pool.Wait()

	// Close queue after workers have stopped.
	q.Close()

	log.Println("Application shutdown complete")
}
