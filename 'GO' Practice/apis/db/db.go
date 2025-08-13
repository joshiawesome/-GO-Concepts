package db

import (
	"database/sql"
	/**
	 * The '_' is used to import the package so that is exposes funcionality
	 * to other packages but it is not used directly in the code
	 */

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() {
	var err error
	// open the database
	DB, err = sql.Open("sqlite3", "api.db")

	if err != nil {
		panic(
			"Failed to connect to the database.",
		)
	}

	// control the number of open connections to the database
	DB.SetMaxOpenConns(10)
	// at least 5 idle connections are kept open to the database
	DB.SetMaxIdleConns(5)

	createTables()
}

func createTables() {

	createUsersTableQuery := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT NOT NULL UNIQUE,
		password TEXT NOT NULL
	)
	`

	_, err := DB.Exec(createUsersTableQuery)

	if err != nil {
		panic("Failed to create users table.")
	}

	/**
	 * The 'FOREIGN KEY' constraint is used to enforce referential integrity between the 'events' and 'users' tables.
	 * It ensures that the 'userId' column in the 'events' table references a valid 'id' in the 'users' table.
	 */
	createEventsTableQuery := `
	CREATE TABLE IF NOT EXISTS events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		description TEXT NOT NULL,
		location TEXT NOT NULL,
		dateTime DATETIME NOT NULL,
		userId INTEGER,
		FOREIGN KEY (userId) REFERENCES users(id)
	)
	`

	_, err = DB.Exec(createEventsTableQuery)

	if err != nil {
		panic("Failed to create events table.")
	}

	createRegistrationsTableQuery := `
	CREATE TABLE IF NOT EXISTS registrations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		eventId INTEGER,
		userId INTEGER,
		FOREIGN KEY (eventId) REFERENCES events(id),
		FOREIGN KEY (userId) REFERENCES users(id)
	)
	`

	_, err = DB.Exec(createRegistrationsTableQuery)

	if err != nil {
		panic("Failed to create registrations table.")
	}
}
