package models

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
)

type StudySession struct {
	ID              int     `db:"id" json:"id"`
	UserID          int     `db:"user_id" json:"userId"`
	SubjectID       int     `db:"subject_id" json:"subjectId"`
	StartTime       string  `db:"start_time" json:"startTime"` // ISO8601
	EndTime         *string `db:"end_time" json:"endTime"`     // ISO8601 or nil
	DurationSeconds int     `db:"duration_seconds" json:"durationSeconds"`
	StudyDate       string  `db:"study_date" json:"studyDate"` // YYYY-MM-DD
}

type DailyStudyStat struct {
	ID                   int     `db:"id" json:"id"`
	UserID               int     `db:"user_id" json:"userId"`
	SubjectID            int     `db:"subject_id" json:"subjectId"`
	StudyDate            string  `db:"study_date" json:"studyDate"`
	TotalTimeSeconds     int     `db:"total_time_seconds" json:"totalTimeSeconds"`
	LongestStreakSeconds int     `db:"longest_streak_seconds" json:"longestStreakSeconds"`
	FirstStartTime       *string `db:"first_start_time" json:"firstStartTime"`
	LastEndTime          *string `db:"last_end_time" json:"lastEndTime"`
	SessionCount         int     `db:"session_count" json:"sessionCount"`
}

func StartSession(db *sqlx.DB, userID, subjectID int) (*StudySession, error) {
	now := time.Now()
	dateStr := now.Format("2006-01-02")
	startTimeStr := now.Format(time.RFC3339)
	hhmm := now.Format("15:04")

	tx, err := db.Beginx()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Check for existing active session
	var activeSession StudySession
	err = tx.Get(&activeSession, `
		SELECT * FROM study_sessions 
		WHERE user_id = ? AND subject_id = ? AND end_time IS NULL 
		ORDER BY id DESC LIMIT 1`, userID, subjectID)

	if err == nil {
		return &activeSession, nil
	} else if err != sql.ErrNoRows {
		return nil, err
	}

	// Create Session
	querySession := `INSERT INTO study_sessions (user_id, subject_id, start_time, study_date, duration_seconds) VALUES (?, ?, ?, ?, 0)`
	res, err := tx.Exec(querySession, userID, subjectID, startTimeStr, dateStr)
	if err != nil {
		return nil, err
	}
	sessionID, _ := res.LastInsertId()

	//  Upsert Daily Stats
	// Ensure record exists
	queryStatInit := `INSERT OR IGNORE INTO daily_study_stats (user_id, subject_id, study_date) VALUES (?, ?, ?)`
	_, err = tx.Exec(queryStatInit, userID, subjectID, dateStr)
	if err != nil {
		return nil, err
	}

	// Update First Start Time if null, and increment session count
	queryStatUpdate := `
		UPDATE daily_study_stats 
		SET first_start_time = COALESCE(first_start_time, ?),
		    session_count = session_count + 1
		WHERE user_id = ? AND subject_id = ? AND study_date = ?
	`
	_, err = tx.Exec(queryStatUpdate, hhmm, userID, subjectID, dateStr)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &StudySession{
		ID:        int(sessionID),
		UserID:    userID,
		SubjectID: subjectID,
		StartTime: startTimeStr,
		StudyDate: dateStr,
	}, nil
}

