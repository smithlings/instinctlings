package investigations

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// rows reads a file of 06_no_error without its first line.
func rows(t *testing.T, file string) [][]string {
	t.Helper()
	var all [][]string
	for line := range strings.Lines(read(t, "06_no_error/code/"+file)) {
		all = append(all, strings.Split(strings.TrimSpace(line), ","))
	}
	if len(all) != 25 {
		t.Fatalf("%s has %d lines, want 25", file, len(all))
	}
	return all[1:]
}

// TestNoError goes from the meters to the bills, with the mistake and without.
func TestNoError(t *testing.T) {
	number := func(s string) int {
		n, err := strconv.Atoi(s)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	names, readings, used, flats, bills := rows(t, "0_names.csv"), rows(t, "1_readings.csv"), rows(t, "2_used.csv"), rows(t, "3_flats.csv"), rows(t, "4_bills.csv")
	right, sum := map[string]int{}, 0
	for i, r := range readings {
		if r[0] != strconv.Itoa(i+1) || names[i][0] != r[0] {
			t.Errorf("row %d is not in its place", i+1)
		}
		right[r[0]] = number(r[2]) - number(r[1])
		sum += right[r[0]]
	}
	if !slices.IsSortedFunc(used, func(a, b []string) int { return strings.Compare(a[0], b[0]) }) {
		t.Error("2_used.csv should be sorted like words")
	}
	much, little := 0, 0
	for i, u := range used {
		if number(u[1]) != right[u[0]] {
			t.Errorf("meter %s used %d", u[0], right[u[0]])
		}
		f, b := flats[i], bills[i]
		if f[0] != names[i][0] || f[1] != names[i][1] || f[2] != u[1] { // row beside row
			t.Errorf("3_flats.csv: %v", f)
		}
		cents := number(f[2]) * 420
		if b[0] != f[0] || b[1] != f[1] || b[2] != fmt.Sprintf("%d.%02d", cents/100, cents%100) {
			t.Errorf("4_bills.csv: %v", b)
		}
		switch d := number(f[2]) - right[f[0]]; {
		case d > 0:
			much++
		case d < 0:
			little++
		}
	}
	if much != 13 || little != 10 || sum != 834 || right["12"] != 19 || right["16"] != 58 {
		t.Errorf("%d too much, %d too little, %d m3, Kaya %d, Olsen %d", much, little, sum, right["12"], right["16"])
	}
	if log := read(t, "06_no_error/code/steps.log"); strings.Count(log, "834 m3") != 3 || !strings.Contains(log, " 3502.80 euros") || strings.Contains(strings.ToLower(log), "error") {
		t.Error("steps.log does not fit")
	}
}

func TestNoErrorCommands(t *testing.T) {
	runCommands(t, "06_no_error/", []string{"04_our_way.md", "05_who_else.md"}, 6)
}
