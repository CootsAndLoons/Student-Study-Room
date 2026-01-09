package models

import "github.com/jmoiron/sqlx"

type User struct {
	ID           int    `db:"id"`
	Name         string `db:"name"`
	Email        string `db:"email"`
	Password     string `db:"password"`
	CanvasAPIKey string `db:"canvas_api_key"`
}

func CreateUser(db *sqlx.DB, name, email, password, canvasAPIKey string) error {
	sql := `INSERT INTO users (name, email, password, canvas_api_key) VALUES (?,?,?,?);`
	_, err := db.Exec(sql, name, email, password, canvasAPIKey)
	return err
}

func GetUserByEmail(db *sqlx.DB, email string) (*User, error) {
	user := &User{}
	err := db.Get(user, `SELECT * FROM users WHERE email = ?`, email)
	return user, err
}
