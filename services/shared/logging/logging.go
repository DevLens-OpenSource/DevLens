// Package logging provides a small structured JSON logger used by all services.
package logging

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

// Level is a log severity.
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

func (l Level) String() string {
	switch l {
	case LevelDebug:
		return "debug"
	case LevelInfo:
		return "info"
	case LevelWarn:
		return "warn"
	case LevelError:
		return "error"
	default:
		return "unknown"
	}
}

// ParseLevel parses a level name.
func ParseLevel(s string) Level {
	switch s {
	case "debug":
		return LevelDebug
	case "warn", "warning":
		return LevelWarn
	case "error":
		return LevelError
	default:
		return LevelInfo
	}
}

// Logger writes JSON lines to an io.Writer (default: stderr).
type Logger struct {
	mu    sync.Mutex
	level Level
	w    writerFunc
}

type writerFunc func(b []byte) (int, error)

// New creates a logger at the given level.
func New(level Level) *Logger {
	return &Logger{level: level, w: os.Stderr.Write}
}

// WithSink replaces the output sink (used in tests).
func (l *Logger) WithSink(w writerFunc) *Logger {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.w = w
	return l
}

func (l *Logger) log(lv Level, msg string, kv map[string]any) {
	if lv < l.level {
		return
	}
	fields := make(map[string]any, len(kv)+4)
	for k, v := range kv {
		fields[k] = v
	}
	fields["ts"] = time.Now().UTC().Format(time.RFC3339Nano)
	fields["level"] = lv.String()
	fields["msg"] = msg
	b, err := marshalJSON(fields)
	if err != nil {
		b = []byte(fmt.Sprintf(`{"level":"error","msg":%q,"marshal_error":%q}`, msg, err.Error()))
	}
	b = append(b, '\n')
	l.mu.Lock()
	defer l.mu.Unlock()
	l.w(b)
}

// Debug logs at debug level.
func (l *Logger) Debug(msg string, kv ...any) { l.log(LevelDebug, msg, toMap(kv)) }

// Info logs at info level.
func (l *Logger) Info(msg string, kv ...any) { l.log(LevelInfo, msg, toMap(kv)) }

// Warn logs at warn level.
func (l *Logger) Warn(msg string, kv ...any) { l.log(LevelWarn, msg, toMap(kv)) }

// Error logs at error level.
func (l *Logger) Error(msg string, kv ...any) { l.log(LevelError, msg, toMap(kv)) }

func toMap(kv []any) map[string]any {
	m := make(map[string]any, len(kv)/2)
	for i := 0; i+1 < len(kv); i += 2 {
		k, ok := kv[i].(string)
		if !ok {
			continue
		}
		m[k] = kv[i+1]
	}
	return m
}

func marshalJSON(v any) ([]byte, error) {
	return json.Marshal(v)
}
