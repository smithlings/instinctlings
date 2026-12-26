package labs

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestOneParcel(t *testing.T) {
	program := filepath.Join(t.TempDir(), "parcel.exe")
	if out, err := exec.Command("go", "build", "-o", program, "./01_one_parcel/code").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"Ana Lima", "Hafenstr. 5", "20457 Hamburg"}, "The parcel arrives.\n"},
		{[]string{"Ana Lima", "Dorfplatz", "20457 Hamburg"}, "The parcel arrives.\n"},
		{[]string{"Zoë Đurić", "Hafenstr. 7", "20457 Hamburg"}, "ZO? ?URI?"},
		{[]string{"Café Sol", "Hafenstr. 5; back yard", "20457 Hamburg"}, "No parcel."},
		{[]string{"look", "Café Sol", "Hafenstr. 5; back yard", "20457 Hamburg"}, "4 fields expected, 5 found"},
		{[]string{"Jo", "Großherzogin-Elisabeth-Straße 114", "26121 Oldenburg"}, "After ten days the parcel is back"},
		{[]string{"Ana", "Kaiser-Wilhelm-Allee 1234", "20457 Hamburg"}, "it is a wrong one now"},
		{[]string{"look", "Ana", "Kaiser-Wilhelm-Allee 1234", "20457 Hamburg"}, "somebody who has ordered nothing"},
		{[]string{"Ana", "Am alten Bahnhof 5, Haus 12b", "20457 Hamburg"}, "the driver has to guess"},
		{[]string{"Ana", "Allee des 8. Mai in Zehlendorf 12", "14163 Berlin"}, "the driver has to guess"},
		{[]string{"", "Hafenstr. 5", "20457 Hamburg"}, "Please fill in all fields"},
		{[]string{"  ", ";", "\n"}, "Please fill in all fields"},
		{[]string{"only one"}, "usage:"},
	} {
		out, err := exec.Command(program, tt.args...).CombinedOutput()
		if err != nil || !strings.Contains(string(out), tt.want) {
			t.Errorf("%q: %v, want %q in:\n%s", tt.args, err, tt.want, out)
		}
	}
	day, err := exec.Command(program, "day").CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile("01_one_parcel/06_count.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ReplaceAll(string(text), "\r\n", "\n"), "```\n"+string(day)+"```") {
		t.Errorf("part 6 does not show this:\n%s", day)
	}
}
