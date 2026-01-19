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

type DateRangeResponse struct {
	StartDate string                   `json:"startDate"`
	EndDate   string                   `json:"endDate"`
	Subjects  []models.SubjectStudyTime `json:"subjects"`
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

type DailyStudyData struct {
	Date  string  `json:"date"`
	Hours float64 `json:"hours"`
}

type StudyStatsResponse struct {
	DailyData []DailyStudyData `json:"dailyData"`
	Stats     struct {
		TotalHours     float64 `json:"totalHours"`
		AvgDailyHours  float64 `json:"avgDailyHours"`
		HighestStreak  int     `json:"highestStreak"`
		StudyDaysCount int     `json:"studyDaysCount"`
	} `json:"stats"`
}

// GetStudyStatsHandler returns study statistics for a given period
func (hf *HandlerFactory) GetStudyStatsHandler(w http.ResponseWriter, r *http.Request) {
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
	
	// Get daily study data
	dailyData, err := models.GetDailyStudyData(hf.DB, user.ID, startDateStr, endDateStr)
	if err != nil {
		hf.Logger.Error("Error fetching daily study data", err)
		http.Error(w, "Failed to fetch study data", http.StatusInternalServerError)
		return
	}
	
	// Calculate stats
	var response StudyStatsResponse
	
	// Convert the anonymous struct to DailyStudyData
	for _, d := range dailyData {
		response.DailyData = append(response.DailyData, DailyStudyData{
			Date:  d.Date,
			Hours: d.Hours,
		})
	}
	
	totalSeconds := 0
	studyDaysCount := 0
	currentStreak := 0
	maxStreak := 0
	
	for _, day := range dailyData {
		totalSeconds += int(day.Hours * 3600)
		if day.Hours > 0 {
			studyDaysCount++
			currentStreak++
			if currentStreak > maxStreak {
				maxStreak = currentStreak
			}
		} else {
			currentStreak = 0
		}
	}
	
	response.Stats.TotalHours = float64(totalSeconds) / 3600.0
	if len(dailyData) > 0 {
		response.Stats.AvgDailyHours = response.Stats.TotalHours / float64(len(dailyData))
	}
	response.Stats.HighestStreak = maxStreak
	response.Stats.StudyDaysCount = studyDaysCount
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

type HeatmapDataPoint struct {
	Date  string  `json:"date"`
	Hours float64 `json:"hours"`
}

// GetHeatmapDataHandler returns study data for the heatmap visualization
func (hf *HandlerFactory) GetHeatmapDataHandler(w http.ResponseWriter, r *http.Request) {
	user := customContext.GetUserContext(r.Context())
	
	startDateStr := r.URL.Query().Get("startDate")
	endDateStr := r.URL.Query().Get("endDate")
	
	if startDateStr == "" || endDateStr == "" {
		http.Error(w, "startDate and endDate are required", http.StatusBadRequest)
		return
	}
	
	// Get daily study data for heatmap
	dailyData, err := models.GetDailyStudyData(hf.DB, user.ID, startDateStr, endDateStr)
	if err != nil {
		hf.Logger.Error("Error fetching heatmap data", err)
		http.Error(w, "Failed to fetch heatmap data", http.StatusInternalServerError)
		return
	}
	
	// Convert to map for easier lookup
	heatmapData := make([]HeatmapDataPoint, len(dailyData))
	for i, day := range dailyData {
		heatmapData[i] = HeatmapDataPoint{
			Date:  day.Date,
			Hours: day.Hours,
		}
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(heatmapData)
}

// TEMPORARY: Test data insertion endpoint
type TestDataRequest struct {
	SubjectID int     `json:"subjectId"`
	Date      string  `json:"date"`
	Hours     float64 `json:"hours"`
}

func (hf *HandlerFactory) AddTestDataHandler(w http.ResponseWriter, r *http.Request) {
	user := customContext.GetUserContext(r.Context())
	
	var req TestDataRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	
	// Validate date format
	_, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		http.Error(w, "Invalid date format. Use YYYY-MM-DD", http.StatusBadRequest)
		return
	}
	
	if req.Hours <= 0 || req.Hours > 12 {
		http.Error(w, "Hours must be between 0.1 and 12", http.StatusBadRequest)
		return
	}
	
	// Insert test data
	err = models.InsertTestStudyData(hf.DB, user.ID, req.SubjectID, req.Date, req.Hours)
	if err != nil {
		hf.Logger.Error("Error inserting test data", err)
		http.Error(w, "Failed to insert test data", http.StatusInternalServerError)
		return
	}
	
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Test data inserted successfully"))
}
