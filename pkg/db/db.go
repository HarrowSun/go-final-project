package db

import (
	"database/sql"
	"os"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE scheduler (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	date CHAR(8) NOT NULL DEFAULT "",
	title VARCHAR(255) NOT NULL,
	comment TEXT,
	repeat VARCHAR(128)
);
CREATE INDEX idx_scheduler_date ON scheduler(date);
`

var db *sql.DB

// Открывает БД по пути, при необходимости создаёт таблицу.
func Init(dbFile string) error {
	_, err := os.Stat(dbFile)
	install := err != nil

	db, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}

	if install {
		if _, err := db.Exec(schema); err != nil {
			db.Close()
			return err
		}
	}

	return nil
}

