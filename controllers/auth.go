package controllers

import (
	"net/http"
	"studentStudyRoom/models"

	"golang.org/x/crypto/bcrypt"
)

func (hf *HandlerFactory) ShowSignupHandler(w http.ResponseWriter, r *http.Request) {
	hf.Render(w, "signup", nil)
}

func (hf *HandlerFactory) SignUp(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}
	name := r.FormValue("name")
	email := r.FormValue("email")
	password := r.FormValue("password")
	canvas_api_key := r.FormValue("canvas_api_key")

	encryptedPassword, err := encrypt(password)
	if err != nil {
		hf.Logger.Error("Can't encrypt password", err)
	}
	/*
		encryptedAPIKey, err := encrypt(canvas_api_key)
		if err != nil {
			hf.Logger.Error("Can't encrypt API key", err)
		}
	*/
	err = models.CreateUser(hf.DB, name, email, encryptedPassword, canvas_api_key)
	if err != nil {
		hf.Logger.Error("Can't create user", err)
	}

}

func (hf *HandlerFactory) ShowLoginHandler(w http.ResponseWriter, r *http.Request) {
	hf.Render(w, "login", nil)
}

func (hf *HandlerFactory) Login(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}
	email := r.FormValue("email")
	password := r.FormValue("password")

	user, err := models.GetUserByEmail(hf.DB, email)
	if err != nil {
		hf.Logger.Error("Error getting user", err)
		return
	}

	if !decrypt(user.Password, password) {
		hf.Logger.Error("Invalid password", err)
		return
	}

	session, err := hf.Store.Get(r, "idkHowToNameIt")
	if err != nil {
		hf.Logger.Error("Problem generating session", err)
		return
	}

	session.Options.SameSite = 1
	session.Values["name"] = user.Name
	session.Values["canvas_api_key"] = user.CanvasAPIKey
	session.Values["email"] = user.Email
	session.Values["user_id"] = user.ID
	session.Values["authenticated"] = true

	err = session.Save(r, w)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/app", http.StatusSeeOther)

}

func encrypt(value string) (string, error) {
	encryptedValue, err := bcrypt.GenerateFromPassword([]byte(value), 12)
	if err != nil {
		return "", err
	}
	return string(encryptedValue), nil
}

func decrypt(hashedPassword, password string) bool {
	if err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password)); err != nil {
		return false
	}
	return true
}
