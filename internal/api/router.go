package api

import (
	"github.com/gin-gonic/gin"
	"github.com/Divyapriya382006/concurrent-job-processor/internal/api/handlers"
	"github.com/Divyapriya382006/concurrent-job-processor/internal/api/middleware"
	"github.com/Divyapriya382006/concurrent-job-processor/internal/job"
	"github.com/Divyapriya382006/concurrent-job-processor/internal/queue"
)

func NewRouter(manager *job.Manager, q *queue.Queue) *gin.Engine {
	r := gin.New()

	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())

	r.GET("/health", handlers.HealthCheck)

	handler := handlers.NewJobHandler(manager, q)

	api := r.Group("/api/v1")
	{
		api.POST("/jobs", handler.CreateJob)
		api.GET("/jobs", handler.GetAllJobs)
		api.GET("/jobs/:id", handler.GetJob)
	}

	return r
}
