package controllers

import (
	"net/http"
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

	subjects, err := models.GetUserSubjects(hf.DB, user.ID)
	if err != nil {
		hf.Logger.Error("Problem getting subjects", err)
		http.Error(w, "Failed to load subjects", http.StatusInternalServerError)
		return
	}
	//	this is wrong
	var subjectName string
	if len(subjects) > 0 {
		subjectName = subjects[0].Name
	} else {
		subjectName = "No Subject"
	}

	data := struct {
		SubjectName string
		Course      string
		UserID      int
		UserName    string
	}{
		SubjectName: subjectName,
		Course:      courseName,
		UserID:      user.ID,
		UserName:    user.Name,
	}

	hf.Render(w, "studyroom", data)
}
