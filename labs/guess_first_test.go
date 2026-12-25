package labs

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// desk is the parcel program in one language, and how to repair it there.
type desk struct {
	name, file, run string
	comment         string    // the start of a comment
	zero, add       string    // the line in describe that sets kilos to 0, and the line in add
	forget          [2]string // the other repair: never remember the number
}

var desks = []desk{
	{
		"Go", "go/main.go", "go run ./go", "//",
		"\tb.kilos = 0\n", "\tb.things = append(b.things, thing)\n",
		[2]string{"\tif b.kilos == 0 {\n", "\tb.kilos = 0\n\t{\n"},
	},
	{
		"TypeScript", "typescript/desk.ts", "node typescript/desk.ts", "//",
		"\t\tthis.kilos = 0;\n", "\t\tthis.things.push(thing);\n",
		[2]string{"if (this.kilos === 0) {\n", "this.kilos = 0;\n\t\t{\n"},
	},
	{
		"Python", "python/desk.py", "python3 python/desk.py", "#",
		"\n        self.kilos = 0\n", "        self.things.append(thing)\n",
		[2]string{"if self.kilos == 0:\n", "if True:\n"},
	},
	{
		"Java", "java/Desk.java", "java java/Desk.java", "//",
		"        kilos = 0;\n", "        things.add(thing);\n",
		[2]string{"if (kilos == 0) {\n", "kilos = 0;\n        {\n"},
	},
}

// deskCopy is the learner's copy of the programs, in a module as in the course.
func deskCopy(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module course\n\ngo 1.27\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code := filepath.Join(root, "code")
	if err := os.CopyFS(code, os.DirFS("02_guess_first/code")); err != nil {
		t.Fatal(err)
	}
	return code
}

func change(t *testing.T, file string, changes ...[2]string) {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, c := range changes {
		if strings.Count(text, c[0]) != 1 {
			t.Fatalf("%s has %q %d times, want once", file, c[0], strings.Count(text, c[0]))
		}
		text = strings.Replace(text, c[0], c[1], 1)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestGuessFirstText(t *testing.T) {
	runBlocks(t, "02_guess_first", deskCopy(t), 6)
}

// TestDesks holds all four programs to what the text says about each of them.
func TestDesks(t *testing.T) {
	look, err := os.ReadFile("02_guess_first/03_look.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range desks {
		t.Run(d.name, func(t *testing.T) {
			if _, err := exec.LookPath(strings.Fields(d.run)[0]); err != nil {
				t.Skip(d.name + " is not installed")
			}

			expect := func(dir, args, want string) {
				t.Helper()
				out, err := command(dir, strings.Replace(args, "desk", d.run, 1))
				if got := strings.ReplaceAll(trim(out), "\n", "; "); err != nil || got != want {
					t.Errorf("%s: %v\ngot  %s\nwant %s", args, err, got, want)
				}
			}
			dir := deskCopy(t)
			expect(dir, "desk 4 2 12", "on the scale: 4 kg; price: 6.90")
			expect(dir, "LOG=1 desk 4 2 12", "on the scale: 4 kg; log: 18 kg, things: 3; price: 17.90")
			expect(dir, "desk 5", "on the scale: 5 kg; price: 17.90")
			expect(dir, "LOG=1 desk 5", "on the scale: 5 kg; log: 5 kg, things: 1; price: 17.90")

			line := regexp.MustCompile(`(?m)^` + d.name + `\s+(\S.*)$`).FindStringSubmatch(string(look))
			if line == nil {
				t.Fatal("03_look.md has no line for " + d.name)
			}
			var looks [][2]string
			for _, place := range []string{"A", "B", "C"} {
				looks = append(looks, [2]string{d.comment + " " + place + "\n", strings.Replace(line[1], `"A`, `"`+place, 1) + "\n"})
			}
			change(t, filepath.Join(dir, d.file), looks...)
			expect(dir, "desk 4 2 12", "on the scale: 4 kg; A 1 4; B 3 4; price: 6.90; C 3 4")
			expect(dir, "LOG=1 desk 4 2 12", "on the scale: 4 kg; A 1 4; B 3 4; log: 18 kg, things: 3; price: 17.90; C 3 18")

			// The first repair is made as the text says it: the same line, moved
			// from describe to add.
			move := [][2]string{{d.zero, "\n"}, {d.add, d.add + strings.TrimPrefix(d.zero, "\n")}}
			for _, repair := range [][][2]string{move, {d.forget}} {
				dir := deskCopy(t)
				change(t, filepath.Join(dir, d.file), repair...)
				change(t, filepath.Join(dir, d.file), [2]string{"kilos < 5", "kilos <= 5"})
				expect(dir, "desk 4 2 12", "on the scale: 4 kg; price: 17.90")
				expect(dir, "LOG=1 desk 4 2 12", "on the scale: 4 kg; log: 18 kg, things: 3; price: 17.90")
				expect(dir, "desk 5", "on the scale: 5 kg; price: 6.90")
			}
		})
	}
}
