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

// TODO: Add tests

//go:embed migrations/*.sql
var migrations embed.FS

type sqlite struct {
	db          *sql.DB
	databaseUrl string
	cacheSize   int
}

func NewSqlite(dataBaseUrl string, cacheSize int) Persistence {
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

	sqlite := &sqlite{
		db:          db,
		databaseUrl: dataBaseUrl,
		cacheSize:   cacheSize,
	}
	return sqlite
}

func (sql *sqlite) Create(feed InternalFeed) error {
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

func (sql *sqlite) Delete(feed InternalFeed) error {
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

func (sql *sqlite) Persist(post DatabasePost) error {
	tx, beginErr := sql.db.Begin()
	if beginErr != nil {
		return beginErr
	}
	defer tx.Rollback() // harmless after Commit()

	//log.Printf("Persisting: %v", post)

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

func (sql *sqlite) GetFeed(feedId string) (*InternalFeed, error) {
	tx, beginErr := sql.db.Begin()
	if beginErr != nil {
		return nil, beginErr
	}
	defer tx.Rollback() // harmless after Commit()

	// TODO: Need to actually do something with the result
	_, execErr := tx.Exec(`
			SELECT id, feed_id, last_update, is_updating
			FROM feeds
			WHERE feed_id = ?
			LIMIT 1
		`, feedId,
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

func (sql *sqlite) GetPosts(feedId string) ([]DatabasePost, error) {
	tx, beginErr := sql.db.Begin()
	if beginErr != nil {
		return nil, beginErr
	}
	defer tx.Rollback() // harmless after Commit()

	// TODO: Need to parse the result into internalPost
	_, execErr := tx.Exec(`
			SELECT id, post_id, feed_id, created_at, data
			FROM posts
			WHERE feed_id = ?
			ORDER BY created_at DESC, id DESC
			LIMIT ?
		`, feedId, 200, // TODO: Base the limit on the configured cache size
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

func (sql *sqlite) Close() {
	sql.db.Close()
}
