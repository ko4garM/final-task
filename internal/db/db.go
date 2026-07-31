package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

var db *sql.DB

const schema = `CREATE TABLE IF NOT EXISTS scheduler(
	id 		INTEGER 		PRIMARY KEY 	AUTOINCREMENT,
	date 	CHAR(8) 		NOT NULL 		DEFAULT "",
	title 	VARCHAR(100)	NOT NULL,
	comment TEXT,
	repeat 	VARCHAR(128)
);
CREATE INDEX IF NOT EXISTS idx_scheduler_date ON scheduler(date);
`

func Init(dbFile string) error {
	_, err := os.Stat(dbFile)
	install := os.IsNotExist(err)
	db, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return fmt.Errorf("error to open db: %w", err)
	}
	if install {
		if _, err := db.Exec(schema); err != nil {
			return fmt.Errorf("errof of creating schema: %w",
				err)
		}
	}
	return nil
}

func Close() error {
	if db != nil {
		return db.Close()
	}
	return nil
}
