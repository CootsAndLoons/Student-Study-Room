package controllers

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"studentStudyRoom/customContext"
	"studentStudyRoom/models"
)

func (hf *HandlerFactory) ShowSettingsHandler(w http.ResponseWriter, r *http.Request) {
	userCtx := customContext.GetUserContext(r.Context())

	profilePicture, err := models.GetUserPfp(hf.DB, userCtx.ID)
	if err != nil {
		fmt.Println(err)
	}

	profilePicBase64 := base64.StdEncoding.EncodeToString(profilePicture)

	hf.Render(w, "settings", map[string]interface{}{
		"User":             userCtx,
		"ProfilePicBase64": profilePicBase64,
	})
}

func (hf *HandlerFactory) DeleteAccountHandler(w http.ResponseWriter, r *http.Request) {
	userCtx := customContext.GetUserContext(r.Context())

	hf.Logout(w, r)

	err := models.DeleteUser(hf.DB, userCtx.ID)
	if err != nil {
		hf.Logger.Error("Couldn't delete account", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (hf *HandlerFactory) UpdateInformationHandler(w http.ResponseWriter, r *http.Request) {
	userCtx := customContext.GetUserContext(r.Context())

	var updates struct {
		Username       *string `json:"username,omitempty"`
		Password       *string `json:"password,omitempty"`
		Email          *string `json:"email,omitempty"`
		ProfilePicture *string `json:"pfp,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if updates.Username != nil {
		err := models.UpdateName(hf.DB, userCtx.ID, *updates.Username)
		if err != nil {
			hf.Logger.Error("Couldn't update name", err)
			http.Error(w, "Failed to update username", http.StatusInternalServerError)
			return
		}

		updatedUser, err := models.GetUserByEmail(hf.DB, userCtx.Email)
		if err != nil {
			hf.Logger.Error("Couldn't fetch updated user", err)
			http.Error(w, "Failed to refresh user data", http.StatusInternalServerError)
			return
		}

		session, err := hf.Store.Get(r, "idkHowToNameIt")
		if err != nil {
			hf.Logger.Error("Couldn't get session", err)
			http.Error(w, "Session error", http.StatusInternalServerError)
			return
		}

		session.Values["user_id"] = updatedUser.ID
		session.Values["name"] = updatedUser.Name
		session.Values["email"] = updatedUser.Email

		err = session.Save(r, w)
		if err != nil {
			hf.Logger.Error("Couldn't save session", err)
			http.Error(w, "Failed to save session", http.StatusInternalServerError)
			return
		}
	} else if updates.Password != nil {
		encryptedPassword, err := encryptPassword(*updates.Password)
		if err != nil {
			hf.Logger.Error("Can't encrypt password", err)
			return

		}
		err = models.UpdatePassword(hf.DB, userCtx.ID, encryptedPassword)
		if err != nil {
			hf.Logger.Error("Couldn't update password", err)
			return
		}
		hf.Logout(w, r)
		w.WriteHeader(http.StatusNoContent)
	} else if updates.Email != nil {
		err := models.UpdateEmail(hf.DB, userCtx.ID, *updates.Email)
		fmt.Println("email changed")
		if err != nil {
			hf.Logger.Error("Couldn't update password", err)

			if strings.Contains(err.Error(), "UNIQUE constraint failed") {
				http.Error(w, "Email address already in use", http.StatusConflict)
				return
			}

			http.Error(w, "Failed to update email", http.StatusInternalServerError)
			return
		}
		hf.Logout(w, r)
		w.WriteHeader(http.StatusNoContent)
	} else if updates.ProfilePicture != nil {
		err := models.UpdateProfilePicture(hf.DB, userCtx.ID, *updates.ProfilePicture)
		if err != nil {
			hf.Logger.Error("Couldn't update profile picture", err)
			http.Error(w, "Failed to update profile picture", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}

}
