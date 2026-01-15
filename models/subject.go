package models

import (
	"github.com/jmoiron/sqlx"
)

type Subject struct {
	ID     int    `db:"id" json:"id"`
	UserID int    `db:"user_id" json:"user_id"`
	Name   string `db:"name" json:"name"`
}

func AddUserSubject(db *sqlx.DB, userID int, name string) (*Subject, error) {
	query := `INSERT INTO subjects (user_id, name) VALUES (?, ?)`
	result, err := db.Exec(query, userID, name)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &Subject{
		ID:     int(id),
		UserID: userID,
		Name:   name,
	}, nil
}

func GetUserSubjects(db *sqlx.DB, userID int) ([]Subject, error) {
	query := `SELECT * FROM subjects WHERE user_id = ? ORDER BY name DESC`

	var subjects []Subject
	err := db.Select(&subjects, query, userID)
	if err != nil {
		return nil, err
	}

	return subjects, nil
}

func GetSubjectByID(db *sqlx.DB, subjectID int) (*Subject, error) {
	query := `SELECT * FROM subjects WHERE id = ?`

	var subject Subject
	err := db.Get(&subject, query, subjectID)
	if err != nil {
		return nil, err
	}

	return &subject, nil
}
