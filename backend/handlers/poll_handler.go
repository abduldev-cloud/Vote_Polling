package handlers

import (
	"errors"
	"log"
	"net/http"
	"time"

	"realtime-polling/services"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type PollHandler struct {
	pollService *services.PollService
}

func NewPollHandler(pollService *services.PollService) *PollHandler {
	return &PollHandler{
		pollService: pollService,
	}
}

type PollRequest struct {
	Question  string     `json:"question" binding:"required,min=5,max=200"`
	Options   []string   `json:"options" binding:"required,min=2,max=10,dive,required"`
	ExpiresAt *time.Time `json:"expires_at"`
}

func getAuthenticatedUserID(c *gin.Context) (bson.ObjectID, bool) {
	userID, exists := c.Get("userID")
	if !exists {
		return bson.NilObjectID, false
	}

	id, ok := userID.(bson.ObjectID)
	return id, ok
}

func handlePollError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrInvalidPoll):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrPollNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Poll not found"})
	case errors.Is(err, services.ErrNotPollOwner):
		c.JSON(http.StatusForbidden, gin.H{"error": "You are not the poll owner"})
	case errors.Is(err, services.ErrPollClosed):
		c.JSON(http.StatusConflict, gin.H{"error": "Poll is closed or expired"})
	case errors.Is(err, services.ErrPollHasVotes):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
	}
}

// POST /api/polls
func (h *PollHandler) CreatePoll(c *gin.Context) {
	userID, ok := getAuthenticatedUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req PollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid poll request"})
		return
	}

	poll, err := h.pollService.CreatePoll(
		c.Request.Context(),
		userID,
		services.CreatePollInput{
			Question:  req.Question,
			Options:   req.Options,
			ExpiresAt: req.ExpiresAt,
		},
	)
	if err != nil {
		log.Printf("CREATE POLL ERROR: %v", err)
		handlePollError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Poll created successfully",
		"poll":    poll,
	})
}

// GET /api/polls
func (h *PollHandler) GetAllPolls(c *gin.Context) {
	polls, err := h.pollService.GetAllPolls(c.Request.Context())
	if err != nil {
		handlePollError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"polls": polls})
}

// GET /api/polls/:id
func (h *PollHandler) GetPollByID(c *gin.Context) {
	poll, err := h.pollService.GetPollByID(
		c.Request.Context(),
		c.Param("id"),
	)
	if err != nil {
		handlePollError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"poll": poll})
}

// PUT /api/polls/:id
func (h *PollHandler) UpdatePoll(c *gin.Context) {
	userID, ok := getAuthenticatedUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req PollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid poll request"})
		return
	}

	poll, err := h.pollService.UpdatePoll(
		c.Request.Context(),
		c.Param("id"),
		userID,
		req.Question,
		req.Options,
		req.ExpiresAt,
	)
	if err != nil {
		handlePollError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Poll updated successfully",
		"poll":    poll,
	})
}

// DELETE /api/polls/:id
func (h *PollHandler) DeletePoll(c *gin.Context) {
	userID, ok := getAuthenticatedUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	err := h.pollService.DeletePoll(
		c.Request.Context(),
		c.Param("id"),
		userID,
	)
	if err != nil {
		log.Printf("CreatePoll error: %v", err)
		handlePollError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Poll deleted successfully"})
}

// PATCH /api/polls/:id/close
func (h *PollHandler) ClosePoll(c *gin.Context) {
	userID, ok := getAuthenticatedUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	err := h.pollService.ClosePoll(
		c.Request.Context(),
		c.Param("id"),
		userID,
	)
	if err != nil {
		handlePollError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Poll closed successfully",
	})
}
