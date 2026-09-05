package persistence

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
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

func NewSqlite(dataBaseUrl string, cacheSize int, ctx context.Context) Persistence {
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
	sqlite.startOptimizer(ctx)
	return sqlite
}

func (sql *sqlite) startOptimizer(ctx context.Context) {
	_, optErr := sql.db.Exec("PRAGMA optimize=0x10002")
	if optErr != nil {
		log.Printf("Failed to run PRAGMA optimize=0x10002: %v", optErr)
	}

	_, fkErr := sql.db.Exec("PRAGMA foreign_keys = ON")
	if fkErr != nil {
		log.Printf("Failed to activate foreign keys: %v", fkErr)
	}

	ticker := time.NewTicker(4 * time.Hour)
	go func() {
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				if _, err := sql.db.Exec("PRAGMA optimize"); err != nil {
					log.Printf("sqlite PRAGMA optimize failed: %v", err)
				}
				if _, err := sql.db.Exec("VACUUM;"); err != nil {
					log.Printf("sqlite VACCUM failed: %v", err)
				}
			case <-ctx.Done():
				return
			}
		}
	}()
}

func (sql *sqlite) Create(feed DatabaseFeed) error {
	tx, beginErr := sql.db.Begin()
	if beginErr != nil {
		return beginErr
	}
	defer tx.Rollback() // harmless after Commit()

	_, execErr := tx.Exec(`
		INSERT INTO feeds (feed_id, title, last_update, is_updating)
		VALUES (?, ?, ?, ?)
		ON CONFLICT (feed_id) DO NOTHING;
		`, feed.Id, feed.Title, time.Now(), false,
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

// TODO: Is this method needed?
func (sql *sqlite) Delete(feed DatabaseFeed) error {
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

func (sql *sqlite) DeleteStaleFeeds(sourceKey string, activeFeedIds []string) error {
	log.Printf("Deleting stale feeds for %v...", sourceKey)
	tx, beginErr := sql.db.Begin()
	if beginErr != nil {
		return beginErr
	}
	defer tx.Rollback() // harmless after Commit()

	// TODO: Print the deleted feeds
	query := "DELETE FROM feeds WHERE feed_id LIKE ?"
	args := []any{sourceKey + ":%"}

	if len(activeFeedIds) > 0 {
		placeholders := strings.TrimRight(strings.Repeat("?,", len(activeFeedIds)), ",")
		query = query + " AND feed_id NOT IN (" + placeholders + ")"
		for _, id := range activeFeedIds {
			args = append(args, id)
		}
	}

	_, execErr := tx.Exec(query+";", args[:]...)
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

	marshaledData, marshalErr := json.Marshal(post.Data)
	if marshalErr != nil {
		return marshalErr
	}

	_, execErr := tx.Exec(`
		INSERT INTO posts (post_id, feed_id, created_at, data)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(post_id, feed_id) DO UPDATE SET
			data = excluded.data;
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

func (sql *sqlite) GetFeed(feedId string) (*DatabaseFeed, error) {
	tx, beginErr := sql.db.Begin()
	if beginErr != nil {
		return nil, beginErr
	}
	defer tx.Rollback() // harmless after Commit()

	rows, queryErr := tx.Query(`
			SELECT id, feed_id, title, last_update, is_updating
			FROM feeds
			WHERE feed_id = ?
			LIMIT 1
		`, feedId,
	)
	if queryErr != nil {
		return nil, queryErr
	}
	defer rows.Close()
	var feed *DatabaseFeed
	if rows.Next() {
		var scannedId string
		var scannedFeedId string
		var scannedTitle string
		var scannedLastUpdate time.Time
		var scannedIsUpdating bool
		scanErr := rows.Scan(&scannedId, &scannedFeedId, &scannedTitle, &scannedLastUpdate, &scannedIsUpdating)
		if scanErr != nil {
			log.Printf("Failed to parse a row in DB for feed %v", feedId)
		}
		// TODO: This currently sets the scannedFeedId as title, which is wrong
		feed = NewDatabaseFeed(scannedFeedId, scannedTitle, scannedLastUpdate)
	} else {
		return nil, errors.New("No feed matched feed_id " + feedId)
	}

	commitErr := tx.Commit()
	if commitErr != nil {
		return nil, commitErr
	}
	return feed, nil
}

func (sql *sqlite) GetPosts(feedId string) ([]DatabasePost, error) {
	tx, beginErr := sql.db.Begin()
	if beginErr != nil {
		return nil, beginErr
	}
	defer tx.Rollback() // harmless after Commit()

	limit := 200 // TODO: Base the limit on the configured cache size
	rows, queryErr := tx.Query(`
			SELECT id, post_id, feed_id, created_at, data
			FROM posts
			WHERE feed_id = ?
			ORDER BY created_at DESC, id DESC
			LIMIT ?
		`, feedId, limit,
	)
	if queryErr != nil {
		return nil, queryErr
	}
	defer rows.Close()
	posts := make([]DatabasePost, 0, limit)
	for rows.Next() {
		itErr := rows.Err()
		if itErr != nil {
			log.Printf("Encountered an error when iterating of SQL rows for feed %v: %v", feedId, itErr)
			return posts, itErr
		}
		var scannedId string
		var scannedPostId string
		var scannedFeedId string
		var scannedCreatedAt time.Time
		var scannedData []byte
		scanErr := rows.Scan(&scannedId, &scannedPostId, &scannedFeedId, &scannedCreatedAt, &scannedData)
		if scanErr != nil {
			log.Printf("Failed to parse a row in DB for feed %v: %v", feedId, scanErr)
			continue
		}
		unmarshalledPostData := make(map[string]string)
		unmarshalErr := json.Unmarshal(scannedData, &unmarshalledPostData)
		if unmarshalErr != nil {
			log.Printf("Failed to unmarshal data of post %v, skipping...", scannedId)
			continue
		}
		post := NewDatabasePost(scannedPostId, scannedFeedId, scannedCreatedAt, unmarshalledPostData)
		posts = append(posts, *post)
	}

	commitErr := tx.Commit()
	if commitErr != nil {
		return nil, commitErr
	}
	return posts, nil
}

func (sql *sqlite) Close() {
	sql.db.Close()
}
