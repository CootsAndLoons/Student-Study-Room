package controllers

import (
	"net/http"
)

func (hf *HandlerFactory) ShowAuthHandler(w http.ResponseWriter, r *http.Request) {
	hf.Render(w, "authenticate", nil)
}
