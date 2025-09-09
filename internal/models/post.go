package models

import (
	"database/sql"
	"time"
)

type Post struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Username  string    `json:"username"`
	Content   string    `json:"content"`
	ImageURL  string    `json:"image_url"`
	LikeCount int       `json:"like_count"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type PostRepository struct {
	db *sql.DB
}

func NewPostRepository(db *sql.DB) *PostRepository {
	return &PostRepository{db: db}
}

func (r *PostRepository) Create(post *Post) error {
	query := `
		INSERT INTO posts (user_id, content, image_url, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
	`
	
	now := time.Now()
	result, err := r.db.Exec(query, post.UserID, post.Content, post.ImageURL, now, now)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	post.ID = int(id)
	post.CreatedAt = now
	post.UpdatedAt = now
	return nil
}

func (r *PostRepository) GetByID(id int) (*Post, error) {
	query := `
		SELECT p.id, p.user_id, u.username, p.content, p.image_url, p.created_at, p.updated_at,
			   COUNT(l.id) as like_count
		FROM posts p
		LEFT JOIN users u ON p.user_id = u.id
		LEFT JOIN likes l ON p.id = l.post_id
		WHERE p.id = ?
		GROUP BY p.id
	`
	
	post := &Post{}
	err := r.db.QueryRow(query, id).Scan(
		&post.ID, &post.UserID, &post.Username, &post.Content,
		&post.ImageURL, &post.CreatedAt, &post.UpdatedAt, &post.LikeCount,
	)
	
	if err != nil {
		return nil, err
	}
	
	return post, nil
}

func (r *PostRepository) GetByUserID(userID int, limit int, offset int) ([]*Post, error) {
	query := `
		SELECT p.id, p.user_id, u.username, p.content, p.image_url, p.created_at, p.updated_at,
			   COUNT(l.id) as like_count
		FROM posts p
		LEFT JOIN users u ON p.user_id = u.id
		LEFT JOIN likes l ON p.id = l.post_id
		WHERE p.user_id = ?
		GROUP BY p.id
		ORDER BY p.created_at DESC
		LIMIT ? OFFSET ?
	`
	
	rows, err := r.db.Query(query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*Post
	for rows.Next() {
		post := &Post{}
		err := rows.Scan(
			&post.ID, &post.UserID, &post.Username, &post.Content,
			&post.ImageURL, &post.CreatedAt, &post.UpdatedAt, &post.LikeCount,
		)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}

	return posts, nil
}

func (r *PostRepository) GetTimeline(userID int, limit int, offset int) ([]*Post, error) {
	query := `
		SELECT p.id, p.user_id, u.username, p.content, p.image_url, p.created_at, p.updated_at,
			   COUNT(l.id) as like_count
		FROM posts p
		LEFT JOIN users u ON p.user_id = u.id
		LEFT JOIN likes l ON p.id = l.post_id
		LEFT JOIN follows f ON p.user_id = f.following_id
		WHERE f.follower_id = ? OR p.user_id = ?
		GROUP BY p.id
		ORDER BY p.created_at DESC
		LIMIT ? OFFSET ?
	`
	
	rows, err := r.db.Query(query, userID, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*Post
	for rows.Next() {
		post := &Post{}
		err := rows.Scan(
			&post.ID, &post.UserID, &post.Username, &post.Content,
			&post.ImageURL, &post.CreatedAt, &post.UpdatedAt, &post.LikeCount,
		)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}

	return posts, nil
}

func (r *PostRepository) Update(post *Post) error {
	query := `
		UPDATE posts SET content = ?, image_url = ?, updated_at = ?
		WHERE id = ? AND user_id = ?
	`
	
	post.UpdatedAt = time.Now()
	_, err := r.db.Exec(query, post.Content, post.ImageURL, post.UpdatedAt, post.ID, post.UserID)
	return err
}

func (r *PostRepository) Delete(id, userID int) error {
	query := `DELETE FROM posts WHERE id = ? AND user_id = ?`
	_, err := r.db.Exec(query, id, userID)
	return err
}

func (r *PostRepository) GetAllPosts(limit int, offset int) ([]*Post, error) {
	query := `
		SELECT p.id, p.user_id, u.username, p.content, p.image_url, p.created_at, p.updated_at,
			   COUNT(l.id) as like_count
		FROM posts p
		LEFT JOIN users u ON p.user_id = u.id
		LEFT JOIN likes l ON p.id = l.post_id
		GROUP BY p.id
		ORDER BY p.created_at DESC
		LIMIT ? OFFSET ?
	`
	
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*Post
	for rows.Next() {
		post := &Post{}
		err := rows.Scan(
			&post.ID, &post.UserID, &post.Username, &post.Content,
			&post.ImageURL, &post.CreatedAt, &post.UpdatedAt, &post.LikeCount,
		)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}

	return posts, nil
}

func (r *PostRepository) Search(query string, limit int, offset int) ([]*Post, error) {
	searchQuery := `
		SELECT p.id, p.user_id, u.username, p.content, p.image_url, p.created_at, p.updated_at,
			   COUNT(l.id) as like_count
		FROM posts p
		LEFT JOIN users u ON p.user_id = u.id
		LEFT JOIN likes l ON p.id = l.post_id
		WHERE p.content LIKE ?
		GROUP BY p.id
		ORDER BY p.created_at DESC
		LIMIT ? OFFSET ?
	`
	
	searchPattern := "%" + query + "%"
	rows, err := r.db.Query(searchQuery, searchPattern, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*Post
	for rows.Next() {
		post := &Post{}
		err := rows.Scan(
			&post.ID, &post.UserID, &post.Username, &post.Content,
			&post.ImageURL, &post.CreatedAt, &post.UpdatedAt, &post.LikeCount,
		)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}

	return posts, nil
}

const CreatePostsTable = `
CREATE TABLE IF NOT EXISTS posts (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	content TEXT NOT NULL,
	image_url TEXT DEFAULT '',
	created_at DATETIME NOT NULL,
	updated_at DATETIME NOT NULL,
	FOREIGN KEY (user_id) REFERENCES users (id)
);
`