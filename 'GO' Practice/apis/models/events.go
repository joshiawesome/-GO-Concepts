package models

import (
	"errors"
	"go-practice/apis/db"
	"time"
)

type Event struct {
	ID          int64
	Title       string    `binding:"required"`
	Description string    `binding:"required"`
	Location    string    `binding:"required"`
	DateTime    time.Time `binding:"required"`
	UserID      int64
}

func (e *Event) Save() error {
	/**
	 * Save to database. The '?' is a placeholder for the values to be inserted
	 * - it provide a safe way to sql inject values and protects against sql injection attacks
	 */
	insertEventQuery := `
	INSERT INTO events (title, description, location, dateTime, userId)
	VALUES (?, ?, ?, ?, ?)
	`

	// 'Prepare' is used for reusing the same query (in a highly efficient way) later to store values
	stmt, err := db.DB.Prepare(insertEventQuery)

	if err != nil {
		return err
	}

	defer stmt.Close()

	// Store the values. 'Exec' is used to change the query
	res, err := stmt.Exec(e.Title, e.Description, e.Location, e.DateTime, e.UserID)

	if err != nil {
		return err
	}

	id, err := res.LastInsertId()

	e.ID = id

	return err
}

func GetEvents() ([]Event, error) {
	getEventsQuery := `
	SELECT * FROM events
	`
	// Simple queries do not require prepared statements. 'Query' instead of 'Exec' is used to retrieve data
	rows, err := db.DB.Query(getEventsQuery)

	if err != nil {
		return nil, err
	}

	// Close access to the rows
	defer rows.Close()

	var events []Event

	for rows.Next() {
		var event Event

		// Copies data from current row to the event variable
		err := rows.Scan(&event.ID, &event.Title, &event.Description, &event.Location, &event.DateTime, &event.UserID)

		if err != nil {
			return nil, err
		}

		events = append(events, event)
	}

	return events, nil
}

func GetEvent(id int64) (*Event, error) {
	getEventQuery := `
	SELECT * FROM events WHERE id = ?
	`

	// Get a single row
	row := db.DB.QueryRow(getEventQuery, id)

	var event Event

	err := row.Scan(&event.ID, &event.Title, &event.Description, &event.Location, &event.DateTime, &event.UserID)

	if err != nil {
		return nil, err
	}

	return &event, nil
}

func (e Event) UpdateEvent() error {
	updayeEventQuery := `
	UPDATE events
	SET title = ?, description = ?, location = ?, dateTime = ?
	WHERE id = ?
	`

	stmt, err := db.DB.Prepare(updayeEventQuery)

	if err != nil {
		return err
	}

	defer stmt.Close()

	_, err = stmt.Exec(e.Title, e.Description, e.Location, e.DateTime, e.ID)

	return err

}

func (e Event) DeleteEvent() error {
	deleteEventQuery := `
	DELETE FROM events WHERE id = ?
	`

	stmt, err := db.DB.Prepare(deleteEventQuery)

	if err != nil {
		return err
	}

	defer stmt.Close()

	_, err = stmt.Exec(e.ID)

	return err

}

func (e Event) RegisterForEvent(userId int64) error {
	registerForEventQuery := `
	INSERT INTO registrations (eventId, userId)
	VALUES (?, ?)
	`

	stmt, err := db.DB.Prepare(registerForEventQuery)

	if err != nil {
		return err
	}

	defer stmt.Close()

	_, err = stmt.Exec(e.ID, userId)

	return err

}

func (e Event) CancelRegistration(userId int64) error {
	cancelRegistrationQuery := `
	DELETE FROM registrations WHERE eventId = ? AND userId = ?
	`

	stmt, err := db.DB.Prepare(cancelRegistrationQuery)

	if err != nil {
		return err
	}

	defer stmt.Close()

	result, err := stmt.Exec(e.ID, userId)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()

	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("no registration found to cancel")
	}

	return nil

}
