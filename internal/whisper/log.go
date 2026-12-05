//go:build whisper

package whisper

/*
#include <whisper.h>
extern void goWhisperLog(enum ggml_log_level level, char *text, void *user_data);
*/
import "C"

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"unsafe"
)

var (
	logMu  sync.Mutex
	logBuf strings.Builder
	logCtx = context.Background()
)

func init() {
	callback := C.ggml_log_callback(C.goWhisperLog)
	C.whisper_log_set(callback, nil)
	C.ggml_log_set(callback, nil)
}

func withLogContext(ctx context.Context) func() {
	logMu.Lock()
	defer logMu.Unlock()

	prev := logCtx
	logCtx = ctx

	return func() {
		logMu.Lock()
		defer logMu.Unlock()
		logCtx = prev
	}
}

//export goWhisperLog
func goWhisperLog(level C.enum_ggml_log_level, text *C.char, _ unsafe.Pointer) {
	logMu.Lock()
	defer logMu.Unlock()

	logBuf.WriteString(C.GoString(text))
	if !strings.HasSuffix(logBuf.String(), "\n") {
		return
	}

	for line := range strings.Lines(logBuf.String()) {
		if line = strings.TrimSpace(line); line != "" {
			slog.Log(logCtx, ggmlLevel(level), line, slog.String("source", "whisper.cpp"))
		}
	}

	logBuf.Reset()
}

func ggmlLevel(level C.enum_ggml_log_level) slog.Level {
	switch level {
	case C.GGML_LOG_LEVEL_ERROR:
		return slog.LevelError
	case C.GGML_LOG_LEVEL_WARN:
		return slog.LevelWarn
	default:
		return slog.LevelDebug
	}
}
