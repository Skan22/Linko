package main

import (
	"bufio"
	"io"
	"log"
	"os"
)

func initializeLogger(logFile string) *log.Logger {
	

	if logFile != "" {
		acessLogFile, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			log.Fatalf("failed to open log file: %v\n", err)
			
		}
		bufferedFile :=bufio.NewWriterSize(acessLogFile,8192)
		
		multiWriter := io.MultiWriter(bufferedFile, os.Stderr)

		return log.New(multiWriter, "", log.LstdFlags)

	} else {
		return (log.New(os.Stderr, "", log.LstdFlags))

	}

}
