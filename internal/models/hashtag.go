package models

import (
	"database/sql"
	"regexp"
	"strings"
	"time"
)

type Hashtag struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Count     int       `json:"count"`
	CreatedAt time.Time `json:"created_at"`
}

type PostHashtag struct {
	ID        int `json:"id"`
	PostID    int `json:"post_id"`
	HashtagID int `json:"hashtag_id"`
}

type HashtagRepository struct {
	db *sql.DB
}

func NewHashtagRepository(db *sql.DB) *HashtagRepository {
	return &HashtagRepository{db: db}
}

func (r *HashtagRepository) ExtractHashtags(content string) []string {
	re := regexp.MustCompile(`#[\p{L}\p{N}_]+`)
	matches := re.FindAllString(content, -1)
	
	uniqueTags := make(map[string]bool)
	var tags []string
	
	for _, match := range matches {
		tag := strings.ToLower(strings.TrimPrefix(match, "#"))
		if !uniqueTags[tag] {
			uniqueTags[tag] = true
			tags = append(tags, tag)
		}
	}
	
	return tags
}

func (r *HashtagRepository) CreateOrUpdate(name string) (*Hashtag, error) {
	var hashtag Hashtag
	
	query := `SELECT id, name, count, created_at FROM hashtags WHERE name = ?`
	err := r.db.QueryRow(query, name).Scan(&hashtag.ID, &hashtag.Name, &hashtag.Count, &hashtag.CreatedAt)
	
	if err == sql.ErrNoRows {
		insertQuery := `INSERT INTO hashtags (name, count, created_at) VALUES (?, 1, ?)`
		now := time.Now()
		result, err := r.db.Exec(insertQuery, name, now)
		if err != nil {
			return nil, err
		}
		
		id, err := result.LastInsertId()
		if err != nil {
			return nil, err
		}
		
		hashtag.ID = int(id)
		hashtag.Name = name
		hashtag.Count = 1
		hashtag.CreatedAt = now
	} else if err != nil {
		return nil, err
	} else {
		updateQuery := `UPDATE hashtags SET count = count + 1 WHERE id = ?`
		_, err = r.db.Exec(updateQuery, hashtag.ID)
		if err != nil {
			return nil, err
		}
		hashtag.Count++
	}
	
	return &hashtag, nil
}

func (r *HashtagRepository) LinkToPost(postID int, hashtagID int) error {
	query := `INSERT INTO post_hashtags (post_id, hashtag_id) VALUES (?, ?)`
	_, err := r.db.Exec(query, postID, hashtagID)
	return err
}

func (r *HashtagRepository) GetTrending(limit int) ([]*Hashtag, error) {
	query := `
		SELECT id, name, count, created_at
		FROM hashtags
		ORDER BY count DESC, created_at DESC
		LIMIT ?
	`
	
	rows, err := r.db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hashtags []*Hashtag
	for rows.Next() {
		h := &Hashtag{}
		err := rows.Scan(&h.ID, &h.Name, &h.Count, &h.CreatedAt)
		if err != nil {
			return nil, err
		}
		hashtags = append(hashtags, h)
	}

	return hashtags, nil
}

func (r *HashtagRepository) GetPostsByHashtag(hashtag string, limit int, offset int) ([]*Post, error) {
	query := `
		SELECT p.id, p.user_id, u.username, p.content, p.image_url, p.created_at, p.updated_at,
		       COUNT(DISTINCT l.id) as like_count
		FROM posts p
		JOIN post_hashtags ph ON p.id = ph.post_id
		JOIN hashtags h ON ph.hashtag_id = h.id
		LEFT JOIN users u ON p.user_id = u.id
		LEFT JOIN likes l ON p.id = l.post_id
		WHERE h.name = ?
		GROUP BY p.id
		ORDER BY p.created_at DESC
		LIMIT ? OFFSET ?
	`
	
	rows, err := r.db.Query(query, hashtag, limit, offset)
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

const CreateHashtagsTable = `
CREATE TABLE IF NOT EXISTS hashtags (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT UNIQUE NOT NULL,
	count INTEGER DEFAULT 1,
	created_at DATETIME NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_hashtags_name ON hashtags(name);
CREATE INDEX IF NOT EXISTS idx_hashtags_count ON hashtags(count);
`

const CreatePostHashtagsTable = `
CREATE TABLE IF NOT EXISTS post_hashtags (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	post_id INTEGER NOT NULL,
	hashtag_id INTEGER NOT NULL,
	FOREIGN KEY (post_id) REFERENCES posts (id) ON DELETE CASCADE,
	FOREIGN KEY (hashtag_id) REFERENCES hashtags (id),
	UNIQUE(post_id, hashtag_id)
);

CREATE INDEX IF NOT EXISTS idx_post_hashtags_post_id ON post_hashtags(post_id);
CREATE INDEX IF NOT EXISTS idx_post_hashtags_hashtag_id ON post_hashtags(hashtag_id);
`