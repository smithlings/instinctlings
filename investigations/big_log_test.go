package investigations

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const bigLog = "05_big_log/"

func logLines(t *testing.T) []string {
	t.Helper()
	return strings.Split(strings.TrimSuffix(read(t, bigLog+"code/campsite.log"), "\n"), "\n")
}

func TestLogIsWhatTheProgramMakes(t *testing.T) {
	read(t, "../tools/campsitelog/main.go") // so that go test runs again when it changes
	out, err := exec.Command("go", "run", "../tools/campsitelog").Output()
	if err != nil {
		t.Fatal(err)
	}
	if strings.ReplaceAll(string(out), "\r\n", "\n") != read(t, bigLog+"code/campsite.log") {
		t.Error("campsite.log is not what tools/campsitelog makes. Its first lines say how to make it again")
	}
}

// find returns the number of the first line with a text, and how many there are.
func find(lines []string, text string) (first, n int) {
	for i, line := range lines {
		if strings.Contains(line, text) {
			if n++; first == 0 {
				first = i + 1
			}
		}
	}
	return first, n
}

// prose is a text without its line breaks.
func prose(t *testing.T, file string) string {
	return strings.Join(strings.Fields(read(t, bigLog+file)), " ")
}

// TestLogTellsOneStory checks what the way back in the texts rests on.
func TestLogTellsOneStory(t *testing.T) {
	lines := logLines(t)
	if want := fmt.Sprintf("%d,%03d lines", len(lines)/1000, len(lines)%1000); !strings.Contains(prose(t, "01_request.md"), want) || !strings.Contains(read(t, "../guides/pieces.md"), want) {
		t.Errorf("the request and guides/pieces.md should say %s", want)
	}
	for i := 1; i < len(lines); i++ {
		if lines[i][:19] < lines[i-1][:19] {
			t.Fatalf("line %d is earlier than the one before", i+1)
		}
	}
	for text, want := range map[string]int{"keep_days": 1, "=70": 1, "CRITICAL": 4, "mains back": 4, "version 4.2": 1, "opened by hand": 1, ", 0 bytes": 1, "read, 0 cards": 1} {
		if _, n := find(lines, text); n != want {
			t.Errorf("%q stands there %d times, want %d", text, n, want)
		}
	}
	// The chain, in this order.
	last := 0
	for _, text := range []string{"keep_days", "older than 70 days: 0 removed", "ERROR", ", 0 bytes", "read, 0 cards", "ERROR barrier", "opened by hand"} {
		first, _ := find(lines, text)
		if first <= last {
			t.Errorf("%q is in line %d, too early", text, first)
		}
		last = first
	}
	cause, _ := find(lines, "keep_days")
	if quiet := lines[cause-1]; !strings.Contains(quiet, " INFO ") || strings.Contains(strings.ToLower(quiet), "error") {
		t.Errorf("the cause is not quiet: %s", quiet)
	}
	full, _ := find(lines, "no space left")
	if first, _ := find(lines[full:], "picture saved"); first > 0 {
		t.Error("a picture was saved on a full disk")
	}
	key, _ := find(lines, "opened by hand")
	if first, _ := find(lines[key:], "barrier:"); first > 0 {
		t.Error("the barrier speaks after it was opened by hand")
	}
	if _, n := find(lines, "POST /bookings failed"); !strings.Contains(prose(t, "07_side_by_side.md"), fmt.Sprintf("a booking has failed %d times", n)) {
		t.Errorf("%d bookings failed", n)
	}
	if first, _ := find(lines, "disk: /data 81."); !strings.Contains(lines[first-1], " 03:00:") {
		t.Errorf("the disk has room before anything was removed: %s", lines[first-1])
	}
	// A warning from 95 percent on.
	used := regexp.MustCompile(`^2026-07-(\d\d) (\d\d:\d\d).* disk: /data ([\d.]+) `)
	for _, line := range lines {
		m := used.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		if percent, _ := strconv.ParseFloat(m[3], 64); percent >= 95 {
			if m[1] != "10" || !strings.Contains(prose(t, "07_side_by_side.md"), "It would have come on Friday at "+m[2]+".") {
				t.Errorf("95 percent: %s", line)
			}
			break
		}
	}
}

