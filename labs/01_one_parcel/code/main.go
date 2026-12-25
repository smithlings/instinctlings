// This program belongs to the lab "One parcel". It sends one order through six
// stations, from the form on the website to the door of the customer. Nothing in
// it is real, and it writes no file.
//
// You do not have to read it. It gives away where things get lost.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"
)

const (
	labelWidth = 24
	// The letters that the printer for the labels knows, besides A to Z and
	// digits.
	printable = " .,-/'&ÄÖÜß"
)

type order struct{ name, street, town string }

// station is what happens to the order at one place, and who sees it there.
type station struct{ place, holds, sees string }

const usage = `usage:
  go run . "Ana Lima" "Hafenstr. 5" "20457 Hamburg"

Put the word look in front of the name to see all six stations:
  go run . look "Ana Lima" "Hafenstr. 5" "20457 Hamburg"

The word day plays a whole day with 31 orders.`

func main() { run(os.Args[1:], os.Stdout) }

func run(args []string, out io.Writer) {
	if len(args) == 1 && args[0] == "day" {
		day(out)
		return
	}
	look := len(args) == 4 && args[0] == "look"
	if look {
		args = args[1:]
	}
	if len(args) != 3 {
		fmt.Fprintln(out, usage)
		return
	}
	stations, end := send(order{args[0], args[1], args[2]})
	if look {
		for i, s := range stations {
			fmt.Fprintf(out, "%d %-13s %s\n", i+1, s.place, s.holds)
			fmt.Fprintf(out, "  %-13s who sees it: %s\n", "", s.sees)
		}
		fmt.Fprintln(out)
	}
	fmt.Fprintln(out, end)
}

func send(o order) (stations []station, end string) {
	at := func(place, holds, sees string) { stations = append(stations, station{place, holds, sees}) }
	if strings.TrimSpace(o.name) == "" || strings.TrimSpace(o.street) == "" || strings.TrimSpace(o.town) == "" {
		at("form", "refused: a field is empty", "the customer, at once")
		return stations, "The form says: \"Please fill in all fields.\" The customer does, and all is well."
	}
	at("form", "accepted", "the customer: \"Thank you for your order!\"")
	at("order book", strings.Join([]string{o.name, o.street, o.town}, " | "), "you, if you look")
	line := strings.Join([]string{"4711", o.name, o.street, o.town}, ";")
	at("night file", line, "nobody, it is sent at 2:00")
	if n := strings.Count(line, ";") + 1; n != 4 {
		at("parcel firm", fmt.Sprintf("line left out: 4 fields expected, %d found", n), "nobody. It is in a report that they put on their server")
		return stations, "No parcel. After twelve days the customer calls and asks where it is."
	}
	at("parcel firm", "accepted", "nobody, there is nothing to see")
	name, street := label(o.name), label(o.street)
	at("label", name+" / "+street+" / "+label(o.town), "the driver")
	switch want, got := digits(o.street), digits(street); {
	case want != "" && got == "":
		at("door", "none: the label has no house number", "the driver, and he sends it back")
		return stations, "After ten days the parcel is back at your place. The driver has written on it: \"number?\""
	case want != got && !strings.HasPrefix(want, got+" "):
		at("door", "delivered to the wrong house", "somebody who has ordered nothing")
		return stations, "No parcel. The number on the label is cut off in the middle, and it is a wrong one now."
	case want != got:
		at("door", "part of the number is missing on the label", "the driver, and he has to guess")
		return stations, "Nobody can say. Part of the number is missing on the label, and the driver has to guess."
	}
	at("door", "delivered", "the customer")
	if name != strings.ToUpper(clean(o.name)) {
		return stations, "The parcel arrives. On the label stands: " + name
	}
	return stations, "The parcel arrives."
}

func clean(text string) string { return strings.Join(strings.Fields(text), " ") }

// digits returns the numbers in a text, with a space between them.
func digits(text string) string {
	return strings.Join(strings.FieldsFunc(text, func(r rune) bool { return r < '0' || r > '9' }), " ")
}

// label is what the printer makes of a line.
func label(text string) string {
	upper := strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune(printable, r) {
			return r
		}
		return '?'
	}, strings.ToUpper(clean(text)))
	if utf8.RuneCountInString(upper) > labelWidth {
		upper = string([]rune(upper)[:labelWidth])
	}
	return upper
}

// day sends 31 orders and counts them at each station.
func day(out io.Writer) {
	orders := []order{{"Zoë Đurić", "Hafenstr. 7", "20457 Hamburg"}, {"Café Sol", "Hafenstr. 5; back yard", "20457 Hamburg"}}
	for i := range 29 {
		orders = append(orders, order{"Customer", fmt.Sprintf("Hafenstr. %d", i+10), "20457 Hamburg"})
	}
	count := map[string]int{}
	for _, o := range orders {
		stations, _ := send(o)
		for _, s := range stations {
			if !strings.HasPrefix(s.holds, "line left out") {
				count[s.place]++
			}
		}
	}
	for _, place := range []string{"form", "order book", "night file", "parcel firm", "label", "door"} {
		fmt.Fprintf(out, "%-13s %d\n", place, count[place])
	}
}
