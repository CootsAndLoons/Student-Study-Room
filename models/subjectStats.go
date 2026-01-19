package models

import "github.com/jmoiron/sqlx"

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
