package sqlite

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
	"github.com/sideDesert/go-hex/internal/config"
)

type SQLiteDB struct {
	DB *sql.DB
}

func NewSQLiteDB(cfg *config.Config) (*SQLiteDB, error) {
	path := cfg.Database.DSN
	if cfg.Database.Database != config.DB_SQLITE {
		return nil, fmt.Errorf("Config.database is not setup as sqlite. Please make sure the driver and name for compatible with sqlite")
	}
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}

	return &SQLiteDB{DB: db}, nil
}

func (s *SQLiteDB) Close() {
	s.DB.Close()
}
