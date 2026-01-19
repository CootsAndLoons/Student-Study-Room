package controllers

import (
	"net/http"
	customcontext "studentStudyRoom/customContext"
	"studentStudyRoom/models"
)


func (hf *HandlerFactory) Authenticate(fn http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userSession, err := hf.Store.Get(r, "idkHowToNameIt")
		if err != nil {
			hf.Logger.Error("Unable to retrieve session", err)
			http.Redirect(w, r, "/", http.StatusInternalServerError)
			return
		}

		authenticated, ok := userSession.Values["authenticated"].(bool)
		if !ok || !authenticated {
			hf.Logger.Error("User not authorized")
			http.Redirect(w, r, "/", http.StatusUnauthorized)
			return
		}

		userID := userSession.Values["user_id"]
		name := userSession.Values["name"]
		email := userSession.Values["email"]
		canvasAPIKey := userSession.Values["canvas_api_key"]

		user := models.User{
			ID:           userID.(int),
			Name:         name.(string),
			Email:        email.(string),
			CanvasAPIKey: canvasAPIKey.(string),
		}

		ctx := r.Context()
		userctx := customcontext.AddUserToContext(ctx, &user)
		r = r.WithContext(userctx)
		fn(w, r)

	}

}
