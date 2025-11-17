package db

import (
	"context"
	"log/slog"
	"time"

	"gorm.io/gorm/logger"
)

type SlogGormLogger struct{ l *slog.Logger }

func NewSlogGormLogger(l *slog.Logger) *SlogGormLogger { return &SlogGormLogger{l: l} }

func (s *SlogGormLogger) LogMode(level logger.LogLevel) logger.Interface { return s }

func (s *SlogGormLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	s.l.Info(msg, "data", data)
}
func (s *SlogGormLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	s.l.Warn(msg, "data", data)
}
func (s *SlogGormLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	s.l.Error(msg, "data", data)
}

func (s *SlogGormLogger) Trace(ctx context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
	sql, rows := fc()
	fields := []any{"sql", sql, "rows", rows, "duration_ms", time.Since(begin).Milliseconds()}
	if err != nil {
		s.l.Error("gorm", append(fields, "err", err)...)
	} else {
		s.l.Info("gorm", fields...)
	}
}
