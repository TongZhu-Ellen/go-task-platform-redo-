package job

import (
	"net/http"
	"strconv"
	"time"

	"go-task-platform/api"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

// POST /jobs
func (h *Handler) Create(c *gin.Context) {
	var req api.JobRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	availableAt := req.AvailableAt
	if availableAt == nil {
		now := time.Now()
		availableAt = &now
	}

	jobp := &Job{
		Type:        req.Type,
		Args:        req.Args,
		State:       api.JobAvailable,
		AvailableAt: availableAt,
	}

	if err := h.repo.create(c.Request.Context(), jobp); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create job",
		})
		return
	}

	c.JSON(http.StatusCreated, jobp)
}

// GET /jobs/:id
func (h *Handler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid job id",
		})
		return
	}

	jobp, err := h.repo.getByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to get job",
		})
		return
	}

	if jobp == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "job not found",
		})
		return
	}

	c.JSON(http.StatusOK, jobp)
}