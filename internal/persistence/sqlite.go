package persistence

import (
	"database/sql"
	"embed"
	"log"
	"strings"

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

func (sql *Sqlite) Create(feed Feed) {
	// TODO: ...
}

func (sql *Sqlite) Delete(feed Feed) {
	// TODO: ...
}

func (sql *Sqlite) Persist(post Post) {
	// TODO: ...
}

func (sql *Sqlite) GetLatestPosts(feedId string, limit int) []Post {
	// TODO: ...
	return nil
}

func (sql *Sqlite) Close() {
	sql.db.Close()
}
