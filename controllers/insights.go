package controllers

import "net/http"

func (hf *HandlerFactory) ShowInsightsHandler(w http.ResponseWriter, r *http.Request) {
	hf.Render(w, "insights", nil)
}
