package persistance

type Sqlite struct {
	databaseUrl string
	cacheSize   int
}

func NewSqlite(dataBaseUrl string, cacheSize int) *Sqlite {
	return &Sqlite{
		databaseUrl: dataBaseUrl,
		cacheSize:   cacheSize,
	}
}

func (sql Sqlite) persist() {
	// TODO: ...
}
