package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"realtime-polling/config"
	"realtime-polling/database"
	"realtime-polling/handlers"
	"realtime-polling/middleware"
	"realtime-polling/realtime"
	"realtime-polling/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found; using system environment variables")
	}

	// Load application configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Configuration error:", err)
	}

	// Connect MongoDB
	mongoClient, err := database.ConnectMongo(cfg.MongoURI)
	if err != nil {
		log.Fatal(err)
	}
	defer mongoClient.Disconnect(context.Background())

	mongoDB := mongoClient.Database(cfg.MongoDatabase)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	if err := database.CreateIndexes(ctx, mongoDB); err != nil {
		log.Fatal("Index creation failed:", err)
	}

	// Connect Redis
	redisClient, err := database.ConnectRedis(
		cfg.RedisAddr,
		cfg.RedisPassword,
		cfg.RedisDB,
		cfg.RedisTLS,
	)
	if err != nil {
		log.Fatal(err)
	}
	defer redisClient.Close()

	// hub := realtime.NewHub()

	// appCtx, appCancel := context.WithCancel(context.Background())
	// defer appCancel()

	// go realtime.StartSubscriber(appCtx, redisClient, hub)

	hub := realtime.NewHub()

	appCtx, appCancel := context.WithCancel(context.Background())
	defer appCancel()

	go realtime.StartSubscriber(appCtx, redisClient, hub)

	wsHandler := handlers.NewWebSocketHandler(
		mongoDB.Collection("polls"),
		redisClient,
		hub,
	)

	// Initialize Gin
	router := gin.Default()

	allowedOrigins := []string{"http://localhost:5173"}
	if envOrigins := strings.TrimSpace(os.Getenv("FRONTEND_ORIGIN")); envOrigins != "" {
		allowedOrigins = nil
		for _, o := range strings.Split(envOrigins, ",") {
			o = strings.TrimRight(strings.TrimSpace(o), "/")
			if o != "" {
				allowedOrigins = append(allowedOrigins, o)
			}
		}
	}

	router.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: false,
	}))

	// Initialize authentication
	authService := services.NewAuthService(
		mongoDB.Collection("users"),
		cfg.JWTSecret,
	)
	authHandler := handlers.NewAuthHandler(authService)

	// Initialize poll management
	pollService := services.NewPollService(
		mongoClient,
		mongoDB.Collection("polls"),
		mongoDB.Collection("votes"),
		redisClient,
	)
	pollHandler := handlers.NewPollHandler(pollService)

	voteService := services.NewVoteService(
		mongoDB.Collection("polls"),
		mongoDB.Collection("votes"),
		redisClient,
	)

	voteHandler := handlers.NewVoteHandler(voteService)
	rebuildCtx, rebuildCancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)

	if err := voteService.RebuildVoteCounts(rebuildCtx); err != nil {
		rebuildCancel()
		log.Fatal("Redis vote count rebuild failed:", err)
	}

	rebuildCancel()

	log.Println("Redis vote counts rebuilt successfully")

	// Public authentication routes
	authRoutes := router.Group("/api/auth")
	{
		authRoutes.POST("/register", authHandler.Register)
		authRoutes.POST("/login", authHandler.Login)
	}

	// Protected routes
	protected := router.Group("/api")
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	protected.POST("/polls/:id/vote", voteHandler.CastVote)

	protected.GET("/auth/me", authHandler.Me)

	protected.POST("/polls", pollHandler.CreatePoll)
	protected.PUT("/polls/:id", pollHandler.UpdatePoll)
	protected.DELETE("/polls/:id", pollHandler.DeletePoll)
	protected.PATCH("/polls/:id/close", pollHandler.ClosePoll)

	// Public poll routes
	router.GET("/api/polls", pollHandler.GetAllPolls)
	router.GET("/api/polls/:id", pollHandler.GetPollByID)

	router.GET("/api/polls/:id/ws", wsHandler.Connect)

	// Health check
	router.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(
			c.Request.Context(),
			3*time.Second,
		)
		defer cancel()

		mongoStatus := "connected"
		redisStatus := "connected"

		if err := mongoClient.Ping(ctx, nil); err != nil {
			mongoStatus = "disconnected"
		}

		if err := redisClient.Ping(ctx).Err(); err != nil {
			redisStatus = "disconnected"
		}

		status := http.StatusOK
		if mongoStatus != "connected" || redisStatus != "connected" {
			status = http.StatusServiceUnavailable
		}

		c.JSON(status, gin.H{
			"server":  "running",
			"mongodb": mongoStatus,
			"redis":   redisStatus,
		})
	})

	// Start server
	log.Println("Server starting on port", cfg.Port)

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Server failed:", err)
	}
}
