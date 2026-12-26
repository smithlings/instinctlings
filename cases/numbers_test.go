// Package cases checks the arithmetic of the cases.
package cases

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"
)

// TestSlowerAnswers calculates the numbers of the case from its table of mails.
func TestSlowerAnswers(t *testing.T) {
	const dir = "06_slower_answers/"
	facts := read(t, dir+"02_gate_first_look.facts.md")
	table, err := os.ReadFile(dir + "02_gate_first_look.facts.md")
	if err != nil {
		t.Fatal(err)
	}
	rows := regexp.MustCompile(`(?m)^[a-z ]+  (\d+) +(\d+) +(\d+) +(\d+)$`).FindAllStringSubmatch(strings.ReplaceAll(string(table), "\r\n", "\n"), -1)
	if len(rows) != 4 {
		t.Fatalf("found %d rows in the table, want 4", len(rows))
	}
	// Mails, and the minutes for all of them.
	var september, october, sameSpeed struct{ mails, minutes float64 }
	for i, row := range rows {
		var n [4]float64
		for j := range n {
			n[j], _ = strconv.ParseFloat(row[j+1], 64)
		}
		september.mails += n[0]
		september.minutes += n[0] * n[1]
		october.mails += n[2]
		october.minutes += n[2] * n[3]
		sameSpeed.minutes += n[2] * n[1]
		if same := n[1] == n[3]; same != (i < 3) {
			t.Errorf("row %d: %v minutes before and %v after. Only the last kind became slower", i+1, n[1], n[3])
		}
	}
	average := func(minutes, mails float64) string { return fmt.Sprintf("%.1f", minutes/mails) }
	answers, again := read(t, dir+"06_answers.md"), read(t, dir+"10_again.md")
	for _, c := range []struct{ text, want string }{
		{read(t, dir+"01_request.md"), fmt.Sprintf("we needed %.0f minutes", september.minutes/september.mails)},
		{read(t, dir+"01_request.md"), fmt.Sprintf("In October it was %.0f.", october.minutes/october.mails)},
		{facts, fmt.Sprintf("%.0f hours in September, %.0f in October", september.minutes/60, october.minutes/60)},
		{answers, "would take " + average(sameSpeed.minutes, october.mails) + " minutes"},
		{answers, "up to " + average(october.minutes, october.mails) + ", looks real"},
		{answers, fmt.Sprintf("%.0f fewer mails", september.mails-october.mails)},
		{answers, fmt.Sprintf("about %.0f hours more work in two weeks, half of the %.0f between the two months", (september.minutes-october.minutes)/60/2, (september.minutes-october.minutes)/60)},
		{again, fmt.Sprintf("from %.0f to %.0f minutes", sameSpeed.minutes/october.mails, sameSpeed.minutes/october.mails+5)},
	} {
		if !strings.Contains(c.text, c.want) {
			t.Errorf("the text does not say %q", c.want)
		}
	}
}

// read returns a text on one line, so that it does not matter where it is
// wrapped.
func read(t *testing.T, file string) string {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for line := range strings.Lines(strings.ReplaceAll(string(data), "\r\n", "\n")) {
		b.WriteString(strings.TrimPrefix(strings.TrimSpace(line), "> ") + " ")
	}
	return b.String()
}

// TestNineOclock calculates the times of the case with the time zone data that
// comes with Go.
func TestNineOclock(t *testing.T) {
	const dir, minute = "04_nine_oclock/", "2006-01-02 15:04"
	place := func(name string) *time.Location {
		l, err := time.LoadLocation(name)
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	booked := time.Date(2024, 3, 20, 9, 0, 0, 0, time.FixedZone("Almaty in January", 6*60*60)).UTC()
	_, january := time.Date(2024, 1, 22, 12, 0, 0, 0, place("Asia/Almaty")).Zone()
	shown := booked.In(place("Asia/Almaty"))
	birthday := time.Date(1990, 5, 4, 0, 0, 0, 0, place("Europe/Vienna")).UTC()
	if january != 6*60*60 || shown.Format("15:04") != "08:00" {
		t.Errorf("Almaty: %d seconds in January, and the website shows %s", january, shown)
	}
	if text := read(t, dir+"03_gate_march.md"); !strings.Contains(text, booked.Format(minute)+" UTC") {
		t.Errorf("the table should say %s", booked)
	}
	if text := read(t, dir+"04_eight.md"); !strings.Contains(text, birthday.Format(minute)+" UTC") || !strings.Contains(text, "# It shows 8:00") {
		t.Errorf("the birthday is %s", birthday)
	}
}

// TestNights adds up the nights of the case about the duty roster.
func TestNights(t *testing.T) {
	number := func(file, line string) int {
		m := regexp.MustCompile(regexp.QuoteMeta(line) + ` +(\d+)`).FindStringSubmatch(read(t, "10_write_it_new/"+file))
		if m == nil {
			t.Fatalf("%s has no line %q", file, line)
		}
		n, _ := strconv.Atoi(m[1])
		return n
	}
	differ := number("03_nearly.md", "they say something different")
	if sum := differ + number("03_nearly.md", "both programs say the same"); sum != number("03_nearly.md", "nights") {
		t.Errorf("the nights add up to %d", sum)
	}
	const answer = "04_the_24_nights.md"
	unknown := number(answer, "a rule that Lena did not know")
	if sum := number(answer, "the new one is right") + unknown + number(answer, "nobody can say"); sum != differ || unknown != 14+5 {
		t.Errorf("the reasons add up to %d", sum)
	}
}

func TestFortyLines(t *testing.T) {
	data, err := os.ReadFile("07_zero_by_friday/03_five_lines.md")
	if err != nil {
		t.Fatal(err)
	}
	rows := regexp.MustCompile(`(?m)^\d [a-z-]+ +(\d+) `).FindAllStringSubmatch(string(data), -1)
	sum := 0
	for _, row := range rows {
		n, _ := strconv.Atoi(row[1])
		sum += n
	}
	if len(rows) != 5 || sum != 40 {
		t.Errorf("%d lines add up to %d", len(rows), sum)
	}
}
