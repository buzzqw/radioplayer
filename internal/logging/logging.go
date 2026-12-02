package logging

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/buzzqw/radioplayer/internal/config"
)

const (
	maxLogBytes = 5 * 1024 * 1024
	backupCount = 3
)

// Logger provides thread-safe rotating file logging and optional console error output.
type Logger struct {
	mu             sync.Mutex
	logFile        string
	fileEnabled    bool
	consoleEnabled bool
	file           *os.File
	currentSize    int64
}

var defaultLogger = New(filepath.Join(config.GetConfigDir(), "radioplayer.log"))

// Default returns the global RadioPlayer logger.
func Default() *Logger {
	return defaultLogger
}

// New creates a Logger targeting the specified file path.
func New(logFile string) *Logger {
	return &Logger{
		logFile:        logFile,
		fileEnabled:    false,
		consoleEnabled: true,
	}
}

// EnableFileLogging enables debug+ logging to the rotating log file.
func (l *Logger) EnableFileLogging() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.fileEnabled = true
	log.SetOutput(&stdLogBridge{logger: l})
}

// DisableFileLogging disables file logging.
func (l *Logger) DisableFileLogging() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.fileEnabled = false
	if l.file != nil {
		_ = l.file.Close()
		l.file = nil
	}
	if !l.consoleEnabled {
		log.SetOutput(io.Discard)
	}
}

// SetConsoleLogging enables or disables ERROR output to stderr.
// When TUI is active, disable console logging to avoid screen corruption.
func (l *Logger) SetConsoleLogging(enabled bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.consoleEnabled = enabled
	if !enabled && !l.fileEnabled {
		log.SetOutput(io.Discard)
	} else if enabled {
		log.SetOutput(os.Stderr)
	}
}

// Close closes any open log file handle.
func (l *Logger) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file != nil {
		_ = l.file.Close()
		l.file = nil
	}
}

func (l *Logger) ensureFile() error {
	if l.file != nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(l.logFile), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(l.logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	info, err := f.Stat()
	if err == nil {
		l.currentSize = info.Size()
	}
	l.file = f
	return nil
}

func (l *Logger) rotateIfNeeded(incoming int) {
	if l.currentSize+int64(incoming) <= maxLogBytes {
		return
	}
	if l.file != nil {
		_ = l.file.Close()
		l.file = nil
	}
	for i := backupCount; i >= 1; i-- {
		dst := fmt.Sprintf("%s.%d", l.logFile, i)
		src := l.logFile
		if i > 1 {
			src = fmt.Sprintf("%s.%d", l.logFile, i-1)
		}
		if _, err := os.Stat(src); err == nil {
			_ = os.Remove(dst)
			_ = os.Rename(src, dst)
		}
	}
	l.currentSize = 0
}

func (l *Logger) write(level, format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()

	wantFile := l.fileEnabled
	wantConsole := l.consoleEnabled && level == "ERROR"
	if !wantFile && !wantConsole {
		return
	}

	caller := "unknown:0"
	if pc, _, line, ok := runtime.Caller(2); ok {
		fn := runtime.FuncForPC(pc)
		name := "unknown"
		if fn != nil {
			name = filepath.Base(fn.Name())
		}
		caller = fmt.Sprintf("%s:%d", name, line)
	}

	msg := fmt.Sprintf(format, args...)
	ts := time.Now().Format("2006-01-02 15:04:05,000")
	line := fmt.Sprintf("%s - RadioPlayer - %s - %s - %s\n", ts, level, caller, msg)

	if wantConsole {
		_, _ = fmt.Fprint(os.Stderr, line)
	}

	if wantFile {
		if err := l.ensureFile(); err == nil {
			l.rotateIfNeeded(len(line))
			if err := l.ensureFile(); err == nil {
				n, _ := l.file.WriteString(line)
				l.currentSize += int64(n)
			}
		}
	}
}

func (l *Logger) Debug(format string, args ...any) { l.write("DEBUG", format, args...) }
func (l *Logger) Info(format string, args ...any)  { l.write("INFO", format, args...) }
func (l *Logger) Warn(format string, args ...any)  { l.write("WARNING", format, args...) }
func (l *Logger) Error(format string, args ...any) { l.write("ERROR", format, args...) }

type stdLogBridge struct {
	logger *Logger
}

func (b *stdLogBridge) Write(p []byte) (int, error) {
	b.logger.Debug("%s", string(p))
	return len(p), nil
}
