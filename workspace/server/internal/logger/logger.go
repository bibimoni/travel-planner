// Package logger holds the app logger as a singleton; read it anywhere with Get(ctx).
package logger

import (
	"context"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/fatih/color"
	"github.com/rs/zerolog"
)

var (
	once sync.Once
	app  zerolog.Logger
)

// Init builds the app logger once; later calls are no-ops. Development gets colored console output, else JSON lines.
func Init(level string, development bool) {
	once.Do(func() {
		app = build(level, development)
		zerolog.DefaultContextLogger = &app
	})
}

// Get returns the request-scoped logger in ctx, else the app logger (silent before Init).
func Get(ctx context.Context) *zerolog.Logger { return zerolog.Ctx(ctx) }

// WithContext returns ctx carrying l, so Get(ctx) returns l further down the call chain.
func WithContext(ctx context.Context, l zerolog.Logger) context.Context { return l.WithContext(ctx) }

func build(level string, development bool) zerolog.Logger {
	var out io.Writer = os.Stderr
	if development {
		out = zerolog.ConsoleWriter{
			Out:        os.Stderr,
			TimeFormat: time.RFC3339,
			FormatLevel: func(i any) string {
				lvl := strings.ToUpper(strings.Trim(i.(string), "[]"))
				if len(lvl) > 3 {
					lvl = lvl[:3]
				}
				switch lvl {
				case "INF":
					return color.New(color.FgGreen, color.Bold).Sprintf("[%s]", lvl)
				case "WAR":
					return color.New(color.FgYellow, color.Bold).Sprint("[WRN]")
				case "ERR", "FAT", "PAN":
					return color.New(color.FgRed, color.Bold).Sprintf("[%s]", lvl)
				default:
					return color.New(color.Bold).Sprintf("[%s]", lvl)
				}
			},
			FormatTimestamp: func(i any) string { return color.New(color.FgCyan).Sprint(i) },
			FormatCaller:    func(i any) string { return color.New(color.FgMagenta).Sprintf("[%s]", i) },
		}
	}
	lvl, err := zerolog.ParseLevel(level)
	if err != nil || level == "" {
		lvl = zerolog.InfoLevel
	}
	return zerolog.New(out).Level(lvl).With().Timestamp().Caller().Logger()
}
