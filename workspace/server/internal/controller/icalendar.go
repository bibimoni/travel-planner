package controller

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/usecase"
)

const (
	icsTime = "20060102T150405Z"
	icsDate = "20060102"
	// icsLineOctets is the longest line RFC 5545 allows, without its line break.
	icsLineOctets = 75
)

// iCalendar writes the lịch trình as an RFC 5545 file, one event for each stop, and a cancelled one for each stop
// that only an earlier lịch trình had: an importing calendar would otherwise keep it.
func iCalendar(out *usecase.ExportOutput) []byte {
	var file strings.Builder
	line := func(name, value string) { writeICSLine(&file, name+":"+value) }
	line("BEGIN", "VCALENDAR")
	line("VERSION", "2.0")
	line("PRODID", "-//HarmoTrek//Itinerary//VI")
	line("X-WR-CALNAME", icsText(out.Trip.Name))
	written := map[string]bool{}
	event := func(uid string, cancelled bool, fields func()) {
		if written[uid] {
			return
		}
		written[uid] = true
		line("BEGIN", "VEVENT")
		line("UID", uid)
		line("DTSTAMP", out.Now.UTC().Format(icsTime))
		// Grows with every applied đề xuất, so that a calendar takes the newer file's word.
		line("SEQUENCE", strconv.Itoa(len(out.Replaced)))
		if cancelled {
			line("STATUS", "CANCELLED")
		}
		fields()
		line("END", "VEVENT")
	}
	events := func(plan model.Plan, cancelled bool) {
		visits := map[string]int{}
		for _, day := range plan.Days {
			for index, stop := range day.Items {
				visits[stop.PlaceID]++
				// Neither the plan nor the position: an applied đề xuất điều chỉnh changes both, and the event must stay the same.
				event(fmt.Sprintf("%s-%s-%d@harmotrek", out.Trip.ID, stop.PlaceID, visits[stop.PlaceID]), cancelled, func() {
					line("DTSTART", stop.ArriveAt.UTC().Format(icsTime))
					// RFC 5545 refuses an end that is not after the start; without one, the event lasts no time.
					if stop.DepartAt.After(stop.ArriveAt) {
						line("DTEND", stop.DepartAt.UTC().Format(icsTime))
					}
					line("SUMMARY", icsText(stop.PlaceName))
					line("LOCATION", icsText(stop.PlaceName))
					var notes []string
					if stop.HoursUnknown {
						notes = append(notes, "Giờ mở cửa: chưa rõ")
					}
					if stop.FeeUnknown {
						notes = append(notes, "Phí vào cửa: chưa rõ")
					}
					if stop.Travel != nil {
						notes = append(notes, "Đến đây: "+stop.Travel.Text())
					}
					if day.Return != nil && index == len(day.Items)-1 {
						notes = append(notes, "Về khách sạn: "+day.Return.Text())
					}
					if len(notes) > 0 {
						line("DESCRIPTION", icsText(strings.Join(notes, "\n")))
					}
					line("GEO", fmt.Sprintf("%.6f;%.6f", stop.Lat, stop.Lon))
				})
			}
		}
		if plan.Outline == nil {
			return
		}
		wholeDay := func(day int) { line("DTSTART;VALUE=DATE", plan.StartDate.AddDate(0, 0, day-1).Format(icsDate)) }
		for index, transfer := range plan.Outline.Transfers {
			if transfer.None() {
				continue
			}
			// The times are in it: another flight on the same way is another event.
			uid := fmt.Sprintf("%s-transfer-%s-%s", out.Trip.ID, transfer.FromID, transfer.ToID)
			first, _ := plan.Outline.Range(index + 1)
			if transfer.Booked() {
				uid += transfer.DepartAt.UTC().Format("-" + icsTime)
			} else {
				uid += fmt.Sprintf("-%d", first)
			}
			event(uid+"@harmotrek", cancelled, func() {
				if transfer.Booked() {
					line("DTSTART", transfer.DepartAt.UTC().Format(icsTime))
					line("DTEND", transfer.ArriveAt.UTC().Format(icsTime))
				} else {
					wholeDay(first)
					line("DESCRIPTION", icsText(transfer.TypicalText()))
				}
				line("SUMMARY", icsText(transfer.Name()))
			})
		}
		for day := 1; day <= plan.Outline.DayCount(); day++ {
			if !plan.Outline.RestDay(day) {
				continue
			}
			event(fmt.Sprintf("%s-rest-%s@harmotrek", out.Trip.ID, plan.StartDate.AddDate(0, 0, day-1).Format(icsDate)), cancelled, func() {
				wholeDay(day)
				line("SUMMARY", icsText("Ngày nghỉ ở "+plan.Outline.Stays[plan.Outline.StayOn(day)].Destination))
			})
		}
	}
	events(out.Plan, false)
	for _, plan := range slices.Backward(out.Replaced) {
		events(plan, true)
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
