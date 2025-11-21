package main

import (
	"fmt"
	"log"
	"time"

	"findomax/backend/internal/config"
	"findomax/backend/internal/database"
	"findomax/backend/internal/handlers"
	"findomax/backend/internal/middleware"
	"findomax/backend/internal/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Set Gin mode
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize database
	if err := database.Connect(cfg); err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}

	// Enable PostGIS extension
	if err := database.EnablePostGIS(); err != nil {
		log.Fatalf("Failed to enable PostGIS: %v", err)
	}

	// Run auto migrations
	if err := database.AutoMigrate(); err != nil {
		log.Fatalf("Database migration failed: %v", err)
	}

	// Initialize services
	emailService := services.NewEmailService(&cfg.SMTP)
	minioService, err := services.NewMinIOService(&cfg.MinIO)
	if err != nil {
		log.Fatalf("MinIO initialization failed: %v", err)
	}
	searchService := services.NewSearchService(database.DB)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(cfg, emailService)
	announcementHandler := handlers.NewAnnouncementHandler(cfg, searchService, emailService)
	uploadHandler := handlers.NewUploadHandler(minioService)
	policeHandler := handlers.NewPoliceHandler()

	// Setup router
	router := gin.Default()

	// CORS configuration
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.App.FrontendURL, "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-Captcha-Token"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Rate limiting middleware
	rateLimiter := middleware.RateLimitMiddleware(
		cfg.RateLimit.Requests,
		cfg.RateLimit.Duration,
	)

	// API routes
	api := router.Group("/api")
	{
		// Health check
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"status":  "ok",
				"version": "1.0.0",
				"time":    time.Now().Format(time.RFC3339),
			})
		})

		// Authentication routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", rateLimiter, authHandler.Register)
			auth.POST("/login", rateLimiter, authHandler.Login)
			auth.POST("/request-otp", rateLimiter, authHandler.RequestOTP)
			auth.POST("/verify-otp", rateLimiter, authHandler.VerifyOTP)
			auth.POST("/password-reset-request", rateLimiter, authHandler.PasswordResetRequest)
			auth.POST("/password-reset", rateLimiter, authHandler.PasswordReset)
			auth.POST("/refresh", rateLimiter, authHandler.RefreshToken)
		}

		// Announcements routes
		announcements := api.Group("/announcements")
		{
			// Public: list and view announcements
			announcements.GET("", middleware.OptionalAuthMiddleware(cfg), announcementHandler.GetAnnouncements)
			announcements.GET("/:id", middleware.OptionalAuthMiddleware(cfg), announcementHandler.GetAnnouncementByID)

			// Create announcement (auth required for lost, optional for found with captcha)
			announcements.POST("", func(c *gin.Context) {
				// Check if authenticated
				authHeader := c.GetHeader("Authorization")
				if authHeader != "" {
					// Authenticated request
					middleware.AuthMiddleware(cfg)(c)
					if !c.IsAborted() {
						announcementHandler.CreateAnnouncement(c)
					}
				} else {
					// Guest request - apply captcha if required
					if cfg.Features.RequireCaptchaGuest {
						middleware.CaptchaMiddleware()(c)
						if c.IsAborted() {
							return
						}
					}
					announcementHandler.CreateAnnouncement(c)
				}
			})

			// Authenticated routes
			authenticated := announcements.Group("", middleware.AuthMiddleware(cfg))
			{
				authenticated.PUT("/:id", announcementHandler.UpdateAnnouncement)
				authenticated.PUT("/:id/mark-retrieved", announcementHandler.MarkRetrieved)
				authenticated.POST("/:id/promote", announcementHandler.PromoteAnnouncement)
				authenticated.POST("/:id/contact", announcementHandler.Contact)
			}
		}

		// Upload routes (authenticated)
		uploads := api.Group("/uploads")
		uploads.Use(middleware.AuthMiddleware(cfg))
		{
			uploads.POST("/presign", uploadHandler.PresignUpload)
		}

		// Police routes
		police := api.Group("/police")
		police.Use(middleware.AuthMiddleware(cfg))
		police.Use(middleware.RequirePolice())
		{
			police.POST("/announcements/:id/note", policeHandler.AddPoliceNote)
			police.POST("/announcements/:id/deposited", policeHandler.MarkDeposited)
			police.GET("/offices", policeHandler.GetPoliceOffices)
		}

		// Admin routes (future expansion)
		admin := api.Group("/admin")
		admin.Use(middleware.AuthMiddleware(cfg))
		admin.Use(middleware.RequireAdmin())
		{
			// TODO: Add admin endpoints
			// - Verify police accounts
			// - Manage users
			// - View all activities
			// - Moderate announcements
			admin.GET("/stats", func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "Admin stats endpoint - to be implemented"})
			})
		}
	}

	// Start server
	addr := fmt.Sprintf(":%s", cfg.App.Port)
	log.Printf("🚀 Findomax API server starting on %s", addr)
	log.Printf("📝 Environment: %s", cfg.App.Env)
	log.Printf("🌍 Frontend URL: %s", cfg.App.FrontendURL)
	
	if err := router.Run(addr); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
