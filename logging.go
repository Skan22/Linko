package main

import (
	"io"
	"log"
	"os"
)

func initializeLogger() *log.Logger {
	logFile := os.Getenv("LINKO_LOG_FILE")

	if logFile != "" {
		acessLogFile, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			log.Fatalf("failed to open log file: %v\n", err)
			os.Exit(1)
		}

		multiWriter := io.MultiWriter(acessLogFile, os.Stderr)
		return log.New(multiWriter, "", log.LstdFlags)

	} else {
		return log.New(os.Stderr, "", log.LstdFlags)

	}

}