// EndSession finds the active session for user/subject, closes it, and updates stats
func EndSession(db *sqlx.DB, userID, subjectID int) error {
	now := time.Now()
	endTimeStr := now.Format(time.RFC3339)
	hhmm := now.Format("15:04")

	tx, err := db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	fmt.Println("---------")
	fmt.Println("This is reached")
	fmt.Println("---------")

	// Find active session
	var session StudySession
	// Get the most recent open session
	err = tx.Get(&session, `
		SELECT * FROM study_sessions 
		WHERE user_id = ? AND subject_id = ? AND end_time IS NULL 
		ORDER BY id DESC LIMIT 1`, userID, subjectID)

	if err == sql.ErrNoRows {
		// No active session to end
		return nil
	} else if err != nil {
		return err
	}

	fmt.Println("---------")
	fmt.Println(session.StartTime)
	fmt.Println("---------")

	// Calculate duration
	startT, err := time.Parse(time.RFC3339, session.StartTime)
	if err != nil {
		log.Println("this is fucked, can't calculate start time problem with the models studysession!!!")
	}
	duration := int(now.Sub(startT).Seconds())

	fmt.Printf("[DEBUG] EndSession: SessionID=%d, Start=%s, End=%s, Duration=%d\n", session.ID, session.StartTime, endTimeStr, duration)

	// 2. Close Session
	_, err = tx.Exec(`UPDATE study_sessions SET end_time = ?, duration_seconds = ? WHERE id = ?`,
		endTimeStr, duration, session.ID)
	if err != nil {
		return err
	}

	// 3. Update Daily Stats (Cumulative Time, Max Streak, Last End)
	// Sanitize date string (handle potential RFC3339 format from driver)
	studyDate := session.StudyDate
	if len(studyDate) > 10 {
		studyDate = studyDate[:10]
	}

	queryStatUpdate := `
		UPDATE daily_study_stats 
		SET total_time_seconds = total_time_seconds + ?,
		    longest_streak_seconds = MAX(longest_streak_seconds, ?),
		    last_end_time = ?
		WHERE user_id = ? AND subject_id = ? AND study_date = ?
	`
	res, err := tx.Exec(queryStatUpdate, duration, duration, hhmm, userID, subjectID, studyDate)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	fmt.Printf("[DEBUG] EndSession: Stats updated rows=%d for date=%s\n", rows, studyDate)

	return tx.Commit()
}

// GetTodayStats returns the DailyStudyStat for the current day
// and a boolean indicating if there is currently an active session
func GetTodayStats(db *sqlx.DB, userID, subjectID int) (*DailyStudyStat, bool, *StudySession, error) {
	now := time.Now()
	dateStr := now.Format("2006-01-02")

	stat := &DailyStudyStat{}
	err := db.Get(stat, `SELECT * FROM daily_study_stats WHERE user_id = ? AND subject_id = ? AND study_date = ?`, userID, subjectID, dateStr)
	if err == sql.ErrNoRows {
		// Return empty stat struct if no data yet
		return &DailyStudyStat{UserID: userID, SubjectID: subjectID, StudyDate: dateStr}, false, nil, nil
	} else if err != nil {
		return nil, false, nil, err
	}

	// Check for active session
	var activeSession StudySession
	err = db.Get(&activeSession, `
		SELECT * FROM study_sessions 
		WHERE user_id = ? AND subject_id = ? AND end_time IS NULL 
		ORDER BY id DESC LIMIT 1`, userID, subjectID)

	isActive := false
	if err == nil {
		isActive = true
	} else if err != sql.ErrNoRows {
		return nil, false, nil, err
	}

	if isActive {
		return stat, true, &activeSession, nil
	}

	return stat, false, nil, nil
}

// GetDailyStudyData returns daily study hours for a user across all subjects
func GetDailyStudyData(db *sqlx.DB, userID int, startDate, endDate string) ([]struct {
	Date  string  `json:"date"`
	Hours float64 `json:"hours"`
}, error) {
	query := `
		SELECT study_date as date, 
		       CAST(SUM(total_time_seconds) AS REAL) / 3600.0 as hours
		FROM daily_study_stats
		WHERE user_id = ? AND study_date BETWEEN ? AND ?
		GROUP BY study_date
		ORDER BY study_date ASC
	`

	var dailyData []struct {
		Date  string  `json:"date"`
		Hours float64 `json:"hours"`
	}

	err := db.Select(&dailyData, query, userID, startDate, endDate)
	if err != nil {
		return nil, err
	}

	// Fill in missing dates with 0 hours
	result := []struct {
		Date  string  `json:"date"`
		Hours float64 `json:"hours"`
	}{}

	start, _ := time.Parse("2006-01-02", startDate)
	end, _ := time.Parse("2006-01-02", endDate)

	dataMap := make(map[string]float64)
	for _, d := range dailyData {
		dataMap[d.Date] = d.Hours
	}

	for date := start; !date.After(end); date = date.AddDate(0, 0, 1) {
		dateStr := date.Format("2006-01-02")
		hours := dataMap[dateStr]
		result = append(result, struct {
			Date  string  `json:"date"`
			Hours float64 `json:"hours"`
		}{
			Date:  dateStr,
			Hours: hours,
		})
	}

	return result, nil
}

