package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"
)

// tracks are the folders that hold units, in the order they are offered.
var tracks = []string{"cases", "labs", lookTrack}

// lookTrack holds the investigations. The learner goes and looks somewhere
// else, so a gate opens there as soon as anything is written.
const lookTrack = "investigations"

const (
	codeDir    = "code"
	authorFile = "AUTHOR.md"
	factsEnd   = ".facts.md"
	orderFile  = "order.txt"
)

var (
	unitName = regexp.MustCompile(`^\d\d_[a-z0-9_]+$`)
	partName = regexp.MustCompile(`^\d\d_[a-z0-9_]+\.md$`)
	// pauseMark stands in a text that asks something and leaves the answer to
	// the next part, so that next does not print both at once.
	pauseMark = regexp.MustCompile(`<!--\s*pause\s*-->`)
)

// part is one numbered Markdown file of a unit.
type part struct {
	name  string // file name without .md
	path  string
	gate  bool
	facts string // path of the facts file, or ""
	pause bool   // it asks something that the next part answers
}

// unit is one case, lab or investigation.
type unit struct {
	id      string // such as cases/01_same_address
	dir     string
	title   string
	parts   []part
	strange []string // names the runner does not know, for verify
}

func (u *unit) index(name string) int {
	return slices.IndexFunc(u.parts, func(p part) bool { return p.name == name })
}

// name is how the learner sees the unit: without the number, which only gives
// a folder its place among its own kind.
func (u *unit) name() string {
	base := path.Base(u.id)
	if unitName.MatchString(base) {
		return base[3:]
	}
	return base
}

// kind is case or lab.
func (u *unit) kind() string { return strings.TrimSuffix(path.Dir(u.id), "s") }

func (u *unit) investigation() bool { return strings.HasPrefix(u.id, lookTrack+"/") }

func (u *unit) hasCode() bool {
	info, err := os.Stat(filepath.Join(u.dir, codeDir))
	return err == nil && info.IsDir()
}

// loadUnits reads the units of all tracks below root.
func loadUnits(root string) ([]*unit, error) {
	var units []*unit
	for _, track := range tracks {
		entries, err := os.ReadDir(filepath.Join(root, track))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			u, err := loadUnit(root, path.Join(track, e.Name()))
			if err != nil {
				return nil, err
			}
			units = append(units, u)
		}
	}
	order, err := loadOrder(root)
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(units, func(a, b *unit) int { return place(order, a.id) - place(order, b.id) })
	return units, nil
}

// loadOrder reads the ids of the units in the order in which start offers them.
// Without the file the order is that of the names.
func loadOrder(root string) ([]string, error) {
	text, err := readText(filepath.Join(root, orderFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return strings.Fields(text), err
}

// place puts units that the order does not name at the end.
func place(order []string, id string) int {
	if i := slices.Index(order, id); i >= 0 {
		return i
	}
	return len(order)
}

func loadUnit(root, id string) (*unit, error) {
	u := &unit{id: id, dir: filepath.Join(root, filepath.FromSlash(id))}
	if !unitName.MatchString(path.Base(id)) {
		u.strange = append(u.strange, id+": a folder name looks like 01_same_address")
	}
	entries, err := os.ReadDir(u.dir)
	if err != nil {
		return nil, err
	}
	facts := map[string]string{}
	for _, e := range entries {
		name, file := e.Name(), filepath.Join(u.dir, e.Name())
		switch {
		case e.IsDir() && name == codeDir, name == authorFile:
		case strings.HasSuffix(name, factsEnd):
			facts[strings.TrimSuffix(name, factsEnd)] = file
		case !e.IsDir() && partName.MatchString(name):
			name = strings.TrimSuffix(name, ".md")
			u.parts = append(u.parts, part{name: name, path: file, gate: strings.HasPrefix(name[3:], "gate_")})
		default:
			u.strange = append(u.strange, name+": the runner does not know this file")
		}
	}
	for i := range u.parts {
		u.parts[i].facts = facts[u.parts[i].name]
		delete(facts, u.parts[i].name)
		if !u.parts[i].gate {
			text, err := readText(u.parts[i].path)
			if err != nil {
				return nil, err
			}
			u.parts[i].pause = pauseMark.MatchString(text)
		}
	}
	for name := range facts {
		u.strange = append(u.strange, name+factsEnd+": there is no part with this name")
	}
	slices.Sort(u.strange)
	if len(u.parts) > 0 {
		text, err := readText(u.parts[0].path)
		if err != nil {
			return nil, err
		}
		u.title = title(text)
	}
	return u, nil
}

// findUnit returns the unit whose id contains name, if there is exactly one.
func findUnit(units []*unit, name string) (*unit, error) {
	name = strings.Trim(filepath.ToSlash(name), "/")
	var found []*unit
	var ids []string
	for _, u := range units {
		if u.id == name || path.Base(u.id) == name || u.name() == name {
			return u, nil
		}
		if strings.Contains(u.id, name) {
			found, ids = append(found, u), append(ids, u.id)
		}
	}
	switch len(found) {
	case 1:
		return found[0], nil
	case 0:
		return nil, fmt.Errorf("nothing here is called %q. The command list shows all names", name)
	}
	return nil, fmt.Errorf("%q could be %s. Please type more of the name", name, strings.Join(ids, " or "))
}

// title returns the text of the first "# " heading.
func title(text string) string {
	for line := range strings.Lines(text) {
		if t, ok := strings.CutPrefix(line, "# "); ok {
			return strings.TrimSpace(t)
		}
	}
	return ""
}

// fromUTF16 turns the format that some Windows editors save into normal text.
// Such a file begins with a mark. All others come back unchanged.
func fromUTF16(data []byte) string {
	var order binary.ByteOrder
	switch {
	case bytes.HasPrefix(data, []byte{0xff, 0xfe}):
		order = binary.LittleEndian
	case bytes.HasPrefix(data, []byte{0xfe, 0xff}):
		order = binary.BigEndian
	default:
		return string(data)
	}
	units := make([]uint16, len(data)/2)
	for i := range units {
		units[i] = order.Uint16(data[2*i:])
	}
	return string(utf16.Decode(units))
}

// readText reads a file with the line ends and the byte order mark that
// some editors add taken away.
func readText(file string) (string, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	text := strings.TrimPrefix(fromUTF16(data), "\ufeff")
	return strings.ReplaceAll(text, "\r\n", "\n"), nil
}
