package controllers

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"os"
	"studentStudyRoom/models"

	"github.com/gorilla/sessions"
	"golang.org/x/crypto/bcrypt"
)

func (hf *HandlerFactory) ShowSignupHandler(w http.ResponseWriter, r *http.Request) {
	hf.Render(w, "signup", nil)
}

func (hf *HandlerFactory) SignUp(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Signup attempt")
	if err := r.ParseForm(); err != nil {
		hf.Render(w, "signup", map[string]interface{}{
			"Error": "Failed to parse form",
		})
		return
	}
	name := r.FormValue("name")
	email := r.FormValue("email")
	password := r.FormValue("password")
	canvas_api_key := r.FormValue("canvas_api_key")

	encryptedPassword, err := encryptPassword(password)
	if err != nil {
		hf.Logger.Error("Can't encrypt password", err)
		hf.Render(w, "signup", map[string]interface{}{
			"Error": "Internal server error",
			"Name":  name,
			"Email": email,
		})
		return
	}
	encryptedAPIKey, err := encryptAPIKey(canvas_api_key)
	if err != nil {
		hf.Logger.Error("Can't encrypt API key", err)
		hf.Render(w, "signup", map[string]interface{}{
			"Error": "Internal server error",
			"Name":  name,
			"Email": email,
		})
		return
	}
	defaultPfp, err := os.ReadFile("static/images/cat5.jpeg")
	if err != nil {
		hf.Logger.Error("Can't read default profile picture", err)
		defaultPfp = nil
	}
	err = models.CreateUser(hf.DB, name, email, encryptedPassword, encryptedAPIKey, defaultPfp)
	if err != nil {
		hf.Logger.Error("Can't create user", err)
		hf.Render(w, "signup", map[string]interface{}{
			"Error": "Could not create user. Email might be taken.",
			"Name":  name,
			"Email": email,
		})
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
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
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	if !decryptPassword(user.Password, password) {
		hf.Logger.Error("Invalid password", nil)
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	session, err := hf.Store.Get(r, "idkHowToNameIt")
	if err != nil {
		hf.Logger.Error("Problem generating session", err)
		return
	}

	session.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	}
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

func (hf *HandlerFactory) Logout(w http.ResponseWriter, r *http.Request) {
	session, err := hf.Store.Get(r, "idkHowToNameIt")
	if err != nil {
		hf.Logger.Error("Can't get user cookie", err)
		return
	}

	session.Options.MaxAge = -1
	err = session.Save(r, w)
	if err != nil {
		hf.Logger.Error("can't delete cookie", err)
		return
	}
}

func encryptPassword(value string) (string, error) {
	encryptedValue, err := bcrypt.GenerateFromPassword([]byte(value), 12)
	if err != nil {
		return "", err
	}
	return string(encryptedValue), nil
}

func decryptPassword(hashedPassword, password string) bool {
	if err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password)); err != nil {
		return false
	}
	return true
}

func encryptAPIKey(apikey string) (string, error) {
	block, err := aes.NewCipher([]byte(os.Getenv("API_KEY")))
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(apikey), nil)

	return base64.StdEncoding.EncodeToString(ciphertext), nil
}
