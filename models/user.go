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

func DeleteUser(db *sqlx.DB, userid int) error {
	_, err := db.Exec(`DELETE FROM users WHERE id=?`, userid)
	return err

}

func UpdateName(db *sqlx.DB, id int, name string) error {
	sql := `UPDATE users SET name = ? WHERE id = ?;`
	_, err := db.Exec(sql, name, id)
	if err != nil {
		return err
	}
	return nil
}

func UpdatePassword(db *sqlx.DB, id int, password string) error {
	sql := `UPDATE users SET password = ? WHERE id = ?;`
	_, err := db.Exec(sql, password, id)
	if err != nil {
		return err
	}
	return nil
}

func UpdateEmail(db *sqlx.DB, id int, email string) error {
	sql := `UPDATE users SET email = ? WHERE id = ?;`
	_, err := db.Exec(sql, email, id)
	if err != nil {
		return err
	}
	return nil
}
