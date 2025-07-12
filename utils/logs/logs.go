package logs

import (
	"io"
	"log/slog"
	"os"
	"strings"
)

func ConfigurarLogger(path string, nivel string) {
	logFile, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0666)
	if err != nil {
		panic(err)
	}

	mw := io.MultiWriter(os.Stdout, logFile)

	var lvl slog.Level
	switch strings.ToUpper(nivel) {
	case "DEBUG":
		lvl = slog.LevelDebug
	case "INFO":
		lvl = slog.LevelInfo
	case "ERROR":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	handler := slog.NewTextHandler(mw, &slog.HandlerOptions{
		Level: lvl,
	})
	
	slog.SetDefault(slog.New(handler))
}
