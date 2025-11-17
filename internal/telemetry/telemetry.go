package telemetry

import (
	"log/slog"
	"os"
)

type Telemetry struct {
	Logger *slog.Logger
}

func Init() (Telemetry, func(), error) {
	file, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o666)
	if err != nil {
		return Telemetry{}, func() {}, err
	}
	handler := slog.NewJSONHandler(file, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(handler)
	cleanup := func() {
		_ = file.Close()
	}
	return Telemetry{Logger: logger}, cleanup, nil
}
