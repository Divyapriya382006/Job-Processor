
package handlers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/Divyapriya382006/concurrent-job-processor/internal/job"
	"github.com/Divyapriya382006/concurrent-job-processor/internal/queue"
)

type JobHandler struct {
	Manager *job.Manager
	Queue   *queue.Queue
}

func NewJobHandler(manager *job.Manager, q *queue.Queue) *JobHandler {
	return &JobHandler{
		Manager: manager,
		Queue:   q,
	}
}

type CreateJobRequest struct {
	Type    string `json:"type" binding:"required"`
	Payload string `json:"payload"`
}

func (h *JobHandler) CreateJob(c *gin.Context) {
	var req CreateJobRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	j, err := h.Manager.CreateJob(req.Type, req.Payload)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.Queue.Enqueue(c.Request.Context(), j); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "could not enqueue job"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"message": "job submitted successfully",
		"job":     j,
	})
}

func (h *JobHandler) GetJob(c *gin.Context) {
	id := c.Param("id")

	j, err := h.Manager.GetJob(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, j)
}

func (h *JobHandler) GetAllJobs(c *gin.Context) {
	jobs := h.Manager.GetAllJobs()

	c.JSON(http.StatusOK, gin.H{
		"jobs": jobs,
	})
}
