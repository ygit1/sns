package api

import (
	"net/http"
	"strconv"

	"sns/internal/models"

	"github.com/gin-gonic/gin"
)

type SearchHandlers struct {
	userRepo *models.UserRepository
	postRepo *models.PostRepository
}

func NewSearchHandlers(userRepo *models.UserRepository, postRepo *models.PostRepository) *SearchHandlers {
	return &SearchHandlers{
		userRepo: userRepo,
		postRepo: postRepo,
	}
}

func (h *SearchHandlers) SearchUsers(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Search query required"})
		return
	}

	limit := 20
	if l := c.Query("limit"); l != "" {
		if val, err := strconv.Atoi(l); err == nil && val > 0 && val <= 100 {
			limit = val
		}
	}

	users, err := h.userRepo.Search(query, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to search users"})
		return
	}

	c.JSON(http.StatusOK, users)
}

func (h *SearchHandlers) SearchPosts(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Search query required"})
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

	posts, err := h.postRepo.Search(query, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to search posts"})
		return
	}

	c.JSON(http.StatusOK, posts)
}

func (h *SearchHandlers) GlobalSearch(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Search query required"})
		return
	}

	limit := 10
	if l := c.Query("limit"); l != "" {
		if val, err := strconv.Atoi(l); err == nil && val > 0 && val <= 50 {
			limit = val
		}
	}

	users, _ := h.userRepo.Search(query, limit)
	posts, _ := h.postRepo.Search(query, limit, 0)

	c.JSON(http.StatusOK, gin.H{
		"users": users,
		"posts": posts,
	})
}