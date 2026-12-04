package handlers

import (
	"errors"
	"net/http"

	"realtime-polling/services"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type VoteHandler struct {
	voteService *services.VoteService
}

func NewVoteHandler(voteService *services.VoteService) *VoteHandler {
	return &VoteHandler{
		voteService: voteService,
	}
}

type VoteRequest struct {
	OptionID string `json:"option_id" binding:"required"`
}

func (h *VoteHandler) CastVote(c *gin.Context) {
	// Get authenticated user
	userID, ok := getAuthenticatedUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorized",
		})
		return
	}

	// Validate request body
	var req VoteRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "option_id is required",
		})
		return
	}

	// Cast vote
	vote, err := h.voteService.CastVote(
		c.Request.Context(),
		c.Param("id"),
		userID,
		req.OptionID,
	)

	if err != nil {
		switch {
		case errors.Is(err, services.ErrAlreadyVoted):
			c.JSON(http.StatusConflict, gin.H{
				"error": err.Error(),
			})

		case errors.Is(err, services.ErrInvalidVote):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})

		case errors.Is(err, services.ErrPollNotFound):
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Poll not found",
			})

		case errors.Is(err, services.ErrPollClosed):
			c.JSON(http.StatusConflict, gin.H{
				"error": err.Error(),
			})

		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Internal server error",
			})
		}

		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Vote submitted successfully",
		"vote":    vote,
	})
}

// Optional: keep this import used if your IDE reports otherwise.
// The handler shares the authentication helper from poll_handler.go.
var _ bson.ObjectID
