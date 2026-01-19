package controllers

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"studentStudyRoom/customContext"
	"studentStudyRoom/models"
	"time"
)

func (hf *HandlerFactory) ShowLeaderboardHandler(w http.ResponseWriter, r *http.Request) {
	userCtx := customContext.GetUserContext(r.Context())

	// Get the start and end of the current week (Monday to Sunday)
	now := time.Now()
	weekday := int(now.Weekday())
	if weekday == 0 {
		weekday = 7 // Sunday
	}
	weekStart := now.AddDate(0, 0, -weekday+1) // Monday
	weekEnd := weekStart.AddDate(0, 0, 6)       // Sunday

	weekStartStr := weekStart.Format("2006-01-02")
	weekEndStr := weekEnd.Format("2006-01-02")

	// Get leaderboard data
	leaderboard, err := models.GetWeeklyLeaderboard(hf.DB, weekStartStr, weekEndStr)
	if err != nil {
		hf.Logger.Error("Failed to get leaderboard", err)
		http.Error(w, "Failed to load leaderboard", http.StatusInternalServerError)
		return
	}

	// Format times and get profile pictures
	for i := range leaderboard {
		hours := leaderboard[i].TotalSeconds / 3600
		minutes := (leaderboard[i].TotalSeconds % 3600) / 60
		leaderboard[i].FormattedTime = fmt.Sprintf("%dh %dm", hours, minutes)

		// Get profile picture
		profilePicture, err := models.GetUserPfp(hf.DB, leaderboard[i].UserID)
		if err == nil && len(profilePicture) > 0 {
			leaderboard[i].ProfilePicBase64 = base64.StdEncoding.EncodeToString(profilePicture)
		}
	}

	hf.Render(w, "leaderboard", map[string]interface{}{
		"Leaderboard":   leaderboard,
		"CurrentUserID": userCtx.ID,
		"WeekStart":     weekStart.Format("Jan 2"),
		"WeekEnd":       weekEnd.Format("Jan 2, 2006"),
	})
}
