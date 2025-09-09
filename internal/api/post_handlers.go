package api

import (
	"net/http"
	"strconv"

	"sns/internal/models"

	"github.com/gin-gonic/gin"
)

type PostHandlers struct {
	postRepo         *models.PostRepository
	commentRepo      *models.CommentRepository
	likeRepo         *models.LikeRepository
	hashtagRepo      *models.HashtagRepository
	notificationRepo *models.NotificationRepository
}

func NewPostHandlers(
	postRepo *models.PostRepository,
	commentRepo *models.CommentRepository,
	likeRepo *models.LikeRepository,
	hashtagRepo *models.HashtagRepository,
	notificationRepo *models.NotificationRepository,
) *PostHandlers {
	return &PostHandlers{
		postRepo:         postRepo,
		commentRepo:      commentRepo,
		likeRepo:         likeRepo,
		hashtagRepo:      hashtagRepo,
		notificationRepo: notificationRepo,
	}
}

func (h *PostHandlers) CreatePost(c *gin.Context) {
	userID, _ := c.Get("user_id")
	
	var req struct {
		Content  string `json:"content" binding:"required,min=1,max=500"`
		ImageURL string `json:"image_url"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	post := &models.Post{
		UserID:   userID.(int),
		Content:  req.Content,
		ImageURL: req.ImageURL,
	}

	if err := h.postRepo.Create(post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create post"})
		return
	}

	hashtags := h.hashtagRepo.ExtractHashtags(req.Content)
	for _, tag := range hashtags {
		hashtag, err := h.hashtagRepo.CreateOrUpdate(tag)
		if err == nil {
			h.hashtagRepo.LinkToPost(post.ID, hashtag.ID)
		}
	}

	c.JSON(http.StatusCreated, post)
}

func (h *PostHandlers) GetPost(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	post, err := h.postRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	}

	comments, _ := h.commentRepo.GetByPostID(id)
	
	c.JSON(http.StatusOK, gin.H{
		"post":     post,
		"comments": comments,
	})
}

func (h *PostHandlers) GetTimeline(c *gin.Context) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
		return
	}
	
	userID := userIDValue.(int)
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

	posts, err := h.postRepo.GetTimeline(userID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get timeline"})
		return
	}

	c.JSON(http.StatusOK, posts)
}

func (h *PostHandlers) DeletePost(c *gin.Context) {
	userID, _ := c.Get("user_id")
	
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	if err := h.postRepo.Delete(id, userID.(int)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete post"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Post deleted successfully"})
}

func (h *PostHandlers) LikePost(c *gin.Context) {
	userID, _ := c.Get("user_id")
	username, _ := c.Get("username")
	
	idStr := c.Param("id")
	postID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	post, err := h.postRepo.GetByID(postID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	}

	like := &models.Like{
		UserID: userID.(int),
		PostID: postID,
	}

	if err := h.likeRepo.Create(like); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Already liked"})
		return
	}

	if post.UserID != userID.(int) {
		notification := &models.Notification{
			UserID:  post.UserID,
			ActorID: userID.(int),
			Type:    models.NotificationLike,
			PostID:  &postID,
			Message: username.(string) + " liked your post",
		}
		h.notificationRepo.Create(notification)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Post liked successfully"})
}

func (h *PostHandlers) UnlikePost(c *gin.Context) {
	userID, _ := c.Get("user_id")
	
	idStr := c.Param("id")
	postID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	if err := h.likeRepo.Delete(userID.(int), postID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unlike post"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Post unliked successfully"})
}

func (h *PostHandlers) CreateComment(c *gin.Context) {
	userID, _ := c.Get("user_id")
	username, _ := c.Get("username")
	
	idStr := c.Param("id")
	postID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	var req struct {
		Content string `json:"content" binding:"required,min=1,max=200"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	post, err := h.postRepo.GetByID(postID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	}

	comment := &models.Comment{
		PostID:  postID,
		UserID:  userID.(int),
		Content: req.Content,
	}

	if err := h.commentRepo.Create(comment); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create comment"})
		return
	}

	if post.UserID != userID.(int) {
		notification := &models.Notification{
			UserID:    post.UserID,
			ActorID:   userID.(int),
			Type:      models.NotificationComment,
			PostID:    &postID,
			CommentID: &comment.ID,
			Message:   username.(string) + " commented on your post",
		}
		h.notificationRepo.Create(notification)
	}

	c.JSON(http.StatusCreated, comment)
}

func (h *PostHandlers) GetPostsByHashtag(c *gin.Context) {
	hashtag := c.Param("hashtag")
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

	posts, err := h.hashtagRepo.GetPostsByHashtag(hashtag, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get posts"})
		return
	}

	c.JSON(http.StatusOK, posts)
}

func (h *PostHandlers) GetTrendingHashtags(c *gin.Context) {
	limit := 10
	if l := c.Query("limit"); l != "" {
		if val, err := strconv.Atoi(l); err == nil && val > 0 && val <= 50 {
			limit = val
		}
	}

	hashtags, err := h.hashtagRepo.GetTrending(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get trending hashtags"})
		return
	}

	c.JSON(http.StatusOK, hashtags)
}