package log

import (
	"fmt"
	"log/slog"
	"os"
)

type BBoltLogger struct {
	logger *slog.Logger
}

func NewBBoltLogger(logger *slog.Logger) BBoltLogger {
	return BBoltLogger{
		logger: logger,
	}
}

// Debug implements [bbolt.Logger].
func (l BBoltLogger) Debug(v ...interface{}) {
	l.logger.Debug("", v...)
}

// Debugf implements [bbolt.Logger].
func (l BBoltLogger) Debugf(format string, v ...interface{}) {
	l.logger.Debug(fmt.Sprintf(format, v...))
}

// Error implements [bbolt.Logger].
func (l BBoltLogger) Error(v ...interface{}) {
	l.logger.Error("", v...)
}

// Errorf implements [bbolt.Logger].
func (l BBoltLogger) Errorf(format string, v ...interface{}) {
	l.logger.Error(fmt.Sprintf(format, v...))
}

// Fatal implements [bbolt.Logger].
func (l BBoltLogger) Fatal(v ...interface{}) {
	l.logger.Error("", v...)
	os.Exit(1)
}

// Fatalf implements [bbolt.Logger].
func (l BBoltLogger) Fatalf(format string, v ...interface{}) {
	l.logger.Error(fmt.Sprintf(format, v...))
	os.Exit(1)
}

// Info implements [bbolt.Logger].
func (l BBoltLogger) Info(v ...interface{}) {
	l.logger.Info("", v...)
}

// Infof implements [bbolt.Logger].
func (l BBoltLogger) Infof(format string, v ...interface{}) {
	l.logger.Info(fmt.Sprintf(format, v...))
}

// Panic implements [bbolt.Logger].
func (l BBoltLogger) Panic(v ...interface{}) {
	panic(v)
}

// Panicf implements [bbolt.Logger].
func (l BBoltLogger) Panicf(format string, v ...interface{}) {
	panic(fmt.Sprintf(format, v...))
}

// Warning implements [bbolt.Logger].
func (l BBoltLogger) Warning(v ...interface{}) {
	l.logger.Warn("", v...)
}

// Warningf implements [bbolt.Logger].
func (l BBoltLogger) Warningf(format string, v ...interface{}) {
	l.logger.Warn(fmt.Sprintf(format, v...))
}
