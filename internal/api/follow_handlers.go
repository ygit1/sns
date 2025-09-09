package api

import (
	"net/http"
	"strconv"

	"sns/internal/models"

	"github.com/gin-gonic/gin"
)

type FollowHandlers struct {
	followRepo       *models.FollowRepository
	notificationRepo *models.NotificationRepository
}

func NewFollowHandlers(followRepo *models.FollowRepository, notificationRepo *models.NotificationRepository) *FollowHandlers {
	return &FollowHandlers{
		followRepo:       followRepo,
		notificationRepo: notificationRepo,
	}
}

func (h *FollowHandlers) Follow(c *gin.Context) {
	followerID, _ := c.Get("user_id")
	followerName, _ := c.Get("username")
	
	idStr := c.Param("id")
	followingID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	if followerID.(int) == followingID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot follow yourself"})
		return
	}

	isFollowing, _ := h.followRepo.IsFollowing(followerID.(int), followingID)
	if isFollowing {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Already following"})
		return
	}

	follow := &models.Follow{
		FollowerID:  followerID.(int),
		FollowingID: followingID,
	}

	if err := h.followRepo.Create(follow); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to follow user"})
		return
	}

	notification := &models.Notification{
		UserID:  followingID,
		ActorID: followerID.(int),
		Type:    models.NotificationFollow,
		Message: followerName.(string) + " started following you",
	}
	h.notificationRepo.Create(notification)

	c.JSON(http.StatusOK, gin.H{"message": "Successfully followed user"})
}

func (h *FollowHandlers) Unfollow(c *gin.Context) {
	followerID, _ := c.Get("user_id")
	
	idStr := c.Param("id")
	followingID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	if err := h.followRepo.Delete(followerID.(int), followingID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unfollow user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Successfully unfollowed user"})
}

func (h *FollowHandlers) GetFollowers(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	followers, err := h.followRepo.GetFollowers(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get followers"})
		return
	}

	count, _ := h.followRepo.GetFollowerCount(userID)

	c.JSON(http.StatusOK, gin.H{
		"followers": followers,
		"count":     count,
	})
}

func (h *FollowHandlers) GetFollowing(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	following, err := h.followRepo.GetFollowing(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get following"})
		return
	}

	count, _ := h.followRepo.GetFollowingCount(userID)

	c.JSON(http.StatusOK, gin.H{
		"following": following,
		"count":     count,
	})
}