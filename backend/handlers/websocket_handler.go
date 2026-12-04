package handlers

import (
	"context"
	"net/http"
	"os"
	"strings"
	"time"

	"realtime-polling/realtime"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type WebSocketHandler struct {
	polls *mongo.Collection
	redis *redis.Client
	hub   *realtime.Hub
}

func NewWebSocketHandler(
	polls *mongo.Collection,
	redisClient *redis.Client,
	hub *realtime.Hub,
) *WebSocketHandler {
	return &WebSocketHandler{
		polls: polls,
		redis: redisClient,
		hub:   hub,
	}
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		origin := strings.TrimRight(r.Header.Get("Origin"), "/")
		if origin == "" {
			return false
		}

		envOrigins := strings.TrimSpace(os.Getenv("FRONTEND_ORIGIN"))
		if envOrigins == "" {
			return origin == "http://localhost:5173"
		}

		for _, allowed := range strings.Split(envOrigins, ",") {
			if origin == strings.TrimRight(strings.TrimSpace(allowed), "/") {
				return true
			}
		}

		return false
	},
}

func (h *WebSocketHandler) Connect(c *gin.Context) {
	pollID := c.Param("id")

	objectID, err := bson.ObjectIDFromHex(pollID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid poll ID"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var poll bson.M
	if err := h.polls.FindOne(ctx, bson.M{"_id": objectID}).Decode(&poll); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Poll not found"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	client := &realtime.Client{
		Conn:   conn,
		PollID: pollID,
	}

	// Register before fetching the snapshot.
	h.hub.Register(client)
	defer h.hub.Remove(client)

	// Fetch the latest counts after registration.
	counts, err := h.redis.HGetAll(ctx, "poll:"+pollID+":counts").Result()
	if err != nil {
		return
	}

	if err := client.SendJSON(gin.H{
		"type":    "snapshot",
		"poll_id": pollID,
		"counts":  counts,
	}); err != nil {
		return
	}

	// Keep the connection alive and detect browser disconnection.
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}
}
