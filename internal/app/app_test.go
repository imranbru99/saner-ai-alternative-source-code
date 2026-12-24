package app

import (
	"fmt"
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	now := time.Date(2026, 3, 4, 10, 0, 0, 0, time.UTC) // Wednesday
	for in, want := range map[string]Item{
		"Pay the rent by friday":                       {"task", "Pay the rent", "2026-03-06", "", 30, "normal"},
		"urgent: send the offer tomorrow for 45 min":   {"task", "Send the offer", "2026-03-05", "", 45, "high"},
		"Lunch with Mila on 6 march at 12:30":          {"event", "Lunch with Mila", "2026-03-06", "12:30", 30, "normal"},
		"remind me to water the plants at 6pm":         {"reminder", "Water the plants", "2026-03-04", "18:00", 0, "normal"},
		"Design review tomorrow 3pm for 1 hour":        {"event", "Design review", "2026-03-05", "15:00", 60, "normal"},
		"note: The blue paint was too dark. Try grey.": {"note", "The blue paint was too dark. Try grey.", "", "", 0, "normal"},
		"I need to book a hotel":                       {"task", "Book a hotel", "", "", 30, "normal"},
		"dentist at 9am":                               {"event", "Dentist", "2026-03-05", "09:00", 30, "normal"},
		"Renew passport january 10":                    {"task", "Renew passport", "2027-01-10", "", 30, "normal"},
		"wednesday clean desk":                         {"task", "Clean desk", "2026-03-11", "", 30, "normal"},
	} {
		if got := Parse(in, now); got != want {
			t.Errorf("%q\n got %+v\nwant %+v", in, got, want)
		}
	}
}

func TestPieces(t *testing.T) {
	if got := Pieces("- a\n2. b; c. d\n\nnote: x. y"); fmt.Sprintf("%q", got) != `["a" "b" "c" "d" "note: x. y"]` {
		t.Errorf("%q", got)
	}
}

func TestArrange(t *testing.T) {
	jobs := []Job{{ID: 1, Minutes: 60, Title: "light"}, {ID: 2, Minutes: 60, Title: "deep", Deep: true}, {ID: 3, Minutes: 30, Title: "late", Due: "2026-03-01"}, {ID: 4, Minutes: 300, Title: "huge"}}
	bs, left := Arrange("2026-03-04", 9*60, 13*60, 10, "morning", []Block{{Start: 600, End: 660}}, jobs)
	got := ""
	for _, b := range bs {
		got += clock(b.Start) + "-" + clock(b.End) + " " + b.Title + "; "
	}
	if got != "09:00-09:30 late; 11:00-12:00 deep; " || len(left) != 2 {
		t.Error(got, left)
	}
	for i := 1; i < len(bs); i++ {
		if bs[i].Start < bs[i-1].End {
			t.Error("blocks overlap")
		}
	}
}
