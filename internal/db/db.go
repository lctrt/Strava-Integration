package db

import (
	"database/sql"
	"io/ioutil"
	"path/filepath"

	_ "github.com/lib/pq"
)

func Connect(databaseURL string) (*sql.DB, error) {
	return sql.Open("postgres", databaseURL)
}

func Migrate(db *sql.DB) error {
	schema, err := ioutil.ReadFile(filepath.Join("internal", "db", "schema.sql"))
	if err != nil {
		return err
	}
	_, err = db.Exec(string(schema))
	return err
}
