package logger

import (
	"fmt"
	"log"
)

type CustomLogger struct {
	*log.Logger
}

func New() *CustomLogger {
	return &CustomLogger{
		Logger: log.New(log.Writer(), "", log.LstdFlags|log.Lshortfile),
	}
}

func (l *CustomLogger) Info(msg string) {
	l.Output(2, "[INFO]"+msg)
}

func (l *CustomLogger) Error(msg string, err ...error) {
	if len(err) > 0 && err[0] != nil {
		l.Output(2, fmt.Sprintf("[ERROR] %s: %v", msg, err[0]))
	} else {
		l.Output(2, "[ERROR]"+msg)
	}
}
