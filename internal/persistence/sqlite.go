package persistence

import (
	"database/sql"
	"embed"
	"encoding/json"
	"log"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3" // to register sqlite3 as driver
	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Sqlite struct {
	db          *sql.DB
	databaseUrl string
	cacheSize   int
}

// TODO: PRAGMA foreign_keys = ON;
// Also include clean up etc as well

func NewSqlite(dataBaseUrl string, cacheSize int) *Sqlite {
	dataBaseFilePath := strings.TrimPrefix(dataBaseUrl, "sqlite://")
	db, err := sql.Open("sqlite3", dataBaseFilePath)
	if err != nil {
		log.Fatalf("Failed to open database (%s): %v", dataBaseUrl, err)
	}

	goose.SetBaseFS(migrations)
	if err := goose.SetDialect("sqlite3"); err != nil {
		log.Fatal(err)
	}
	if err := goose.Up(db, "migrations"); err != nil {
		log.Fatal(err)
	}

	sqlite := &Sqlite{
		db:          db,
		databaseUrl: dataBaseUrl,
		cacheSize:   cacheSize,
	}
	return sqlite
}

func (sql *Sqlite) Create(feed InternalFeed) error {
	tx, beginErr := sql.db.Begin()
	if beginErr != nil {
		return beginErr
	}
	defer tx.Rollback() // harmless after Commit()

	log.Printf("Creating Feed %s, %v, %v", feed.Id, time.Now(), false)

	_, execErr := tx.Exec(`
		INSERT INTO feeds (feed_id, last_update, is_updating)
		VALUES (?, ?, ?)
		ON CONFLICT (feed_id) DO NOTHING;
		`, feed.Id, time.Now(), false,
	)
	if execErr != nil {
		return execErr
	}

	commitErr := tx.Commit()
	if commitErr != nil {
		return commitErr
	}
	return nil
}

func (sql *Sqlite) Delete(feed InternalFeed) error {
	tx, beginErr := sql.db.Begin()
	if beginErr != nil {
		return beginErr
	}
	defer tx.Rollback() // harmless after Commit()

	_, execErr := tx.Exec("DELETE FROM feeds WHERE feed_id = ?;", feed.Id)
	if execErr != nil {
		return execErr
	}

	commitErr := tx.Commit()
	if commitErr != nil {
		return commitErr
	}

	return nil
}

func (sql *Sqlite) Persist(post InternalPost) error {
	tx, beginErr := sql.db.Begin()
	if beginErr != nil {
		return beginErr
	}
	defer tx.Rollback() // harmless after Commit()

	log.Printf("Persisting: %v", post)

	marshaledData, marshalErr := json.Marshal(post.Data)
	if marshalErr != nil {
		return marshalErr
	}

	_, execErr := tx.Exec(`
		INSERT INTO posts (post_id, feed_id, created_at, data)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(post_id, feed_id) DO UPDATE SET
			created_at = excluded.created_at,
			data       = excluded.data;
		`, post.Id, post.FeedId, post.CreatedAt, marshaledData,
	)
	if execErr != nil {
		return execErr
	}

	commitErr := tx.Commit()
	if commitErr != nil {
		return commitErr
	}
	return nil
}

func (sql *Sqlite) GetLatestPosts(feedId string, limit int) ([]InternalPost, error) {
	tx, beginErr := sql.db.Begin()
	if beginErr != nil {
		return nil, beginErr
	}
	defer tx.Rollback() // harmless after Commit()

	_, execErr := tx.Exec(`
			SELECT id, post_id, feed_id, created_at, data
			FROM posts
			WHERE feed_id = ?
			ORDER BY created_at DESC, id DESC
			LIMIT ?
		`, feedId, limit,
	)
	if execErr != nil {
		return nil, execErr
	}

	commitErr := tx.Commit()
	if commitErr != nil {
		return nil, commitErr
	}
	return nil, nil
}

func (sql *Sqlite) Close() {
	sql.db.Close()
}
