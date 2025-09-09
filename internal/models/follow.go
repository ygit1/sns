package models

import (
	"database/sql"
	"time"
)

type Follow struct {
	ID          int       `json:"id"`
	FollowerID  int       `json:"follower_id"`
	FollowingID int       `json:"following_id"`
	CreatedAt   time.Time `json:"created_at"`
}

type FollowRepository struct {
	db *sql.DB
}

func NewFollowRepository(db *sql.DB) *FollowRepository {
	return &FollowRepository{db: db}
}

func (r *FollowRepository) Create(follow *Follow) error {
	query := `
		INSERT INTO follows (follower_id, following_id, created_at)
		VALUES (?, ?, ?)
	`
	
	now := time.Now()
	result, err := r.db.Exec(query, follow.FollowerID, follow.FollowingID, now)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	follow.ID = int(id)
	follow.CreatedAt = now
	return nil
}

func (r *FollowRepository) Delete(followerID, followingID int) error {
	query := `DELETE FROM follows WHERE follower_id = ? AND following_id = ?`
	_, err := r.db.Exec(query, followerID, followingID)
	return err
}

func (r *FollowRepository) IsFollowing(followerID, followingID int) (bool, error) {
	query := `SELECT COUNT(*) FROM follows WHERE follower_id = ? AND following_id = ?`
	
	var count int
	err := r.db.QueryRow(query, followerID, followingID).Scan(&count)
	if err != nil {
		return false, err
	}
	
	return count > 0, nil
}

func (r *FollowRepository) GetFollowers(userID int) ([]*User, error) {
	query := `
		SELECT u.id, u.username, u.email, u.bio, u.avatar_url, u.created_at, u.updated_at
		FROM users u
		JOIN follows f ON u.id = f.follower_id
		WHERE f.following_id = ?
		ORDER BY f.created_at DESC
	`
	
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		user := &User{}
		err := rows.Scan(
			&user.ID, &user.Username, &user.Email, &user.Bio,
			&user.AvatarURL, &user.CreatedAt, &user.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

func (r *FollowRepository) GetFollowing(userID int) ([]*User, error) {
	query := `
		SELECT u.id, u.username, u.email, u.bio, u.avatar_url, u.created_at, u.updated_at
		FROM users u
		JOIN follows f ON u.id = f.following_id
		WHERE f.follower_id = ?
		ORDER BY f.created_at DESC
	`
	
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		user := &User{}
		err := rows.Scan(
			&user.ID, &user.Username, &user.Email, &user.Bio,
			&user.AvatarURL, &user.CreatedAt, &user.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

func (r *FollowRepository) GetFollowerCount(userID int) (int, error) {
	query := `SELECT COUNT(*) FROM follows WHERE following_id = ?`
	
	var count int
	err := r.db.QueryRow(query, userID).Scan(&count)
	return count, err
}

func (r *FollowRepository) GetFollowingCount(userID int) (int, error) {
	query := `SELECT COUNT(*) FROM follows WHERE follower_id = ?`
	
	var count int
	err := r.db.QueryRow(query, userID).Scan(&count)
	return count, err
}