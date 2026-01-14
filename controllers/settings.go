package controllers

import "net/http"

func (hf *HandlerFactory) ShowSettingsHandler(w http.ResponseWriter, r *http.Request) {
	hf.Render(w, "settings", nil)
}
