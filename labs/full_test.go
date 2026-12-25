package labs

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestFull plays the evening in all four ways and compares it with the table in
// part 4, and with the numbers that stand in the texts.
func TestFull(t *testing.T) {
	program := filepath.Join(t.TempDir(), "soup.exe")
	if out, err := exec.Command("go", "build", "-o", program, "./03_full/code").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	number := func(row, args string) string {
		t.Helper()
		out, err := exec.Command(program, strings.Fields(args)...).CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		m := regexp.MustCompile(`(?m)^` + row + ` +(\d[\d:]*)`).FindStringSubmatch(string(out))
		if m == nil {
			t.Fatalf("%s: no line %q in:\n%s", args, row, out)
		}
		return m[1]
	}
	table, err := os.ReadFile("03_full/04_what_it_shows.md")
	if err != nil {
		t.Fatal(err)
	}
	ways := []string{"none", "40 told", "40 silent", "40 stop"}
	for _, row := range []string{"got soup", "went home hungry after waiting", "were told at once", "stood outside, nobody saw them"} {
		line := regexp.MustCompile(`(?m)^` + row + ` +(.*)$`).FindStringSubmatch(string(table))
		if line == nil {
			t.Fatalf("the table has no line %q", row)
		}
		for i, cell := range strings.Fields(line[1]) {
			if cell == "-" { // without a limit, the program does not print this line
				continue
			}
			if got := number(row, ways[i]); got != cell {
				t.Errorf("%s, %s: the program says %s, the table %s", ways[i], row, got, cell)
			}
		}
	}
	for _, c := range [][3]string{
		{"longest queue", "none", "122"}, {"longest queue", "40 stop", "40"}, {"got soup", "10 told", "208"},
		{"the counter closed at", "40 stop", "18:42"}, {"got soup", "122 told", "225"},
	} {
		if got := number(c[0], c[1]); got != c[2] {
			t.Errorf("%s, %s: %s, and the text says %s", c[1], c[0], got, c[2])
		}
	}
}
