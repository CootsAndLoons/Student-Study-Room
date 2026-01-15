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

type SubjectStudyTime struct {
	SubjectID   int    `db:"subject_id" json:"subjectId"`
	SubjectName string `db:"subject_name" json:"subjectName"`
	TotalTime   int    `db:"total_time" json:"totalTime"` // in seconds
}

// GetSubjectStudyTimeByDateRange returns total study time per subject for a user within a date range
func GetSubjectStudyTimeByDateRange(db *sqlx.DB, userID int, startDate, endDate string) ([]SubjectStudyTime, error) {
	var results []SubjectStudyTime
	
	query := `
		SELECT 
			s.id as subject_id,
			s.name as subject_name,
			COALESCE(SUM(dss.total_time_seconds), 0) as total_time
		FROM subjects s
		LEFT JOIN daily_study_stats dss ON s.id = dss.subject_id 
			AND dss.user_id = ? 
			AND dss.study_date BETWEEN ? AND ?
		WHERE s.user_id = ?
		GROUP BY s.id, s.name
		ORDER BY total_time DESC
	`
	
	err := db.Select(&results, query, userID, startDate, endDate, userID)
	if err != nil {
		return nil, err
	}
	
	return results, nil
}

