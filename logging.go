package main

import (
	"bufio"
	"io"
	"log"
	"os"
)

type closefunc func() error

func initializeLogger(logFile string) (*log.Logger, closefunc, error) {

	if logFile != "" {
		accessLogFile, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			return nil, nil, err
			// log.Fatalf("failed to open log file: %v\n", err)

		}
		bufferedFile := bufio.NewWriterSize(accessLogFile, 8192)

		multiWriter := io.MultiWriter(bufferedFile, os.Stderr)
		logger := log.New(multiWriter, "", log.LstdFlags)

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

		return (log.New(os.Stderr, "", log.LstdFlags)), closeFunc, nil

	}

}
