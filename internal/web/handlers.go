package web

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"sns/internal/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type WebHandlers struct {
	userRepo    *models.UserRepository
	postRepo    *models.PostRepository
	followRepo  *models.FollowRepository
	sessions    map[string]int // simple session store
}

func NewWebHandlers(db *sql.DB) *WebHandlers {
	return &WebHandlers{
		userRepo:   models.NewUserRepository(db),
		postRepo:   models.NewPostRepository(db),
		followRepo: models.NewFollowRepository(db),
		sessions:   make(map[string]int),
	}
}

func (h *WebHandlers) HomePage(c *gin.Context) {
	sessionID, _ := c.Cookie("session_id")
	userID, authenticated := h.sessions[sessionID]
	
	if !authenticated {
		h.LoginPage(c)
		return
	}

	user, err := h.userRepo.GetByID(userID)
	if err != nil {
		h.LoginPage(c)
		return
	}

	timeline, _ := h.postRepo.GetTimeline(userID, 20, 0)
	trending, _ := h.getSimpleHashtags()

	data := gin.H{
		"User":     user,
		"Posts":    timeline,
		"Trending": trending,
	}

	c.HTML(http.StatusOK, "dashboard.html", data)
}

func (h *WebHandlers) LoginPage(c *gin.Context) {
	message := c.Query("message")
	error := c.Query("error")
	
	c.HTML(http.StatusOK, "login.html", gin.H{
		"Message": message,
		"Error":   error,
	})
}

func (h *WebHandlers) HandleLogin(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	if username == "" || password == "" {
		c.Redirect(http.StatusSeeOther, "/?error=Username and password required")
		return
	}

	var user *models.User
	var err error

	if strings.Contains(username, "@") {
		user, err = h.userRepo.GetByEmail(username)
	} else {
		user, err = h.userRepo.GetByUsername(username)
	}

	if err != nil {
		c.Redirect(http.StatusSeeOther, "/?error=Invalid credentials")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		c.Redirect(http.StatusSeeOther, "/?error=Invalid credentials")
		return
	}

	sessionID := h.generateSessionID()
	h.sessions[sessionID] = user.ID

	c.SetCookie("session_id", sessionID, 3600*24, "/", "", false, true)
	c.Redirect(http.StatusSeeOther, "/dashboard")
}

func (h *WebHandlers) HandleRegister(c *gin.Context) {
	username := c.PostForm("username")
	email := c.PostForm("email")
	password := c.PostForm("password")
	bio := c.PostForm("bio")

	if username == "" || email == "" || password == "" {
		c.Redirect(http.StatusSeeOther, "/?error=All fields are required")
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		c.Redirect(http.StatusSeeOther, "/?error=Registration failed")
		return
	}

	user := &models.User{
		Username: username,
		Email:    email,
		Password: string(hashedPassword),
		Bio:      bio,
	}

	if err := h.userRepo.Create(user); err != nil {
		c.Redirect(http.StatusSeeOther, "/?error=Username or email already exists")
		return
	}

	sessionID := h.generateSessionID()
	h.sessions[sessionID] = user.ID

	c.SetCookie("session_id", sessionID, 3600*24, "/", "", false, true)
	c.Redirect(http.StatusSeeOther, "/dashboard")
}

