package main

import (
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"time"

	"github.com/gin-gonic/gin"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/requestid"
	"github.com/gin-contrib/timeout"

	"backend-template-1/config"
	"backend-template-1/internal/handler"
	"backend-template-1/internal/repository"
	"backend-template-1/internal/usecase"
)

func main() {
	// Initialize Zap logger
	logger, _ := zap.NewProduction()
	defer logger.Sync() // flushes buffer, if any

	sugar := logger.Sugar()

	// Load application and database configuration from environment variables
	appConfig, dbConfig := config.LoadConfig()
	// Initialize the database connection using the loaded configuration
	db := repository.InitDB(dbConfig)

	r := gin.Default()
	// Add middlewares
	r.Use(gin.LoggerWithWriter(gin.DefaultWriter, "/metrics")) // Exclude /metrics from logging

	// gin.Logger() middleware logs each request made to the server,
	// providing useful information for debugging and monitoring.
	r.Use(gin.Logger()) // Request logging

	// gin.Recovery() middleware recovers from any panics and writes a 500 error if there is one,
	// ensuring the server doesn't crash.
	r.Use(gin.Recovery())

	// Panic recovery
	// requestid.New() middleware generates a unique request ID for each request,
	// which can be useful for tracing requests in logs.
	r.Use(requestid.New()) // Request ID

	// timeout.New() middleware sets a timeout for requests, ensuring that requests do not hang indefinitely.
	// Here, it's set to 10 seconds.
	r.Use(timeout.New(timeout.WithTimeout(10 * time.Second))) // Timeout middleware

	// Basic CORS configuration
	// cors.New() middleware allows cross-origin requests from any origin and supports common HTTP methods and headers,
	// which is essential for enabling frontend applications to interact with the backend.
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept"},
	}))

	// Health check endpoint
	// The /health endpoint returns a simple JSON response indicating the service is healthy.
	// This is useful for monitoring the service's basic health.
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	// Readiness endpoint
	// The /readiness endpoint indicates whether the service is ready to handle requests.
	// This can be used by load balancers to determine if the service should receive traffic.
	r.GET("/readiness", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	// Metrics endpoint for Prometheus
	// The /metrics endpoint exposes Prometheus metrics, allowing for monitoring of various application metrics.
	// The promhttp.Handler() is wrapped with Gin to serve these metrics.
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// Setup routes
	setupRoutes(r, db)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-quit
		sugar.Info("Shutting down server...")

		// Retrieve the underlying sql.DB object to close the database connection
		sqlDB, err := db.DB()
		if err != nil {
			sugar.Fatal("Failed to get database instance:", err)
		}

		if err := sqlDB.Close(); err != nil {
			sugar.Fatal("Failed to close database:", err)
		}

		logger.Info("Server exiting")
	}()

	// Start the Gin server on the specified port
	r.Run(":" + appConfig.Port)
}

// setupRoutes configures the Gin router with all the necessary routes.
// This function helps keep the main function clean and organized, especially as the number of routes grows.
func setupRoutes(r *gin.Engine, db *gorm.DB) {
	// Initialize usecase and handler
	userRepo := repository.NewUserRepository(db)
	userUsecase := usecase.NewUserUsecase(userRepo)
	userHandler := handler.NewUserHandler(userUsecase)

	// Define routes
	r.POST("/register", userHandler.RegisterUser)
}
