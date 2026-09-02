package app

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/flamendless/ggbc/internal/config"
)

const (
	ansiReset  = "\033[0m"
	ansiDim    = "\033[2m"
	ansiBold   = "\033[1m"
	ansiCyan   = "\033[36m"
	ansiGreen  = "\033[32m"
	ansiYellow = "\033[33m"
	ansiRed    = "\033[31m"
	ansiBlue   = "\033[34m"
)

func isDevLog(cfg config.Config) bool {
	if cfg.LogFmt == config.LogFormatDev {
		return true
	}
	return cfg.Env == config.EnvDevelopment && cfg.LogFmt == config.LogFormatText
}

func usesColorTextLog(cfg config.Config) bool {
	return cfg.LogFmt == config.LogFormatDev || cfg.LogFmt == config.LogFormatText
}

func newLogger(cfg config.Config) *slog.Logger {
	var handler slog.Handler
	switch {
	case cfg.LogFmt == config.LogFormatJSON:
		handler = slog.NewJSONHandler(os.Stdout, nil)
	case usesColorTextLog(cfg):
		handler = newDevHandler(os.Stdout)
	default:
		handler = slog.NewTextHandler(os.Stdout, nil)
	}
	return slog.New(handler)
}

type devHandler struct {
	out   io.Writer
	mu    sync.Mutex
	attrs []slog.Attr
	group string
}

func newDevHandler(out io.Writer) *devHandler {
	return &devHandler{out: out}
}

func (h *devHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= slog.LevelDebug
}

func (h *devHandler) Handle(_ context.Context, r slog.Record) error {
	var b strings.Builder

	b.WriteString(ansiDim)
	b.WriteString(r.Time.Format("15:04:05"))
	b.WriteString(ansiReset)
	b.WriteByte(' ')
	b.WriteString(levelStyle(r.Level))
	b.WriteByte(' ')
	b.WriteString(ansiBold)
	b.WriteString(r.Message)
	b.WriteString(ansiReset)

	attrs := h.attrs
	r.Attrs(func(a slog.Attr) bool {
		attrs = append(attrs, a)
		return true
	})
	if r.Message == "http request" {
		if line := formatHTTPRequestColumns(attrs, h.group); line != "" {
			b.WriteString("  ")
			b.WriteString(line)
		}
	} else {
		inline, stackTrace := splitDevAttrs(attrs, h.group)
		if inline != "" {
			b.WriteString("  ")
			b.WriteString(inline)
		}
		if stackTrace != "" {
			b.WriteByte('\n')
			b.WriteString(formatDevStackTrace(stackTrace))
		}
	}

	b.WriteByte('\n')

	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := io.WriteString(h.out, b.String())
	return err
}

func (h *devHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &devHandler{
		out:   h.out,
		attrs: append(append([]slog.Attr{}, h.attrs...), attrs...),
		group: h.group,
	}
}

func (h *devHandler) WithGroup(name string) slog.Handler {
	group := name
	if h.group != "" {
		group = h.group + "." + name
	}
	return &devHandler{
		out:   h.out,
		attrs: h.attrs,
		group: group,
	}
}

func levelStyle(level slog.Level) string {
	switch {
	case level >= slog.LevelError:
		return ansiRed + "ERR" + ansiReset
	case level >= slog.LevelWarn:
		return ansiYellow + "WRN" + ansiReset
	case level >= slog.LevelInfo:
		return ansiGreen + "INF" + ansiReset
	default:
		return ansiBlue + "DBG" + ansiReset
	}
}

func formatDevAttrs(attrs []slog.Attr, group string) string {
	inline, _ := splitDevAttrs(attrs, group)
	return inline
}

func splitDevAttrs(attrs []slog.Attr, group string) (inline string, stackTrace string) {
	if len(attrs) == 0 {
		return "", ""
	}
	parts := make([]string, 0, len(attrs))
	for _, a := range attrs {
		key := a.Key
		if group != "" {
			key = group + "." + key
		}
		if key == "stack_trace" || strings.HasSuffix(key, ".stack_trace") {
			stackTrace = a.Value.String()
			continue
		}
		parts = append(parts, formatDevAttr(a, group))
	}
	return strings.Join(parts, "  "), stackTrace
}

