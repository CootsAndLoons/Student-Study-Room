package controllers

import (
	"net/http"
	customcontext "studentStudyRoom/customContext"
)

func (hf *HandlerFactory) ShowAppHandler(w http.ResponseWriter, r *http.Request) {
	user := customcontext.GetUserContext(r.Context())

	hf.Logger.Info(user.Email)
	hf.Render(w, "app", nil)
}
