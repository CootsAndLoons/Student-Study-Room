package controllers

import "net/http"

func (hf *HandlerFactory) ShowAppHandler(w http.ResponseWriter, r *http.Request) {
	session, err := hf.Store.Get(r, "idkHowToNameIt")
	if err != nil {
		hf.Logger.Error("Error getting session", err)
		http.Error(w, "Session error", http.StatusInternalServerError)
		return
	}

	authenticated, ok := session.Values["authenticated"].(bool)
	if !ok || !authenticated {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	email, ok := session.Values["email"].(string)
	if !ok {
		http.Error(w, "Invalid session data", http.StatusInternalServerError)
		return
	}
	hf.Logger.Info(email)
	hf.Render(w, "app", nil)
}