// TestBarrierKeepsToTheList reads the log as a careful learner would. At four
// it says whose stay begins and ends. So for each card that got in or was
// closed out, one can look up whether that was right.
func TestBarrierKeepsToTheList(t *testing.T) {
	line := regexp.MustCompile(`^(2026-07-\d\d) (\S+) \w+ (guests|barrier): (?:request \d+ )?(card (\d+) (begins|ends|ok|not in the list|refused)|list for (\S+) read, (\d+) cards)`)
	type entry struct{ day, clock, card, what string }
	var log []entry
	size := map[string]int{} // cards in the list of a day
	for _, text := range logLines(t) {
		m := line.FindStringSubmatch(text)
		switch {
		case m == nil:
		case m[8] != "":
			n, _ := strconv.Atoi(m[8])
			if old, ok := size[m[7]]; ok && old != n {
				t.Errorf("two sizes for one list: %s", text)
			}
			size[m[7]] = n
			log = append(log, entry{m[7], m[2], "", "read"})
		default:
			log = append(log, entry{m[1], m[2], m[5], m[6]})
		}
	}
	// begins and ends: the day in whose list a card stands first, and no longer.
	begins, ends := map[string]string{}, map[string]string{}
	in, out := map[string]int{}, map[string]int{}
	for _, e := range log {
		switch e.what {
		case "begins":
			begins[e.card] = e.day
			in[e.day]++
		case "ends":
			ends[e.card] = e.day
			out[e.day]++
		}
	}
	good := func(card, day string) bool {
		return (begins[card] == "" || begins[card] <= day) && (ends[card] == "" || day < ends[card])
	}
	valid, opened, closed := "2026-07-07", map[string]map[string]bool{}, map[string]map[string]bool{}
	note := func(where map[string]map[string]bool, card string) {
		if where[valid] == nil {
			where[valid] = map[string]bool{}
		}
		where[valid][card] = true
	}
	refused := 0
	for _, e := range log {
		switch e.what {
		case "read":
			valid = e.day
		case "ok":
			note(opened, e.card)
			if !good(e.card, valid) || size[valid] == 0 && valid != "2026-07-07" {
				t.Errorf("card %s got in on %s at %s, and is not in the list of %s", e.card, e.day, e.clock, valid)
			}
		case "not in the list":
			refused++
			note(closed, e.card)
			if good(e.card, valid) {
				t.Errorf("card %s was closed out on %s at %s, and nothing in the log says why", e.card, e.day, e.clock)
			}
		case "refused":
			if size[valid] != 0 || !good(e.card, valid) {
				t.Errorf("card %s, refused on %s at %s: the list has %d cards", e.card, e.day, e.clock, size[valid])
			}
		}
	}
	for day, before := range map[string]string{"2026-07-08": "", "2026-07-09": "2026-07-08", "2026-07-10": "2026-07-09"} {
		if len(opened[day]) < 100 || len(opened[day]) > size[day] {
			t.Errorf("%s: %d different cards got in, the list has %d", day, len(opened[day]), size[day])
		}
		if before != "" && size[before]+in[day]-out[day] != size[day] {
			t.Errorf("%s: %d cards, %d begin and %d end, that is not %d", day, size[before], in[day], out[day], size[day])
		}
		for card := range closed[day] {
			if opened[day][card] {
				t.Errorf("%s: card %s was closed out and got in", day, card)
			}
		}
	}
	if refused < 10 {
		t.Errorf("only %d cards were closed out", refused)
	}
}