func formatDevStackTrace(stackTrace string) string {
	lines := strings.Split(stackTrace, "\n")
	var b strings.Builder
	b.WriteString(ansiDim)
	b.WriteString("stack_trace:")
	b.WriteString(ansiReset)
	for _, line := range lines {
		b.WriteByte('\n')
		b.WriteString(ansiDim)
		b.WriteString(line)
		b.WriteString(ansiReset)
	}
	return b.String()
}

var httpRequestColumns = []string{
	"method",
	"status",
	"path",
	"duration",
	"remote_addr",
	"query",
}

func formatHTTPRequestColumns(attrs []slog.Attr, group string) string {
	idx := attrIndex(attrs, group)
	parts := make([]string, 0, len(httpRequestColumns))
	for _, key := range httpRequestColumns {
		a, ok := idx[key]
		if !ok {
			continue
		}
		parts = append(parts, formatHTTPRequestValue(key, a))
	}
	return strings.Join(parts, "  ")
}

func attrIndex(attrs []slog.Attr, group string) map[string]slog.Attr {
	idx := make(map[string]slog.Attr, len(attrs))
	for _, a := range attrs {
		key := a.Key
		if group != "" {
			key = group + "." + key
		}
		if a.Value.Kind() == slog.KindGroup {
			for k, v := range attrIndex(a.Value.Group(), key) {
				idx[k] = v
			}
			continue
		}
		idx[key] = a
		if i := strings.LastIndex(key, "."); i >= 0 {
			idx[key[i+1:]] = a
		}
	}
	return idx
}

func formatHTTPRequestValue(key string, a slog.Attr) string {
	if styled := styleDevValue(key, a.Value); styled != "" {
		return styled
	}
	return a.Value.String()
}

func formatDevAttr(a slog.Attr, group string) string {
	key := a.Key
	if group != "" {
		key = group + "." + key
	}
	switch a.Value.Kind() {
	case slog.KindGroup:
		return formatDevAttrs(a.Value.Group(), key)
	default:
		val := a.Value.String()
		if styled := styleDevValue(key, a.Value); styled != "" {
			return ansiDim + key + ansiReset + "=" + styled
		}
		return ansiDim + key + "=" + val + ansiReset
	}
}

func styleDevValue(key string, v slog.Value) string {
	shortKey := key
	if i := strings.LastIndex(key, "."); i >= 0 {
		shortKey = key[i+1:]
	}

	switch shortKey {
	case "method":
		return methodStyle(v.String())
	case "status":
		return statusStyle(slogInt(v))
	default:
		return ""
	}
}

func methodStyle(method string) string {
	var color string
	switch method {
	case http.MethodGet, http.MethodHead:
		color = ansiCyan
	case http.MethodPost:
		color = ansiGreen
	case http.MethodPut, http.MethodPatch:
		color = ansiYellow
	case http.MethodDelete:
		color = ansiRed
	case http.MethodOptions:
		color = ansiBlue
	default:
		return ansiDim + method + ansiReset
	}
	return color + method + ansiReset
}

func statusStyle(code int) string {
	if code == 0 {
		return ansiDim + "0" + ansiReset
	}

	var color string
	switch {
	case code >= http.StatusInternalServerError:
		color = ansiRed
	case code >= http.StatusBadRequest:
		color = ansiYellow
	case code >= http.StatusMultipleChoices:
		color = ansiCyan
	case code >= http.StatusOK:
		color = ansiGreen
	default:
		return ansiDim + strconv.Itoa(code) + ansiReset
	}
	return color + strconv.Itoa(code) + ansiReset
}

func slogInt(v slog.Value) int {
	switch v.Kind() {
	case slog.KindInt64:
		return int(v.Int64())
	default:
		n, _ := strconv.Atoi(v.String())
		return n
	}
}

func listenURL(cfg config.Config) string {
	return cfg.HTTPBaseURL()
}

func writeStdout(format string, args ...any) {
	_, _ = fmt.Fprintf(os.Stdout, format, args...)
}

func printDevListening(cfg config.Config) {
	writeStdout(" %s→ Listening on %s%s\n\n", ansiGreen, listenURL(cfg), ansiReset)
}
