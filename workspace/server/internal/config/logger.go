package config

import (
	"io"
	"os"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/rs/zerolog"
)

// NewLogger builds the application logger. Development gets the colored console
// format (as in Online-judge); other environments get JSON lines for log shipping.
// The logger is injected from main, never read from a global.
func NewLogger(cfg Config) zerolog.Logger {
	var out io.Writer = os.Stderr
	if cfg.IsDevelopment() {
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
	lvl, err := zerolog.ParseLevel(cfg.Log.Level)
	if err != nil || cfg.Log.Level == "" {
		lvl = zerolog.InfoLevel
	}
	return zerolog.New(out).Level(lvl).With().Timestamp().Caller().Logger()
}
