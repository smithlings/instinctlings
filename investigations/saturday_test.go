package investigations

import (
	"strings"
	"testing"
	"time"
)

// TestSaturday counts the working days of the town office: only a form that
// arrives today helps before the hall is locked on Friday.
func TestSaturday(t *testing.T) {
	const dir = "07_saturday/"
	plan, mails := read(t, dir+"code/plan.txt"), read(t, dir+"code/mails.txt")
	request, ours := read(t, dir+"01_request.md"), strings.Join(strings.Fields(read(t, dir+"04_our_way.md")), " ")
	if !strings.Contains(request, plan) {
		t.Error("the plan in the request is not the one in code/")
	}
	next := func(day time.Time) time.Time {
		for day = day.AddDate(0, 0, 1); day.Weekday() == time.Saturday || day.Weekday() == time.Sunday; {
			day = day.AddDate(0, 0, 1)
		}
		return day
	}
	works := func(arrives time.Time) string {
		for range 3 { // three working days, and it works on the next one
			arrives = next(arrives)
		}
		return next(arrives).Format("Monday 2")
	}
	monday := time.Date(2026, 9, 14, 0, 0, 0, 0, time.UTC)
	for i, want := range []string{"Friday 18", "Monday 21", "Tuesday 22", "Wednesday 23"} {
		if got := works(monday.AddDate(0, 0, i)); got != want {
			t.Errorf("a form that arrives %d days later works from %s on, want %s", i, got, want)
		}
	}
	if monday.Weekday() != time.Monday || !strings.Contains(request, "Monday, 14 September 2026") {
		t.Error("today is not a Monday")
	}
	for text, wants := range map[string][]string{
		mails: {"three\nworking days after the day on which the form arrives", "From the next working day\non it works", "until Friday, 12:00", "Friday at 14:00", "All six of us", "You have booked the hall", "out into the yard"},
		plan:  {"Thu   internet in the hall\n", "Mon   new start page", "by 12:00 the list"},
		ours:  {"from next Wednesday on", "from Monday on", "arrive **today**"},
	} {
		for _, want := range wants {
			if !strings.Contains(text, want) {
				t.Errorf("missing %q", want)
			}
		}
	}
	for _, file := range []string{"01_request.md", "02_gate_before.md", "03_gate_back.md", "code/plan.txt"} {
		for _, word := range []string{"login", "working day", "waiting", "form", "town office"} {
			if strings.Contains(strings.ToLower(read(t, dir+file)), word) {
				t.Errorf("%s gives %q away", file, word)
			}
		}
	}
}
