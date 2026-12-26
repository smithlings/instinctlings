// This program belongs to the lab "Full". It plays an evening at the counter of
// a soup kitchen, minute by minute, with and without a limit for the queue.
// Nothing in it is real or random: it says the same each time.
//
//	go run . none         no limit
//	go run . 40 told      a limit, and whoever comes then is told at once
//	go run . 40 silent    a limit, and whoever comes then waits outside unnoticed
//	go run . 40 stop      a limit, and the counter closes when it is reached
package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
)

const (
	minutes  = 120
	perMin   = 2  // guests who can be served in a minute
	patience = 30 // minutes after which a guest gives up
)

// arrivals is how many guests come in a minute. From 18:30 on, a second town
// sends its people here, because the kitchen there is closed.
func arrivals(minute int) int {
	if minute >= 30 && minute < 70 {
		return 5
	}
	return minute%2 + 1
}

type evening struct {
	served, gaveUp, told, unnoticed int
	longest                         int // the longest queue
	wait                            int // the longest wait of somebody who was served
	closedAt                        int
}

func main() {
	args := os.Args[1:]
	limit, what := 0, ""
	if len(args) == 2 {
		limit, _ = strconv.Atoi(args[0])
		what = args[1]
	}
	ok := len(args) == 1 && args[0] == "none" || limit > 0 && (what == "told" || what == "silent" || what == "stop")
	if !ok {
		fmt.Println("usage: go run . none | <limit> told | <limit> silent | <limit> stop")
		return
	}
	play(limit, what).print(os.Stdout, limit > 0)
}

func play(limit int, what string) evening {
	e := evening{closedAt: -1}
	var queue []int // the minute in which each guest came
	for minute := range minutes {
		for range arrivals(minute) {
			switch {
			case e.closedAt >= 0:
				e.unnoticed++
			case limit > 0 && len(queue) >= limit && what == "told":
				e.told++
			case limit > 0 && len(queue) >= limit && what == "silent":
				e.unnoticed++
			case limit > 0 && len(queue) >= limit:
				e.closedAt = minute
				e.unnoticed++
				e.gaveUp += len(queue)
				queue = nil
			default:
				queue = append(queue, minute)
				e.longest = max(e.longest, len(queue))
			}
		}
		for len(queue) > 0 && minute-queue[0] >= patience {
			queue = queue[1:]
			e.gaveUp++
		}
		if e.closedAt >= 0 {
			continue
		}
		for range min(perMin, len(queue)) {
			e.wait = max(e.wait, minute-queue[0])
			queue = queue[1:]
			e.served++
		}
	}
	e.gaveUp += len(queue)
	return e
}

func (e evening) print(out io.Writer, limited bool) {
	fmt.Fprintf(out, "got soup                          %4d\n", e.served)
	fmt.Fprintf(out, "longest wait of those             %4d minutes\n", e.wait)
	fmt.Fprintf(out, "longest queue                     %4d\n", e.longest)
	fmt.Fprintf(out, "went home hungry after waiting    %4d\n", e.gaveUp)
	if !limited {
		return
	}
	fmt.Fprintf(out, "were told at once                 %4d\n", e.told)
	fmt.Fprintf(out, "stood outside, nobody saw them    %4d\n", e.unnoticed)
	if e.closedAt >= 0 {
		fmt.Fprintf(out, "the counter closed at             %d:%02d\n", 18+e.closedAt/60, e.closedAt%60)
	}
}
