package services

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"os"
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
	apiKey, err := DecryptAPIKey(apiKey)
	if err != nil {
		return err
	}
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

func DecryptAPIKey(encrypted string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher([]byte(os.Getenv("API_KEY")))
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("ciphertext too short")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}
