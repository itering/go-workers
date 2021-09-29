package workers

import (
	"fmt"
	"io"
	"log"
)

type logger struct {
	std *log.Logger
}

func NewLogger(out io.Writer, prefix string, flag int) *logger {
	return &logger{std: log.New(out, prefix, flag)}
}

func (l *logger) Debugf(s string, i ...interface{}) {
	l.std.Printf(fmt.Sprintf("DEBUG: %s\n", s), i...)
}

func (l *logger) Infof(s string, i ...interface{}) {
	l.std.Printf(fmt.Sprintf("INFO: %s\n", s), i...)
}

func (l *logger) Warnf(s string, i ...interface{}) {
	l.std.Printf(fmt.Sprintf("WARN: %s\n", s), i...)
}

func (l *logger) Errorf(err error, s string, i ...interface{}) {
	if s == "" {
		l.std.Printf(fmt.Sprintf("ERROR: %v\n", err), i...)
	} else {
		l.std.Printf(fmt.Sprintf("ERROR: %s:%v\n", s, err), i...)
	}

}