func (h *WebHandlers) Dashboard(c *gin.Context) {
	sessionID, _ := c.Cookie("session_id")
	userID, authenticated := h.sessions[sessionID]
	
	if !authenticated {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	user, err := h.userRepo.GetByID(userID)
	if err != nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	timeline, _ := h.postRepo.GetTimeline(userID, 20, 0)
	trending, _ := h.getSimpleHashtags()
	
	followerCount, _ := h.followRepo.GetFollowerCount(userID)
	followingCount, _ := h.followRepo.GetFollowingCount(userID)

	data := gin.H{
		"User":           user,
		"Posts":          timeline,
		"Trending":       trending,
		"FollowerCount":  followerCount,
		"FollowingCount": followingCount,
	}

	c.HTML(http.StatusOK, "dashboard.html", data)
}

func (h *WebHandlers) CreatePost(c *gin.Context) {
	sessionID, _ := c.Cookie("session_id")
	userID, authenticated := h.sessions[sessionID]
	
	if !authenticated {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	content := c.PostForm("content")
	imageURL := c.PostForm("image_url")

	if content == "" {
		c.Redirect(http.StatusSeeOther, "/dashboard?error=Content is required")
		return
	}

	post := &models.Post{
		UserID:   userID,
		Content:  content,
		ImageURL: imageURL,
	}

	if err := h.postRepo.Create(post); err != nil {
		c.Redirect(http.StatusSeeOther, "/dashboard?error=Failed to create post")
		return
	}

	c.Redirect(http.StatusSeeOther, "/dashboard?message=Post created successfully")
}

func (h *WebHandlers) UserProfile(c *gin.Context) {
	username := c.Param("username")
	
	user, err := h.userRepo.GetByUsername(username)
	if err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{"Error": "User not found"})
		return
	}

	posts, _ := h.postRepo.GetByUserID(user.ID, 20, 0)
	followerCount, _ := h.followRepo.GetFollowerCount(user.ID)
	followingCount, _ := h.followRepo.GetFollowingCount(user.ID)

	sessionID, _ := c.Cookie("session_id")
	currentUserID, authenticated := h.sessions[sessionID]
	isFollowing := false
	isOwnProfile := false

	if authenticated {
		isOwnProfile = currentUserID == user.ID
		if !isOwnProfile {
			isFollowing, _ = h.followRepo.IsFollowing(currentUserID, user.ID)
		}
	}

	data := gin.H{
		"User":           user,
		"Posts":          posts,
		"FollowerCount":  followerCount,
		"FollowingCount": followingCount,
		"IsFollowing":    isFollowing,
		"IsOwnProfile":   isOwnProfile,
		"Authenticated":  authenticated,
	}

	c.HTML(http.StatusOK, "profile.html", data)
}

func (h *WebHandlers) FollowUser(c *gin.Context) {
	sessionID, _ := c.Cookie("session_id")
	followerID, authenticated := h.sessions[sessionID]
	
	if !authenticated {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	username := c.Param("username")
	user, err := h.userRepo.GetByUsername(username)
	if err != nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	follow := &models.Follow{
		FollowerID:  followerID,
		FollowingID: user.ID,
	}

	h.followRepo.Create(follow)
	c.Redirect(http.StatusSeeOther, "/profile/"+username)
}

func (h *WebHandlers) UnfollowUser(c *gin.Context) {
	sessionID, _ := c.Cookie("session_id")
	followerID, authenticated := h.sessions[sessionID]
	
	if !authenticated {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	username := c.Param("username")
	user, err := h.userRepo.GetByUsername(username)
	if err != nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	h.followRepo.Delete(followerID, user.ID)
	c.Redirect(http.StatusSeeOther, "/profile/"+username)
}

func (h *WebHandlers) LikePost(c *gin.Context) {
	sessionID, _ := c.Cookie("session_id")
	_, authenticated := h.sessions[sessionID]
	
	if !authenticated {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
		return
	}

	_, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	// 簡単な実装のため、この機能は後で実装
	c.JSON(http.StatusOK, gin.H{"message": "Liked"})
}

func (h *WebHandlers) GetUserFromSession(sessionID string) (*models.User, bool) {
	userID, exists := h.sessions[sessionID]
	if !exists {
		return nil, false
	}
	
	user, err := h.userRepo.GetByID(userID)
	if err != nil {
		return nil, false
	}
	
	return user, true
}

func (h *WebHandlers) Logout(c *gin.Context) {
	sessionID, _ := c.Cookie("session_id")
	delete(h.sessions, sessionID)
	c.SetCookie("session_id", "", -1, "/", "", false, true)
	c.Redirect(http.StatusSeeOther, "/?message=Logged out successfully")
}

func (h *WebHandlers) generateSessionID() string {
	return fmt.Sprintf("%d_%d", time.Now().UnixNano(), len(h.sessions))
}

func (h *WebHandlers) getSimpleHashtags() ([]map[string]interface{}, error) {
	// Simple trending simulation
	return []map[string]interface{}{
		{"name": "golang", "count": 25},
		{"name": "programming", "count": 18},
		{"name": "tech", "count": 12},
		{"name": "coding", "count": 8},
		{"name": "opensource", "count": 6},
	}, nil
}