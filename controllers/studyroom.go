package controllers

import (
	"net/http"
	"studentStudyRoom/customContext"
	"studentStudyRoom/models"
)

func (hf *HandlerFactory) ShowStudyRoomHandler(w http.ResponseWriter, r *http.Request) {

	user := customContext.GetUserContext(r.Context())

	// Extract course name from URL path
	courseName := r.PathValue("course")
	if courseName == "" {
		http.Error(w, "Course name is required", http.StatusBadRequest)
		return
	}

	subjects, err := models.GetUserSubjects(hf.DB, user.ID)
	if err != nil {
		hf.Logger.Error("Problem getting subjects", err)
		return
	}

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
	/*
		err = run()
		if err != nil {
			hf.Logger.Error("I wasn't expecting it to work from the first time", err)
			return
		}
	*/
}

/*
func run() error {

		if len(os.Args) < 2 {
			return errors.New("please provide an address to listen on as the first argument")
		}

		l, err := net.Listen("tcp", os.Args[1])
		if err != nil {
			return err
		}
		log.Printf("listening on ws://%v", l.Addr())

	cs := newTimerServer()

		s := &http.Server{
			Handler:      cs,
			ReadTimeout:  time.Second * 10,
			WriteTimeout: time.Second * 10,
		}
		errc := make(chan error, 1)
		go func() {
			errc <- s.Serve(l)
		}()

	http.Handle("/subscribe", cs)

		sigs := make(chan os.Signal, 1)
		signal.Notify(sigs, os.Interrupt)
		select {
		case err := <-errc:
			log.Printf("failed to serve: %v", err)
		case sig := <-sigs:
			log.Printf("terminating: %v", sig)
		}

		ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
		defer cancel()

		return s.Shutdown(ctx)

}
*/
