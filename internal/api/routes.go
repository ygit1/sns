package api

import (
	"database/sql"
	"net/http"
	"strconv"

	"sns/internal/config"
	"sns/internal/middleware"
	"sns/internal/models"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, db *sql.DB) {
	cfg := config.Load()
	
	// Initialize repositories
	userRepo := models.NewUserRepository(db)
	postRepo := models.NewPostRepository(db)
	commentRepo := models.NewCommentRepository(db)
	likeRepo := models.NewLikeRepository(db)
	followRepo := models.NewFollowRepository(db)
	hashtagRepo := models.NewHashtagRepository(db)
	notificationRepo := models.NewNotificationRepository(db)

	// Initialize handlers
	authHandlers := NewAuthHandlers(userRepo, cfg.JWTSecret)
	postHandlers := NewPostHandlers(postRepo, commentRepo, likeRepo, hashtagRepo, notificationRepo)
	searchHandlers := NewSearchHandlers(userRepo, postRepo)
	followHandlers := NewFollowHandlers(followRepo, notificationRepo)
	notificationHandlers := NewNotificationHandlers(notificationRepo)

	// Rate limiter
	rateLimiter := middleware.NewRateLimiter(10, 100)

	// API routes
	api := router.Group("/api")
	api.Use(rateLimiter.Middleware())
	{
		// Health check
		api.GET("/health", healthCheck)

		// Authentication routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandlers.Register)
			auth.POST("/login", authHandlers.Login)
		}

		// Protected routes
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
		{
			// User routes
			protected.GET("/profile", authHandlers.GetProfile)
			protected.PUT("/profile", authHandlers.UpdateProfile)
			
			// Post routes
			protected.POST("/posts", postHandlers.CreatePost)
			protected.DELETE("/posts/:id", postHandlers.DeletePost)
			protected.POST("/posts/:id/like", postHandlers.LikePost)
			protected.DELETE("/posts/:id/like", postHandlers.UnlikePost)
			protected.POST("/posts/:id/comments", postHandlers.CreateComment)
			
			// Timeline
			protected.GET("/timeline", postHandlers.GetTimeline)
			
			// Follow routes
			protected.POST("/users/:id/follow", followHandlers.Follow)
			protected.DELETE("/users/:id/follow", followHandlers.Unfollow)
			
			// Notification routes
			protected.GET("/notifications", notificationHandlers.GetNotifications)
			protected.PUT("/notifications/:id/read", notificationHandlers.MarkAsRead)
			protected.PUT("/notifications/read-all", notificationHandlers.MarkAllAsRead)
		}

		// Public routes with optional auth
		public := api.Group("/")
		public.Use(middleware.OptionalAuthMiddleware(cfg.JWTSecret))
		{
			// User routes
			public.GET("/users/:id", getUserHandler(userRepo))
			public.GET("/users/:id/posts", getUserPostsHandler(postRepo))
			public.GET("/users/:id/followers", followHandlers.GetFollowers)
			public.GET("/users/:id/following", followHandlers.GetFollowing)
			
			// Post routes
			public.GET("/posts/:id", postHandlers.GetPost)
			public.GET("/posts", getAllPostsHandler(postRepo))
			
			// Search routes
			public.GET("/search/users", searchHandlers.SearchUsers)
			public.GET("/search/posts", searchHandlers.SearchPosts)
			public.GET("/search", searchHandlers.GlobalSearch)
			
			// Hashtag routes
			public.GET("/hashtags/trending", postHandlers.GetTrendingHashtags)
			public.GET("/hashtags/:hashtag/posts", postHandlers.GetPostsByHashtag)
		}
	}

	// Static files and frontend
	router.Static("/static", "./web/static")
	router.LoadHTMLGlob("web/templates/*")
	router.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title": "Advanced SNS",
		})
	})
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"service": "sns-api",
		"version": "2.0",
	})
}

func getUserHandler(userRepo *models.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		var user *models.User
		var err error

		// Try to parse as ID first
		if id, parseErr := strconv.Atoi(idStr); parseErr == nil {
			user, err = userRepo.GetByID(id)
		} else {
			// If not a number, treat as username
			user, err = userRepo.GetByUsername(idStr)
		}

		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}

		c.JSON(http.StatusOK, user)
	}
}

func getUserPostsHandler(postRepo *models.PostRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
			return
		}

		limit := 20
		offset := 0

		if l := c.Query("limit"); l != "" {
			if val, err := strconv.Atoi(l); err == nil && val > 0 && val <= 100 {
				limit = val
			}
		}

		if o := c.Query("offset"); o != "" {
			if val, err := strconv.Atoi(o); err == nil && val >= 0 {
				offset = val
			}
		}

		posts, err := postRepo.GetByUserID(id, limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get posts"})
			return
		}

		c.JSON(http.StatusOK, posts)
	}
}

func getAllPostsHandler(postRepo *models.PostRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit := 20
		offset := 0

		if l := c.Query("limit"); l != "" {
			if val, err := strconv.Atoi(l); err == nil && val > 0 && val <= 100 {
				limit = val
			}
		}

		if o := c.Query("offset"); o != "" {
			if val, err := strconv.Atoi(o); err == nil && val >= 0 {
				offset = val
			}
		}

		// Get all posts (public timeline)
		posts, err := postRepo.GetAllPosts(limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get posts"})
			return
		}

		c.JSON(http.StatusOK, posts)
	}
}