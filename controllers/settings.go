package controllers

import (
	"net/http"
	"studentStudyRoom/customContext"
)

func (hf *HandlerFactory) ShowSettingsHandler(w http.ResponseWriter, r *http.Request) {
	userCtx := customContext.GetUserContext(r.Context())

	hf.Render(w, "settings", userCtx)
}

//func (hf *HandlerFactory)
