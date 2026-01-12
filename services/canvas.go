package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"studentStudyRoom/models"
)

type CanvasService struct {
	client  *http.Client
	baseURL string
}

func NewCanvasService(client *http.Client) *CanvasService {
	return &CanvasService{
		client:  client,
		baseURL: "https://fhict.instructure.com/api/v1",
	}
}
func (cs *CanvasService) FetchCourses(apiKey string) ([]models.Course, error) {
	req, err := http.NewRequest("GET", cs.baseURL+"/courses", nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Add("Authorization", "Bearer "+apiKey)

	resp, err := cs.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var courses []models.Course
	if err := json.NewDecoder(resp.Body).Decode(&courses); err != nil {
		return nil, fmt.Errorf("unmarshaling JSON: %w", err)
	}

	return courses, nil
}
