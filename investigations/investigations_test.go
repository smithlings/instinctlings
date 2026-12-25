// Package investigations checks the files and numbers that the texts rely on.
package investigations

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func read(t *testing.T, file string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.FromSlash(file))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

// TestEndpoints compares the list of Jonas with the calls of the week.
func TestEndpoints(t *testing.T) {
	list := read(t, "02_endpoints/code/endpoints.md")
	if list != read(t, "03_docx/code/endpoints.md") {
		t.Error("02_endpoints and 03_docx have different lists")
	}
	if n := len(regexp.MustCompile(`(?m)^\| \d+ \|`).FindAllString(list, -1)); n != 11 {
		t.Errorf("the list has %d endpoints, the texts say 11", n)
	}
	calls := read(t, "02_endpoints/code/calls.txt")
	asked := regexp.MustCompile(`(?m)^ *(\d+)  ((?:GET|POST|DELETE) [^ ?]+)`).FindAllStringSubmatch(calls, -1)
	if len(asked) != 9 {
		t.Fatalf("found %d lines in calls.txt, want 9", len(asked))
	}
	for _, call := range asked {
		if !strings.Contains(list, "| "+call[2]) {
			t.Errorf("%s is not in the list", call[2])
		}
	}
	for _, line := range []string{"10080  GET /health", " 2016  GET /v1/tools", "    7  GET /reminders/send"} { // 7 days, every minute, every 5 minutes, once
		if !strings.Contains(calls, line) {
			t.Errorf("calls.txt has no line %q", line)
		}
	}
	for _, never := range []string{"/year/close", "DELETE"} {
		if strings.Contains(calls, never) {
			t.Errorf("%s is in calls.txt, and the text says that nobody asked for it", never)
		}
	}
}

// TestPlaces counts the points of part 5, because part 4 names their number.
func TestPlaces(t *testing.T) {
	points := strings.Count(read(t, "02_endpoints/05_what_we_saw.md"), "\n- **")
	if points != 10 || !strings.Contains(read(t, "02_endpoints/04_our_side.md"), "at ten places") {
		t.Errorf("part 5 has %d points, part 4 should say the same", points)
	}
}

func TestSavedAnswers(t *testing.T) {
	files, err := filepath.Glob("02_endpoints/code/answers/*.json")
	if err != nil || len(files) != 7 {
		t.Fatalf("found %d answers, want 7: %v", len(files), err)
	}
	for _, file := range files {
		if !json.Valid([]byte(read(t, file))) {
			t.Errorf("%s is not JSON", file)
		}
	}
	live, test := read(t, "02_endpoints/code/answers/11_health_live.json"), read(t, "02_endpoints/code/answers/11_health_test.json")
	if strings.Replace(live, `"live"`, `"test"`, 1) != test {
		t.Error("the two systems should differ in their name only")
	}
}

func TestBackup(t *testing.T) {
	text := read(t, "04_backup/05_tuesday.md")
	deleted, today := time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	if days := today.Sub(deleted).Hours() / 24; days != 49 || !strings.Contains(text, "49 days ago") {
		t.Errorf("it is %v days", days)
	}
	if today.Weekday() != time.Tuesday || !strings.HasPrefix(text, "# Tuesday, 22 December") {
		t.Error("the day of the week is wrong")
	}
}
