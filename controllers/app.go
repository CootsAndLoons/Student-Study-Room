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

// Add this to your controllers package
func (hf *HandlerFactory) GetTodayStatsHandler(w http.ResponseWriter, r *http.Request) {
	user := customContext.GetUserContext(r.Context())

	// Get all subjects for the user
	subjects, err := models.GetUserSubjects(hf.DB, user.ID)
	if err != nil {
		http.Error(w, "Failed to get subjects", http.StatusInternalServerError)
		return
	}

	// Get stats for each subject
	type SubjectStats struct {
		SubjectID int `json:"subjectId"`
		Seconds   int `json:"seconds"`
	}

	stats := make([]SubjectStats, 0)
	totalSeconds := 0

	for _, subject := range subjects {
		dailyStats, _, _, err := models.GetTodayStats(hf.DB, user.ID, subject.ID)
		if err != nil {
			continue
		}

		if dailyStats != nil {
			stats = append(stats, SubjectStats{
				SubjectID: subject.ID,
				Seconds:   dailyStats.TotalTimeSeconds,
			})
			totalSeconds += dailyStats.TotalTimeSeconds
		}
	}

	response := struct {
		SubjectStats []SubjectStats `json:"subjectStats"`
		TotalSeconds int            `json:"totalSeconds"`
	}{
		SubjectStats: stats,
		TotalSeconds: totalSeconds,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
