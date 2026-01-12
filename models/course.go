package models

import (
	"github.com/jmoiron/sqlx"
)

type Course struct {
	ID       int    `db:"id"`
	UserID   int    `db:"user_id"`
	Name     string `db:"name" json:"name"`
	CanvasID int    `db:"canvas_id" json:"id"`
}

func GetUserCourses(db *sqlx.DB, userID int) ([]Course, error) {
	courses := []Course{}
	err := db.Select(&courses, `SELECT * FROM courses WHERE user_id = ?`, userID)
	return courses, err
}

func UpsertCourse(db *sqlx.DB, userID int, course Course) error {
	sql := `
		INSERT INTO courses (user_id, name, canvas_id) 
		VALUES (?, ?, ?)
		ON CONFLICT(user_id, canvas_id) DO UPDATE SET
			name = excluded.name
	`
	_, err := db.Exec(sql, userID, course.Name, course.CanvasID)
	return err
}