// TEMPORARY: Insert test study data for testing insights
func InsertTestStudyData(db *sqlx.DB, userID, subjectID int, date string, hours float64) error {
	totalSeconds := int(hours * 3600)

	tx, err := db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Ensure record exists in daily_study_stats
	queryStatInit := `INSERT OR IGNORE INTO daily_study_stats (user_id, subject_id, study_date) VALUES (?, ?, ?)`
	_, err = tx.Exec(queryStatInit, userID, subjectID, date)
	if err != nil {
		return err
	}

	// Update the stats
	queryStatUpdate := `
		UPDATE daily_study_stats 
		SET total_time_seconds = total_time_seconds + ?,
		    session_count = session_count + 1,
		    first_start_time = COALESCE(first_start_time, '09:00'),
		    last_end_time = '17:00'
		WHERE user_id = ? AND subject_id = ? AND study_date = ?
	`
	_, err = tx.Exec(queryStatUpdate, totalSeconds, userID, subjectID, date)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// LeaderboardEntry represents a user's weekly study time
type LeaderboardEntry struct {
	UserID           int    `db:"user_id"`
	Name             string `db:"name"`
	TotalSeconds     int    `db:"total_seconds"`
	FormattedTime    string
	ProfilePicBase64 string
}

// GetWeeklyLeaderboard returns users ranked by total study time for a given week
func GetWeeklyLeaderboard(db *sqlx.DB, startDate, endDate string) ([]LeaderboardEntry, error) {
	query := `
		SELECT 
			u.id as user_id,
			u.name,
			COALESCE(SUM(dss.total_time_seconds), 0) as total_seconds
		FROM users u
		LEFT JOIN daily_study_stats dss ON u.id = dss.user_id 
			AND dss.study_date BETWEEN ? AND ?
		GROUP BY u.id, u.name
		HAVING total_seconds > 0
		ORDER BY total_seconds DESC
		LIMIT 50
	`

	var entries []LeaderboardEntry
	err := db.Select(&entries, query, startDate, endDate)
	if err != nil {
		return nil, err
	}

	return entries, nil
}

func GetActiveSessionsForSubject(db *sqlx.DB, subjectID int) ([]StudySession, error) {
	var sessions []StudySession
	err := db.Select(&sessions, `
        SELECT *
        FROM study_sessions
        WHERE subject_id = ?
          AND end_time IS NULL
    `, subjectID)
	return sessions, err
}

func GetActiveSessionsForUsers(db *sqlx.DB, userIDs []int) ([]StudySession, error) {
	if len(userIDs) == 0 {
		return []StudySession{}, nil
	}

	query, args, err := sqlx.In(`
        SELECT *
        FROM study_sessions
        WHERE user_id IN (?)
          AND end_time IS NULL
    `, userIDs)

	if err != nil {
		return nil, err
	}

	var sessions []StudySession
	query = db.Rebind(query)
	err = db.Select(&sessions, query, args...)
	return sessions, err
}

func GetTodayTotalStats(db *sqlx.DB, userID int) (int, error) {
	var totalSeconds int
	err := db.Get(&totalSeconds, `
        SELECT COALESCE(SUM(total_time_seconds), 0)
        FROM daily_study_stats
        WHERE user_id = ? AND study_date = DATE('now')
    `, userID)
	return totalSeconds, err
}