// TestLogNumbers looks up each line that the texts quote or name.
func TestLogNumbers(t *testing.T) {
	lines := logLines(t)
	at := func(n string) string {
		i, _ := strconv.Atoi(n)
		if i < 1 || i > len(lines) {
			t.Fatalf("there is no line %s", n)
		}
		return lines[i-1]
	}
	quoted, searched := 0, 0
	for _, file := range []string{"04_our_way.md", "05_further_back.md", "06_wrong_turns.md"} {
		text := read(t, bigLog+file)
		for _, m := range regexp.MustCompile(`(?m)^(\d+):(2026-.*)$`).FindAllStringSubmatch(text, -1) {
			quoted++
			if at(m[1]) != m[2] {
				t.Errorf("%s: line %s is\n%s", file, m[1], at(m[1]))
			}
		}
		for _, m := range regexp.MustCompile(`(?m)^(\S.*?)  +line (\d+)$`).FindAllStringSubmatch(text, -1) {
			searched++
			if first, _ := find(lines, m[1]); strconv.Itoa(first) != m[2] {
				t.Errorf("%s: the first hit of %q is line %d", file, m[1], first)
			}
		}
	}
	if quoted < 25 || searched != 5 {
		t.Errorf("found %d quoted lines and %d to search for", quoted, searched)
	}
	for _, name := range []struct{ file, pattern, text string }{
		{"05_further_back.md", `between line (\d+) and`, "older than 7 days"},
		{"05_further_back.md", `and line (\d+)\.`, "older than 70 days"},
		{"05_further_back.md", `Line (\d+), on Thursday`, "keep_days"},
		{"06_wrong_turns.md", `new version \(line (\d+)\)`, "barrier 4.2 installed"},
		{"06_wrong_turns.md", `cards \(line (\d+)\)`, "list for 2026-07-10 read"},
		{"06_wrong_turns.md", `tail -n \+(\d+) `, "barrier 4.2 installed"},
		{"AUTHOR.md", `the cause is line (\d+)`, "keep_days"},
		{"AUTHOR.md", `the update in line (\d+)`, "barrier 4.2 installed"},
	} {
		m := regexp.MustCompile(name.pattern).FindStringSubmatch(prose(t, name.file))
		if m == nil || !strings.Contains(at(m[1]), name.text) {
			t.Errorf("%s: %v is not the line with %q", name.file, m, name.text)
		}
	}
	// The cards that the new version of the barrier lets in.
	update, _ := find(lines, "barrier 4.2 installed")
	_, let := find(lines[update:], "ok, open")
	if !strings.Contains(prose(t, "AUTHOR.md"), fmt.Sprintf("by the %d cards after it", let)) {
		t.Errorf("AUTHOR.md: %d cards after the update", let)
	}
	if m := regexp.MustCompile(`with (\d+) cards \(line`).FindStringSubmatch(prose(t, "06_wrong_turns.md")); m == nil || !strings.Contains(strings.Join(lines, "\n"), "list for 2026-07-10 read, "+m[1]+" cards") {
		t.Errorf("06_wrong_turns.md: %v cards", m)
	}
}

// TestLogCommands runs the commands that the texts show.
func TestLogCommands(t *testing.T) {
	runCommands(t, bigLog, []string{"04_our_way.md", "05_further_back.md", "06_wrong_turns.md"}, 9)
}

// runCommands runs the commands that the texts show, and compares what they print.
func runCommands(t *testing.T, dir string, files []string, want int) {
	t.Helper()
	squeeze := func(s string) string { // uniq and wc pad their numbers differently on each system
		var lines []string
		for line := range strings.Lines(s) {
			lines = append(lines, strings.Join(strings.Fields(line), " "))
		}
		return strings.TrimSpace(strings.Join(lines, "\n"))
	}
	n := 0
	for _, file := range files {
		for _, m := range regexp.MustCompile("(?s)```\n\\$ ([^\n]+)\n(.*?)```").FindAllStringSubmatch(read(t, dir+file), -1) {
			n++
			cmd := exec.Command("bash", "-c", m[1])
			cmd.Dir = filepath.FromSlash(dir + "code")
			out, err := cmd.CombinedOutput()
			if err != nil || squeeze(string(out)) != squeeze(m[2]) {
				t.Errorf("%s: %s: %v\n%s", file, m[1], err, out)
			}
		}
	}
	if n != want {
		t.Errorf("found %d commands, want %d", n, want)
	}
}

// TestLogIsNotGivenAway reads what stands before the last gate opens.
func TestLogIsNotGivenAway(t *testing.T) {
	for _, file := range []string{"01_request.md", "02_gate_ten_minutes.md", "03_gate_backwards.md"} {
		text := strings.ToLower(read(t, bigLog+file))
		for _, word := range []string{"keep_days", "70", "disk", "space", "cleanup", "picture", "camera", "setting", "ole ", "update", "bytes", "thursday", "critical", "guests:"} {
			if strings.Contains(text, word) {
				t.Errorf("%s has the word %q", file, word)
			}
		}
	}
}
