package seed

import "testing"

func TestNeedsHoldBack(t *testing.T) {
	proper := "Bảo tàng Văn hóa"
	for _, tc := range []struct {
		name  string
		place Place
		want  bool
	}{
		{"proper name with wikidata", Place{Name: proper, Wikidata: "Q1"}, false},
		{"proper name with official fact source", Place{Name: "Bảo tàng Đà Nẵng", Hours: HoursFact{Source: "https://example.gov.vn"}}, false},
		{"uppercase generic one-word name even with a link", Place{Name: "Voi", Website: "https://example.vn"}, true},
		{"lowercase name even with a link", Place{Name: "fpt", Website: "https://example.vn"}, true},
		{"proper name without any source", Place{Name: proper}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := needsHoldBack(tc.place); got != tc.want {
				t.Fatalf("needsHoldBack(%+v) = %v, want %v", tc.place, got, tc.want)
			}
		})
	}
}

func TestBuildPlaceRefusesPreparedHoursWithoutWeekdays(t *testing.T) {
	_, err := buildPlace(rawPlace{
		OSMID: "node/9", Name: "Một bảo tàng", Lat: 21, Lon: 105,
		Destination: "Hà Nội", Province: "Hà Nội", Category: "history", Kind: "museum",
		Hours: HoursFact{State: "prepared", Source: "https://example.vn", CheckedOn: "2026-12-23"},
		Fee:   FeeFact{State: "unknown"},
	}, false)
	if err == nil {
		t.Fatal("prepared hours without a weekday window must be refused")
	}
}
