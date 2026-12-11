package log

import (
	"context"
	"io"
	"log"
	"log/slog"
	"os"

	hclog "github.com/hashicorp/go-hclog"
)

type RaftLogger struct {
	name   string
	level  slog.Level
	logger *slog.Logger
}

func NewRaftLogger(logger *slog.Logger) RaftLogger {
	return RaftLogger{
		logger: logger,
	}
}

// Debug implements [hclog.Logger].
func (l RaftLogger) Debug(msg string, args ...interface{}) {
	l.logger.Debug(msg, args...)
}

// Error implements [hclog.Logger].
func (l RaftLogger) Error(msg string, args ...interface{}) {
	l.logger.Error(msg, args...)
}

// GetLevel implements [hclog.Logger].
func (l RaftLogger) GetLevel() hclog.Level {
	// TODO: map level correctly
	return hclog.Level(l.level)
}

// ImpliedArgs implements [hclog.Logger].
func (l RaftLogger) ImpliedArgs() []interface{} {
	panic("unimplemented")
}

// Info implements [hclog.Logger].
func (l RaftLogger) Info(msg string, args ...interface{}) {
	l.logger.Info(msg, args...)
}

// IsDebug implements [hclog.Logger].
func (l RaftLogger) IsDebug() bool {
	return hclog.Level(l.level) == hclog.Debug
}

// IsError implements [hclog.Logger].
func (l RaftLogger) IsError() bool {
	return hclog.Level(l.level) == hclog.Error
}

// IsInfo implements [hclog.Logger].
func (l RaftLogger) IsInfo() bool {
	return hclog.Level(l.level) == hclog.Info
}

// IsTrace implements [hclog.Logger].
func (l RaftLogger) IsTrace() bool {
	return hclog.Level(l.level) == hclog.Trace
}

// IsWarn implements [hclog.Logger].
func (l RaftLogger) IsWarn() bool {
	return hclog.Level(l.level) == hclog.Warn
}

// Log implements [hclog.Logger].
func (l RaftLogger) Log(level hclog.Level, msg string, args ...interface{}) {
	l.logger.Log(context.Background(), slog.Level(level), msg, args...)
}

// Name implements [hclog.Logger].
func (l RaftLogger) Name() string {
	return l.name
}

// Named implements [hclog.Logger].
func (l RaftLogger) Named(name string) hclog.Logger {
	return RaftLogger{
		name:   name,
		level:  l.level,
		logger: l.logger,
	}
}

// ResetNamed implements [hclog.Logger].
func (l RaftLogger) ResetNamed(name string) hclog.Logger {
	return RaftLogger{
		level:  l.level,
		logger: l.logger,
	}
}

// SetLevel implements [hclog.Logger].
func (l RaftLogger) SetLevel(level hclog.Level) {
	l.logger.Warn("log.raft: SetLevel is not implemented")
}

// StandardLogger implements [hclog.Logger].
func (l RaftLogger) StandardLogger(opts *hclog.StandardLoggerOptions) *log.Logger {
	return log.Default()
}

// StandardWriter implements [hclog.Logger].
func (l RaftLogger) StandardWriter(opts *hclog.StandardLoggerOptions) io.Writer {
	return os.Stdout
}

// Trace implements [hclog.Logger].
func (l RaftLogger) Trace(msg string, args ...interface{}) {
	l.logger.Log(context.Background(), slog.Level(-8), msg, args...)
}

// Warn implements [hclog.Logger].
func (l RaftLogger) Warn(msg string, args ...interface{}) {
	l.logger.Warn(msg, args...)
}

// With implements [hclog.Logger].
func (l RaftLogger) With(args ...interface{}) hclog.Logger {
	l.logger.Warn("log.raft: With is not implemented")
	return l
}
