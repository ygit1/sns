package database

import (
	"database/sql"
	"sns/internal/models"

	_ "github.com/mattn/go-sqlite3"
)

func Connect(databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", databaseURL)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}

func Migrate(db *sql.DB) error {
	queries := []string{
		models.CreateUsersTable,
		models.CreatePostsTable,
		models.CreateLikesTable,
		models.CreateCommentsTable,
		models.CreateNotificationsTable,
		models.CreateHashtagsTable,
		models.CreatePostHashtagsTable,
		`CREATE TABLE IF NOT EXISTS follows (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			follower_id INTEGER NOT NULL,
			following_id INTEGER NOT NULL,
			created_at DATETIME NOT NULL,
			FOREIGN KEY (follower_id) REFERENCES users (id),
			FOREIGN KEY (following_id) REFERENCES users (id),
			UNIQUE(follower_id, following_id)
		);`,
	}

	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return err
		}
	}

	return nil
}