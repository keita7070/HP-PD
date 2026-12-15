package main

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

var db *sql.DB

const schema = `
CREATE TABLE IF NOT EXISTS teachers (
	id       INTEGER PRIMARY KEY,
	name     TEXT NOT NULL,
	position TEXT NOT NULL,
	lab_name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS items (
	id         INTEGER PRIMARY KEY,
	teacher_id INTEGER NOT NULL REFERENCES teachers(id) ON DELETE CASCADE,
	section    TEXT NOT NULL CHECK (section IN ('teacher', 'lab')),
	heading    TEXT NOT NULL,
	body       TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS users(
	id		   INTEGER PRIMARY KEY,
	username   TEXT NOT NULL UNIQUE,
	password_hash	TEXT NOT NULL	
);
CREATE TABLE IF NOT EXISTS sessions(
	token_hash TEXT PRIMARY KEY,
	user_id	   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	expires_at INTEGER NOT NULL
);
`

// DBを開いて、表がなければ作る
func openDB() error {
	var err error
	db, err = sql.Open("sqlite", "file:app.db?_pragma=foreign_keys(1)")
	if err != nil {
		return err
	}
	if _, err = db.Exec(schema); err != nil {
		return err
	}
	return seed()
}

// 表が空のときだけ、仮データを入れる
func seed() error {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM teachers").Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	for _, t := range teachers {
		_, err := db.Exec(
			"INSERT INTO teachers (id, name, position, lab_name) VALUES (?, ?, ?, ?)",
			t.ID, t.Name, t.Position, t.LabName,
		)
		if err != nil {
			return err
		}
	}

	for _, i := range items {
		_, err := db.Exec(
			"INSERT INTO items (id, teacher_id, section, heading, body) VALUES (?, ?, ?, ?, ?)",
			i.ID, i.TeacherID, i.Section, i.Heading, i.Body,
		)
		if err != nil {
			return err
		}
	}

	return nil
}
