package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"studentStudyRoom/customContext"
	"studentStudyRoom/models"
)

func (hf *HandlerFactory) ShowSettingsHandler(w http.ResponseWriter, r *http.Request) {
	userCtx := customContext.GetUserContext(r.Context())

	hf.Render(w, "settings", userCtx)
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
		Username *string `json:"username,omitempty"`
		Password *string `json:"password,omitempty"`
		Email    *string `json:"email,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if updates.Username != nil {
		err := models.UpdateName(hf.DB, userCtx.ID, *updates.Username)
		if err != nil {
			hf.Logger.Error("Couldn't update name", err)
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
			hf.Logger.Error("Couldn't update username", err)
			return
		}
		hf.Logout(w, r)
		w.WriteHeader(http.StatusNoContent)
	} else if updates.Email != nil {
		err := models.UpdateEmail(hf.DB, userCtx.ID, *updates.Email)
		fmt.Println("email changed")
		if err != nil {
			hf.Logger.Error("Couldn't update username", err)

			if strings.Contains(err.Error(), "UNIQUE constraint failed") {
				http.Error(w, "Email address already in use", http.StatusConflict)
				return
			}

			http.Error(w, "Failed to update email", http.StatusInternalServerError)
			return
		}
		hf.Logout(w, r)
		w.WriteHeader(http.StatusNoContent)
	}

}
