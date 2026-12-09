package main

import (
	"bufio"

	"log/slog"
	"os"
)

type closefunc func() error

func initializeLogger(logFile string) (*slog.Logger, closefunc, error) {

	if logFile != "" {
		accessLogFile, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			return nil, nil, err
			// log.Fatalf("failed to open log file: %v\n", err)

		}
		bufferedFile := bufio.NewWriterSize(accessLogFile, 8192)

		infoHandler := slog.NewJSONHandler(bufferedFile, &slog.HandlerOptions{Level: slog.LevelInfo})
		debugHandler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug})
		logger := slog.New(slog.NewMultiHandler(infoHandler, debugHandler))

		closeFunc := closefunc(func() error {
			err := bufferedFile.Flush()
			if err != nil {
				return err
			}
			return accessLogFile.Close()
		})

		return logger, closeFunc, nil

	} else {
		closeFunc := closefunc(func() error {
			return nil
		})

		return slog.New(slog.NewTextHandler(os.Stderr, nil)), closeFunc, nil

	}

}
