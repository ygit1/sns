package main

import (
	"log"
	"net/http"

	"sns/internal/config"
	"sns/internal/database"
	"sns/internal/web"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	router := gin.Default()

	// テンプレート関数の設定
	router.SetFuncMap(web.GetTemplateFuncs())

	// HTMLテンプレートの読み込み
	router.LoadHTMLGlob("web/templates/*")

	// Web handlers
	webHandlers := web.NewWebHandlers(db)

	// Web routes
	router.GET("/", func(c *gin.Context) {
		sessionID, _ := c.Cookie("session_id")
		if _, authenticated := webHandlers.GetUserFromSession(sessionID); authenticated {
			c.Redirect(http.StatusSeeOther, "/dashboard")
			return
		}
		webHandlers.LoginPage(c)
	})

	router.POST("/login", webHandlers.HandleLogin)
	router.POST("/register", webHandlers.HandleRegister)
	router.GET("/dashboard", webHandlers.Dashboard)
	router.POST("/post", webHandlers.CreatePost)
	router.GET("/profile/:username", webHandlers.UserProfile)
	router.POST("/follow/:username", webHandlers.FollowUser)
	router.POST("/unfollow/:username", webHandlers.UnfollowUser)
	router.POST("/like/:id", webHandlers.LikePost)
	router.GET("/logout", webHandlers.Logout)

	log.Printf("Server starting on port %s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, router))
}