package controllers

import (
	"net/http"
	"strconv"
	"studentStudyRoom/customContext"
	"studentStudyRoom/models"
)

func (hf *HandlerFactory) ShowStudyRoomHandler(w http.ResponseWriter, r *http.Request) {
	user := customContext.GetUserContext(r.Context())

	courseName := r.PathValue("course")
	if courseName == "" {
		http.Error(w, "Course name is required", http.StatusBadRequest)
		return
	}

	subjectID, err := strconv.Atoi(r.URL.Query().Get("subject"))
	if err != nil {
		hf.Logger.Error("Ivanlid subjectID, not given int", err)
		return
	}

	subject, err := models.GetSubjectByID(hf.DB, int(subjectID))
	if err != nil {
		hf.Logger.Error("Invalid subject, can't get subject", err)
		return
	}

	data := struct {
		SubjectName string
		Course      string
		UserID      int
		UserName    string
	}{
		SubjectName: subject.Name,
		Course:      courseName,
		UserID:      user.ID,
		UserName:    user.Name,
	}

	hf.Render(w, "studyroom", data)
}
