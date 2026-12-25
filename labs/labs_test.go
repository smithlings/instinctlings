// Package labs runs the commands that the texts of the labs show, and compares
// their output with the text.
package labs

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// block is one command of a text, and the output that the text shows for it.
// A command in a comment such as <!-- test: rm x --> has no output to compare:
// the text tells the learner to do that by hand.
type block struct {
	file, command, want string
	silent              bool
}

func blocks(t *testing.T, lab string) []block {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(lab, "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	var found []block
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		inside, current := false, -1
		for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
			command, isCommand := strings.CutPrefix(line, "$ ")
			hidden, isHidden := strings.CutPrefix(line, "<!-- test: ")
			switch {
			case strings.HasPrefix(line, "```"):
				inside, current = !inside, -1
			case isHidden:
				found = append(found, block{file: file, command: strings.TrimSuffix(hidden, " -->"), silent: true})
			case inside && isCommand:
				found = append(found, block{file: file, command: command})
				current = len(found) - 1
			case inside && current >= 0:
				found[current].want += line + "\n"
			}
		}
	}
	return found
}

func runBlocks(t *testing.T, lab, dir string, min int) {
	t.Helper()
	all := blocks(t, lab)
	if len(all) < min {
		t.Fatalf("found %d commands in the texts, want at least %d", len(all), min)
	}
	for _, b := range all {
		out, err := command(dir, b.command)
		if err != nil {
			t.Fatalf("%s: %s: %v\n%s", b.file, b.command, err, out)
		}
		if !b.silent && trim(out) != trim(b.want) {
			t.Errorf("%s: %s\nprints:\n%s\nthe text says:\n%s", b.file, b.command, trim(out), trim(b.want))
		}
	}
}

func command(dir, line string) (string, error) {
	cmd := exec.Command("bash", "-c", line)
	cmd.Dir = dir
	for _, v := range os.Environ() {
		if !strings.HasPrefix(v, "GIT_") {
			cmd.Env = append(cmd.Env, v)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_PAGER=cat")
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func trim(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " ")
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n")
}

func TestStrangeLine(t *testing.T) {
	temp := t.TempDir()
	build := exec.Command("go", "run", "./04_strange_line/code")
	build.Env = append(os.Environ(), "TMPDIR="+temp, "TMP="+temp, "TEMP="+temp)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	repos, _ := filepath.Glob(filepath.Join(temp, "strange-line-*", "prices"))
	if len(repos) != 1 {
		t.Fatalf("built %q, want one folder", repos)
	}
	runBlocks(t, "04_strange_line", repos[0], 8)

	// The test run that Femi made: green, and still not the same.
	before, err := command(repos[0], "../till")
	if err != nil {
		t.Fatal(err)
	}
	after, err := command(repos[0], "sed -i.bak -e /wait_minutes/d -e /first_line/d -e /round_prices/d config/export.conf && ../till")
	if err != nil {
		t.Fatal(err)
	}
	for _, out := range []string{before, after} {
		if !strings.Contains(out, "4 of 4 products have a price") {
			t.Errorf("not green:\n%s", out)
		}
	}
	for _, change := range [][2]string{{"02:50", "02:10"}, {"12.99", "13.00"}, {"7.89", "7.90"}} {
		if !strings.Contains(before, change[0]) || !strings.Contains(after, change[1]) {
			t.Errorf("want %s before and %s after:\n%s\n%s", change[0], change[1], before, after)
		}
	}
}
