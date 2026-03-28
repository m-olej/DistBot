package utils

import (
	. "client/models"
	"fmt"
	"io"
	"log"
	"os"
	"sync"
	"time"
)

var (
	logWriter io.Writer
	logChan   chan string
	wg        sync.WaitGroup
)

const (
	defaultLogFile = "distclient.log"
	logChanBuf     = 1024
)

func LoggerInit() {
	logFilePath := CreateFile(AppDir, defaultLogFile)

	// Set up logging to the file
	f, err := os.OpenFile(logFilePath, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		panic("Error during logger initialization: " + err.Error())
	}

	logWriter = io.MultiWriter(os.Stderr, f)

	logChan = make(chan string, logChanBuf)

	wg.Add(1)
	wg.Go(func() {
		defer wg.Done()
		for msg := range logChan {
			logWriter.Write([]byte(msg + "\n"))
		}
	})
}

func NewFileLogger(prefix string, filename string) (*TailscaleLogger, error) {
	fpath := CreateFile(AppDir, filename)
	f, err := os.OpenFile(fpath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return nil, fmt.Errorf("Failed to open log file: %w", err)
	}
	return &TailscaleLogger{
		Logger: log.New(f, fmt.Sprintf("[%s] ", prefix), log.LstdFlags|log.Lmsgprefix),
		Closer: f,
	}, nil
}

func NewLogger(prefix string) func(level LogLevel, format string, v ...any) {
	return func(level LogLevel, format string, v ...any) {
		var ll LogLevel = level
		now := time.Now()
		formattedTime := fmt.Sprintf("%04d/%02d/%02d %02d:%02d:%02d",
			now.Year(),
			now.Month(),
			now.Day(),
			now.Hour(),
			now.Minute(),
			now.Second(),
		)
		logChan <- formattedTime + " " + ll.String() + ": " + "[" + prefix + "] " + fmt.Sprintf(format, v...)
	}
}

func Close() {
	close(logChan)
	wg.Wait()
}
