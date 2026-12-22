package controller

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

const (
	icsTime = "20060102T150405Z"
	// icsLineOctets is the longest line RFC 5545 allows, without its line break.
	icsLineOctets = 75
)

// iCalendar writes the lịch trình as an RFC 5545 file, one event for each stop.
func iCalendar(out *usecase.ExportOutput) []byte {
	var file strings.Builder
	line := func(name, value string) { writeICSLine(&file, name+":"+value) }
	line("BEGIN", "VCALENDAR")
	line("VERSION", "2.0")
	line("PRODID", "-//HarmoTrek//Itinerary//VI")
	line("X-WR-CALNAME", icsText(out.Trip.Name))
	visits := map[string]int{}
	for _, day := range out.Plan.Days {
		for _, stop := range day.Items {
			visits[stop.PlaceID]++
			line("BEGIN", "VEVENT")
			// Neither the plan nor the position: an applied đề xuất điều chỉnh changes both, and the event must stay the same.
			line("UID", fmt.Sprintf("%s-%s-%d@harmotrek", out.Trip.ID, stop.PlaceID, visits[stop.PlaceID]))
			line("DTSTAMP", out.Now.UTC().Format(icsTime))
			line("DTSTART", stop.ArriveAt.UTC().Format(icsTime))
			// RFC 5545 refuses an end that is not after the start; without one, the event lasts no time.
			if stop.DepartAt.After(stop.ArriveAt) {
				line("DTEND", stop.DepartAt.UTC().Format(icsTime))
			}
			line("SUMMARY", icsText(stop.PlaceName))
			line("LOCATION", icsText(stop.PlaceName))
			line("GEO", fmt.Sprintf("%.6f;%.6f", stop.Lat, stop.Lon))
			line("END", "VEVENT")
		}
	}
	line("END", "VCALENDAR")
	return []byte(file.String())
}

var icsEscapes = strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\n", `\n`)

// icsText escapes a TEXT value and drops the control characters the format has no place for.
func icsText(value string) string {
	return icsEscapes.Replace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, value))
}

// writeICSLine folds a long line between letters; a continuation starts with a space, which counts.
func writeICSLine(file *strings.Builder, line string) {
	used := 0
	for _, letter := range line {
		size := utf8.RuneLen(letter)
		if used+size > icsLineOctets {
			file.WriteString("\r\n ")
			used = 1
		}
		file.WriteRune(letter)
		used += size
	}
	file.WriteString("\r\n")
}
