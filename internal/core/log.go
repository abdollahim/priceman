package core

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

var (
	debugOn atomic.Bool
	fileLog *log.Logger // nil when file logging is disabled
	mu      sync.Mutex
)

// SetDebug turns stderr debug output on or off.
func SetDebug(on bool) { debugOn.Store(on) }

// SetupLogging opens the log file when enabled. Stderr is never written by
// this function; stderr output depends only on the debug flag.
func SetupLogging(lc LogConfig) (io.Closer, error) {
	if !lc.Enabled || lc.Path == "" {
		mu.Lock()
		fileLog = nil
		mu.Unlock()
		return nopCloser{}, nil
	}
	if err := os.MkdirAll(filepath.Dir(lc.Path), 0o755); err != nil {
		return nil, fmt.Errorf("create log dir: %w", err)
	}
	f, err := os.OpenFile(lc.Path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o640)
	if err != nil {
		return nil, fmt.Errorf("open log file: %w", err)
	}
	mu.Lock()
	fileLog = log.New(f, "", log.LstdFlags)
	mu.Unlock()
	return f, nil
}

// logLine writes one line to the file (if enabled) and to stderr (if debug is on
// or the line is important). Important lines are errors and status messages.
func logLine(level, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	mu.Lock()
	fl := fileLog
	mu.Unlock()
	if fl != nil {
		fl.Printf("[%s] %s", level, msg)
	}
	if level == "DEBUG" && !debugOn.Load() {
		return
	}
	if level == "DEBUG" || level == "INFO" || level == "ERROR" {
		if debugOn.Load() || level == "ERROR" {
			fmt.Fprintf(os.Stderr, "%s [%s] %s\n", time.Now().Format("2006/01/02 15:04:05"), level, msg)
		}
	}
}

// dbg writes a debug line (file and stderr, subject to the flags).
func dbg(format string, args ...any) { logLine("DEBUG", format, args...) }

// Info writes a normal status line (file always, stderr only in debug).
func Info(format string, args ...any) { logLine("INFO", format, args...) }

// Error writes an error line (file always, stderr always so failures show).
func Error(format string, args ...any) { logLine("ERROR", format, args...) }

type nopCloser struct{}

func (nopCloser) Close() error { return nil }