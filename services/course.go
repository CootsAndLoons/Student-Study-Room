package services

import (
	"studentStudyRoom/models"

	"github.com/jmoiron/sqlx"
)

type CourseService struct {
	db            *sqlx.DB
	canvasService *CanvasService
}

func NewCourseService(db *sqlx.DB, canvasService *CanvasService) *CourseService {
	return &CourseService{
		db:            db,
		canvasService: canvasService,
	}
}

func (cs *CourseService) GetUserCourses(userID int, apiKey string) ([]models.Course, error) {
	courses, err := models.GetUserCourses(cs.db, userID)
	if err != nil {
		return nil, err
	}

	if len(courses) == 0 {
		if err := cs.SyncFromCanvas(userID, apiKey); err != nil {
			return nil, err
		}
		courses, err = models.GetUserCourses(cs.db, userID)
	}

	return courses, err
}

func (cs *CourseService) SyncFromCanvas(userID int, apiKey string) error {
	canvasCourses, err := cs.canvasService.FetchCourses(apiKey)
	if err != nil {
		return err
	}

	for _, course := range canvasCourses {
		err := models.UpsertCourse(cs.db, userID, course)
		if err != nil {
			return err
		}
	}

	return nil
}
