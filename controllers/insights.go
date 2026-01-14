package controllers

import (
	"encoding/json"
	"net/http"
	"studentStudyRoom/customContext"
	"studentStudyRoom/models"
	"time"
)

func (hf *HandlerFactory) ShowInsightsHandler(w http.ResponseWriter, r *http.Request) {
	hf.Render(w, "insights", nil)
}

type SubjectStudyTime struct {
	SubjectID   int    `json:"subjectId"`
	SubjectName string `json:"subjectName"`
	TotalTime   int    `json:"totalTime"` // in seconds
}

type DateRangeResponse struct {
	StartDate string              `json:"startDate"`
	EndDate   string              `json:"endDate"`
	Subjects  []SubjectStudyTime  `json:"subjects"`
}

// GetStudyDataByDateRangeHandler returns study time breakdown by subject for a date range
func (hf *HandlerFactory) GetStudyDataByDateRangeHandler(w http.ResponseWriter, r *http.Request) {
	user := customContext.GetUserContext(r.Context())
	
	startDateStr := r.URL.Query().Get("startDate")
	endDateStr := r.URL.Query().Get("endDate")
	
	if startDateStr == "" || endDateStr == "" {
		http.Error(w, "startDate and endDate are required", http.StatusBadRequest)
		return
	}
	
	// Validate date format
	_, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		http.Error(w, "Invalid startDate format. Use YYYY-MM-DD", http.StatusBadRequest)
		return
	}
	
	_, err = time.Parse("2006-01-02", endDateStr)
	if err != nil {
		http.Error(w, "Invalid endDate format. Use YYYY-MM-DD", http.StatusBadRequest)
		return
	}
	
	// Get study data by subject
	subjects, err := models.GetSubjectStudyTimeByDateRange(hf.DB, user.ID, startDateStr, endDateStr)
	if err != nil {
		hf.Logger.Error("Error fetching study data by date range", err)
		http.Error(w, "Failed to fetch study data", http.StatusInternalServerError)
		return
	}
	
	response := DateRangeResponse{
		StartDate: startDateStr,
		EndDate:   endDateStr,
		Subjects:  subjects,
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
