package models

import (
	"os"

	"github.com/jmoiron/sqlx"
)

type User struct {
	ID             int    `db:"id"`
	Name           string `db:"name"`
	Email          string `db:"email"`
	Password       string `db:"password"`
	CanvasAPIKey   string `db:"canvas_api_key"`
	ProfilePicture []byte `db:"pfp"`
}

func CreateUser(db *sqlx.DB, name, email, password, canvasAPIKey string, profilePicture []byte) error {
	sql := `INSERT INTO users (name, email, password, canvas_api_key, pfp) VALUES (?, ?, ?, ?, ?);`
	_, err := db.Exec(sql, name, email, password, canvasAPIKey, profilePicture)
	return err
}

func GetUserByEmail(db *sqlx.DB, email string) (*User, error) {
	user := &User{}
	err := db.Get(user, `SELECT * FROM users WHERE email = ?`, email)
	return user, err
}

func GetUserPfp(db *sqlx.DB, id int) ([]byte, error) {
	var profilePicture []byte

	err := db.Get(&profilePicture, `SELECT pfp FROM users WHERE id = ?`, id)

	return profilePicture, err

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

func UpdateProfilePicture(db *sqlx.DB, id int, imageSrc string) error {
	pfp, err := os.ReadFile(imageSrc)
	if err != nil {
		return err
	}
	sql := `UPDATE users SET pfp = ? WHERE id = ?;`
	_, err = db.Exec(sql, pfp, id)
	if err != nil {
		return err
	}
	return nil

}
