package logger

import "log"

type CustomLogger struct {
	*log.Logger
}

func New() *CustomLogger {
	return &CustomLogger{
		Logger: log.New(log.Writer(), "", log.LstdFlags|log.Lshortfile),
	}
}

func (l *CustomLogger) Info(msg string) {
	l.Println("[INFO]", msg)
}

func (l *CustomLogger) Error(msg string, err ...error) {
	if len(err) > 0 && err[0] != nil {
		l.Printf("[ERROR] %s: %v", msg, err[0])
	} else {
		l.Println("[ERROR]", msg)
	}
}
