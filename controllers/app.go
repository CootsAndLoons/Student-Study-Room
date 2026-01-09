package controllers

import (
	"fmt"
	"net/http"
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

	data := struct {
		Courses []models.Course
		User    int
	}{
		Courses: courses,
		User:    user.ID,
	}
	fmt.Println(data)
	hf.Render(w, "app", nil)
}
