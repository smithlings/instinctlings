package labs

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestCalmDay plays the afternoon in the ways that part 5 lists, and compares
// the end with its table.
func TestCalmDay(t *testing.T) {
	program := filepath.Join(t.TempDir(), "afternoon.exe")
	if out, err := exec.Command("go", "build", "-o", program, "./05_calm_day/code").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	play := func(steps ...string) string {
		t.Helper()
		cmd := exec.Command(program)
		cmd.Stdin = strings.NewReader(strings.Join(steps, "\n") + "\ndone\n")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return string(out)
	}
	text, err := os.ReadFile("05_calm_day/05_what_happened.md")
	if err != nil {
		t.Fatal(err)
	}
	for start, steps := range map[string][]string{
		"switch it off":                                  {"off"},
		"make a new one, then switch it off":             {"new", "off"},
		"ask Sami, look at the code and the mails first": {"ask sami", "look code", "look mails", "off"},
		"clean the history of the code first":            {"clean", "off"},
	} {
		out := play(steps...)
		got := regexp.MustCompile(`worked until (\d\d:\d\d)\. The stranger has sent (\d+) mails`).FindStringSubmatch(out)
		row := regexp.MustCompile(`(?m)^` + start + ` +(\d\d:\d\d) +(\d+)\r?$`).FindStringSubmatch(string(text))
		if got == nil || row == nil || got[1] != row[1] || got[2] != row[2] {
			t.Errorf("%s: the program says %v, the text %v\n%s", start, got, row, out)
		}
	}
	whole := play("off", "new", "put shop", "look mails", "put reminders", "tell ada", "look mails")
	for _, want := range []string{"21 of our own mails came late.", "from our own reminders", "The reminders go out again"} {
		if !strings.Contains(whole, want) {
			t.Errorf("missing %q in:\n%s", want, whole)
		}
	}
	for _, unwanted := range []string{"Nobody has reminded them", "Ada hears", "Ada does not", "lost"} {
		if strings.Contains(whole, unwanted) {
			t.Errorf("%q in:\n%s", unwanted, whole)
		}
	}
	// After two hours without a key, the shop loses mails, as part 1 says.
	late := play("off", "clean", "clean", "clean", "clean", "clean", "new", "put shop")
	if !strings.Contains(late, "360 of our own mails came late") || !strings.Contains(late, "36 of our own mails are lost") || !strings.Contains(late, "Ada does not know about it yet") {
		t.Errorf("wrong end:\n%s", late)
	}
	if out := play("new"); !strings.Contains(out, "that is the limit") || !strings.Contains(out, "it will be 2190 at 18:00") {
		t.Errorf("wrong end:\n%s", out)
	}
}
