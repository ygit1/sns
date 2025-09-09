package api

import (
	"net/http"
	"strconv"

	"sns/internal/models"

	"github.com/gin-gonic/gin"
)

type NotificationHandlers struct {
	notificationRepo *models.NotificationRepository
}

func NewNotificationHandlers(notificationRepo *models.NotificationRepository) *NotificationHandlers {
	return &NotificationHandlers{
		notificationRepo: notificationRepo,
	}
}

func (h *NotificationHandlers) GetNotifications(c *gin.Context) {
	userID, _ := c.Get("user_id")
	
	limit := 50
	if l := c.Query("limit"); l != "" {
		if val, err := strconv.Atoi(l); err == nil && val > 0 && val <= 100 {
			limit = val
		}
	}

	notifications, err := h.notificationRepo.GetByUserID(userID.(int), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get notifications"})
		return
	}

	unreadCount, _ := h.notificationRepo.GetUnreadCount(userID.(int))

	c.JSON(http.StatusOK, gin.H{
		"notifications": notifications,
		"unread_count":  unreadCount,
	})
}

func (h *NotificationHandlers) MarkAsRead(c *gin.Context) {
	userID, _ := c.Get("user_id")
	
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid notification ID"})
		return
	}

	if err := h.notificationRepo.MarkAsRead(id, userID.(int)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark notification as read"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification marked as read"})
}

func (h *NotificationHandlers) MarkAllAsRead(c *gin.Context) {
	userID, _ := c.Get("user_id")
	
	if err := h.notificationRepo.MarkAllAsRead(userID.(int)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark notifications as read"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "All notifications marked as read"})
}