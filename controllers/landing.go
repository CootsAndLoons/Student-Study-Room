package controllers

import (
	"net/http"
)

func (hf *HandlerFactory) ShowLandingHandler(w http.ResponseWriter, r *http.Request) {
	hf.Render(w, "index", nil)
}
