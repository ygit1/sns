package models

import (
	"database/sql"
	"time"
)

type NotificationType string

const (
	NotificationFollow  NotificationType = "follow"
	NotificationLike    NotificationType = "like"
	NotificationComment NotificationType = "comment"
	NotificationMention NotificationType = "mention"
)

type Notification struct {
	ID         int              `json:"id"`
	UserID     int              `json:"user_id"`
	ActorID    int              `json:"actor_id"`
	ActorName  string           `json:"actor_name"`
	Type       NotificationType `json:"type"`
	PostID     *int             `json:"post_id,omitempty"`
	CommentID  *int             `json:"comment_id,omitempty"`
	Message    string           `json:"message"`
	IsRead     bool             `json:"is_read"`
	CreatedAt  time.Time        `json:"created_at"`
}

type NotificationRepository struct {
	db *sql.DB
}

func NewNotificationRepository(db *sql.DB) *NotificationRepository {
	return &NotificationRepository{db: db}
}

func (r *NotificationRepository) Create(notification *Notification) error {
	query := `
		INSERT INTO notifications (user_id, actor_id, type, post_id, comment_id, message, is_read, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	
	now := time.Now()
	result, err := r.db.Exec(query, 
		notification.UserID, notification.ActorID, notification.Type,
		notification.PostID, notification.CommentID, notification.Message,
		false, now,
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	notification.ID = int(id)
	notification.CreatedAt = now
	notification.IsRead = false
	return nil
}

func (r *NotificationRepository) GetByUserID(userID int, limit int) ([]*Notification, error) {
	query := `
		SELECT n.id, n.user_id, n.actor_id, u.username, n.type, n.post_id, 
		       n.comment_id, n.message, n.is_read, n.created_at
		FROM notifications n
		LEFT JOIN users u ON n.actor_id = u.id
		WHERE n.user_id = ?
		ORDER BY n.created_at DESC
		LIMIT ?
	`
	
	rows, err := r.db.Query(query, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notifications []*Notification
	for rows.Next() {
		n := &Notification{}
		err := rows.Scan(
			&n.ID, &n.UserID, &n.ActorID, &n.ActorName, &n.Type,
			&n.PostID, &n.CommentID, &n.Message, &n.IsRead, &n.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		notifications = append(notifications, n)
	}

	return notifications, nil
}

func (r *NotificationRepository) MarkAsRead(id, userID int) error {
	query := `UPDATE notifications SET is_read = 1 WHERE id = ? AND user_id = ?`
	_, err := r.db.Exec(query, id, userID)
	return err
}

func (r *NotificationRepository) MarkAllAsRead(userID int) error {
	query := `UPDATE notifications SET is_read = 1 WHERE user_id = ?`
	_, err := r.db.Exec(query, userID)
	return err
}

func (r *NotificationRepository) GetUnreadCount(userID int) (int, error) {
	query := `SELECT COUNT(*) FROM notifications WHERE user_id = ? AND is_read = 0`
	
	var count int
	err := r.db.QueryRow(query, userID).Scan(&count)
	return count, err
}

const CreateNotificationsTable = `
CREATE TABLE IF NOT EXISTS notifications (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	actor_id INTEGER NOT NULL,
	type TEXT NOT NULL,
	post_id INTEGER,
	comment_id INTEGER,
	message TEXT NOT NULL,
	is_read BOOLEAN DEFAULT 0,
	created_at DATETIME NOT NULL,
	FOREIGN KEY (user_id) REFERENCES users (id),
	FOREIGN KEY (actor_id) REFERENCES users (id),
	FOREIGN KEY (post_id) REFERENCES posts (id) ON DELETE CASCADE,
	FOREIGN KEY (comment_id) REFERENCES comments (id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_notifications_user_id ON notifications(user_id);
CREATE INDEX IF NOT EXISTS idx_notifications_is_read ON notifications(is_read);
`