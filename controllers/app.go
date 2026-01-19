package controllers

import (
	"encoding/json"
	"net/http"
	"strings"
	"studentStudyRoom/customContext"
	"studentStudyRoom/models"
)

func (hf *HandlerFactory) ShowAppHandler(w http.ResponseWriter, r *http.Request) {

	user := customContext.GetUserContext(r.Context())

	courses, err := hf.CourseService.GetUserCourses(user.ID, user.CanvasAPIKey)
	if err != nil {
		hf.Logger.Error("Failed to get courses", err)
		http.Error(w, "Failed to load courses", http.StatusInternalServerError)
		return
	}

	subjects, err := models.GetUserSubjects(hf.DB, user.ID)
	if err != nil {
		hf.Logger.Error("Problem getting subjects", err)
		return
	}
	data := struct {
		Subjects []models.Subject
		Course   string
	}{
		Subjects: subjects,
		Course:   courses[0].Name,
	}
	hf.Render(w, "app", data)
}

func (hf *HandlerFactory) AddSubject(w http.ResponseWriter, r *http.Request) {
	user := customContext.GetUserContext(r.Context())

	var data models.Subject
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	subject, err := models.AddUserSubject(hf.DB, user.ID, data.Name)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			http.Error(w, "Subject name has to be unique", http.StatusConflict)
			return
		}
		http.Error(w, "Failed to add subject", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(*subject)

}

// GetSubjectsHandler returns all subjects for the current user (for API calls)
func (hf *HandlerFactory) GetSubjectsHandler(w http.ResponseWriter, r *http.Request) {
	user := customContext.GetUserContext(r.Context())
	
	hf.Logger.Info("Fetching subjects for user ID:", user.ID)
	
	subjects, err := models.GetUserSubjects(hf.DB, user.ID)
	if err != nil {
		hf.Logger.Error("Problem getting subjects", err)
		http.Error(w, "Failed to load subjects", http.StatusInternalServerError)
		return
	}
	
	hf.Logger.Info("Found subjects:", len(subjects))
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subjects)
}

/*
func (hf *HandlerFactory) EnterStudyRoom(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		// ...
	}
	defer c.CloseNow()

	// Set the context as needed. Use of r.Context() is not recommended
	// to avoid surprising behavior (see http.Hijacker).
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	var v any
	err = wsjson.Read(ctx, c, &v)
	if err != nil {
		// ...
	}

	log.Printf("received: %v", v)

	c.Close(websocket.StatusNormalClosure, "")
})


}
*/
