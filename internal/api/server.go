package api

import (
	"context"
	"errors"
	"net/http"
	"time"
	"github.com/Divyapriya382006/concurrent-job-processor/internal/job"
	"github.com/Divyapriya382006/concurrent-job-processor/internal/queue"
)

type Server struct {
	httpServer *http.Server
}

func NewServer(addr string, manager *job.Manager, q *queue.Queue) *Server {
	router := NewRouter(manager, q)

	return &Server{
		httpServer: &http.Server{
			Addr:         addr,
			Handler:      router,
			ReadTimeout:  10 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
	}
}

func (s *Server) Start() error {
	err := s.httpServer.ListenAndServe()

	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}

	return err
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}
