// The parcel desk. It gets the weight of each thing in kilos and prints the
// price of the parcel. With LOG=1 it also writes a line for the log.
package main

import (
	"fmt"
	"os"
	"strconv"
)

type box struct {
	things []int // the weight of each thing
	kilos  int   // the weight of all of them, 0 when it is not known yet
}

func (b *box) add(thing int) {
	b.things = append(b.things, thing)
}

// total remembers the weight, because the display asks for it all the time.
func (b *box) total() int {
	if b.kilos == 0 {
		for _, thing := range b.things {
			b.kilos += thing
		}
	}
	return b.kilos
}

// describe is for the log.
func (b *box) describe() string {
	b.kilos = 0
	return fmt.Sprintf("%d kg, things: %d", b.total(), len(b.things))
}

func price(kilos int) string {
	if kilos < 5 {
		return "6.90"
	}
	return "17.90"
}

func main() {
	b := &box{}
	for i, arg := range os.Args[1:] {
		kilos, _ := strconv.Atoi(arg)
		b.add(kilos)
		if i == 0 {
			fmt.Printf("on the scale: %d kg\n", b.total())
			// A
		}
	}
	// B
	if os.Getenv("LOG") != "" {
		fmt.Println("log: " + b.describe())
	}
	fmt.Println("price: " + price(b.total()))
	// C
}
