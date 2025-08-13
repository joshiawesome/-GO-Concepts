package models

import (
	"errors"
	"go-practice/apis/db"
	"go-practice/helpers"
)

type User struct {
	ID       int64
	Email    string `binding:"required"`
	Password string `binding:"required"`
}

func (u *User) Save() error {
	insertUserQuery := `
	INSERT INTO users (email, password)
	VALUES (?, ?)
	`

	stmt, err := db.DB.Prepare(insertUserQuery)

	if err != nil {
		return err
	}

	defer stmt.Close()

	// hash the password instead of storing it as plain text
	hashedPassword, err := helpers.HashPassword(u.Password)

	if err != nil {
		return err
	}

	res, err := stmt.Exec(u.Email, hashedPassword)

	if err != nil {
		return err
	}

	id, err := res.LastInsertId()

	u.ID = id

	return err
}

func (u *User) Login() error {
	query := `
	SELECT id,password FROM users WHERE email = ?
	`

	row := db.DB.QueryRow(query, u.Email)

	var retrievedPassword string

	err := row.Scan(&u.ID, &retrievedPassword)

	if err != nil {
		return err
	}

	if !helpers.VerifyPassword(u.Password, retrievedPassword) {
		return errors.New("invalid credentials")
	}

	return nil
}
