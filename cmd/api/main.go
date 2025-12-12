package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

const (
	apiUsername = "anuar"
	apiPassword = "SmartRoom2025!"
)

type application struct {
	logger *log.Logger
	db     *sql.DB
}

func main() {
	logger := log.New(os.Stdout, "smartroom-api ", log.Ldate|log.Ltime|log.Lshortfile)

	db, err := openDB("./production.db")
	if err != nil {
		logger.Fatalf("error opening database: %v", err)
	}
	defer db.Close()

	app := &application{
		logger: logger,
		db:     db,
	}

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      app.routes(),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	logger.Printf("starting SmartRoom API on %s", srv.Addr)

	err = srv.ListenAndServe()
	if err != nil {
		logger.Fatalf("server error: %v", err)
	}
}

func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	schema := `
CREATE TABLE IF NOT EXISTS smart_readings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    room_name TEXT NOT NULL,
    temperature REAL NOT NULL,
    humidity REAL NOT NULL,
    light_level REAL NOT NULL,
    motion_detected INTEGER NOT NULL,
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS room_configs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    room_name TEXT NOT NULL UNIQUE,
    target_temperature REAL NOT NULL,
    max_humidity REAL NOT NULL,
    light_threshold REAL NOT NULL,
    updated_at TEXT NOT NULL
);
`
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}

	return db, nil
}
