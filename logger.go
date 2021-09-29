package workers

import (
	"fmt"
	"log"
	"os"
)

type stdLogger struct {
	stdout *log.Logger
	stderr *log.Logger
}

func NewLogger(prefix string, flag int) *stdLogger {
	return &stdLogger{
		stdout: log.New(os.Stdout, prefix, flag),
		stderr: log.New(os.Stderr, prefix, flag),
	}
}

func (l *stdLogger) Debugf(s string, i ...interface{}) {
	l.stdout.Printf(fmt.Sprintf("DEBUG: %s\n", s), i...)
}

func (l *stdLogger) Infof(s string, i ...interface{}) {
	l.stdout.Printf(fmt.Sprintf("INFO: %s\n", s), i...)
}

func (l *stdLogger) Warnf(s string, i ...interface{}) {
	l.stderr.Printf(fmt.Sprintf("WARN: %s\n", s), i...)
}

func (l *stdLogger) Errorf(err error, s string, i ...interface{}) {
	if s == "" {
		l.stderr.Printf(fmt.Sprintf("ERROR: %v\n", err), i...)
	} else {
		l.stderr.Printf(fmt.Sprintf("ERROR: %s:%v\n", s, err), i...)
	}

}
