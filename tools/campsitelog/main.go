// Command campsitelog prints the log of investigations/05_big_log. The same
// seed always gives the same log. If you still want to find out for yourself
// what happened there, do not read this file: it gives the cause away.
//
//	go run ./tools/campsitelog > investigations/05_big_log/code/campsite.log
package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"time"
)

// random is a small generator of our own, so that no version of Go changes the log.
type random uint64

func (r *random) below(n int) int {
	*r = *r*6364136223846793005 + 1442695040888963407
	return int(uint64(*r>>33) % uint64(n))
}

func (r *random) between(a, b int) int { return a + r.below(b-a+1) }

type event struct {
	at   time.Time
	text string
}

const (
	diskMB  = 100_000
	otherMB = 16_100 // what else lies on the disk
)

var (
	dice   random = 20260711
	events []event
	start  = date(8, 0, 0, 0) // the log begins
	byHand = date(11, 7, 52, 30)
	end    = date(11, 8, 0, 0) // and is copied
)

func date(day, hour, min, sec int) time.Time {
	return time.Date(2026, 7, day, hour, min, sec, 0, time.UTC)
}

func say(at time.Time, level, part, format string, args ...any) {
	if !at.Before(start) && at.Before(end) {
		events = append(events, event{at, fmt.Sprintf("%s %s %s: %s", at.Format(time.DateTime), level, part, fmt.Sprintf(format, args...))})
	}
}

// rhythm says how much goes on in each hour, in parts of a hundred.
var rhythm = [24]int{4, 2, 2, 2, 3, 10, 25, 60, 85, 95, 100, 95, 85, 80, 80, 85, 95, 100, 95, 85, 65, 40, 20, 9}

// times returns moments of a day that follow the rhythm, busiest at so many an hour.
func times(day, busiest int) []time.Time {
	var all []time.Time
	for hour, share := range rhythm {
		n := busiest * share
		for range n/100 + min(1, dice.below(100)/(100-n%100)) {
			all = append(all, date(day, hour, dice.below(60), dice.below(60)))
		}
	}
	slices.SortFunc(all, time.Time.Compare)
	return all
}

type picture struct {
	at time.Time
	kb int
}

func main() {
	full := pictures()
	guests(full)
	website(full)
	house()
	slices.SortStableFunc(events, func(a, b event) int { return a.at.Compare(b.at) })
	out := bufio.NewWriter(os.Stdout)
	for _, e := range number(events) {
		fmt.Fprintln(out, e)
	}
	out.Flush()
}

// pictures plays the cameras, the disk and the cleaning up from the end of
// June on, and returns the moment at which the disk is full.
func pictures() (full time.Time) {
	var kept []picture
	used := otherMB * 1000
	for day := -5; day <= 11; day++ { // day -5 is 25 June
		shots := times(day, 175)
		next := 0
		for minute := 0; minute < 24*60; minute++ {
			now := date(day, 0, minute, 0)
			if minute%60 == 0 {
				say(now.Add(time.Second), "INFO", "disk", "/data %.1f %% used", float64(used)/diskMB/10)
			}
			if minute == 2*60 {
				days := 7
				if day >= 10 {
					days = 70
				}
				n := 0
				for n < len(kept) && kept[n].at.Before(now.AddDate(0, 0, -days)) {
					used -= kept[n].kb
					n++
				}
				kept = kept[n:]
				say(now.Add(4*time.Second), "INFO", "cleanup", "pictures older than %d days: %d removed", days, n)
			}
			for ; next < len(shots) && shots[next].Before(now.Add(time.Minute)); next++ {
				p := picture{shots[next], dice.between(3200, 4900)}
				camera := fmt.Sprintf("camera%d", dice.between(1, 3))
				if !full.IsZero() || used+p.kb > diskMB*1000 {
					if full.IsZero() {
						full = p.at
					}
					say(p.at, "ERROR", camera, "not saved: no space left on /data")
					continue
				}
				used += p.kb
				kept = append(kept, p)
				say(p.at, "INFO", camera, "picture saved, %.1f MB", float64(p.kb)/1000)
			}
		}
	}
	return full
}

// guest has one card, which opens the barrier from the first day to the last.
type guest struct {
	card, first, last int
}

// campers makes everybody who stays between 7 and 12 July. No card is used twice.
func campers() []guest {
	var all []guest
	cards := map[int]bool{}
	add := func(first int) {
		g := guest{dice.between(1000, 1999), first, first + dice.between(2, 9)}
		for cards[g.card] {
			g.card = dice.between(1000, 1999)
		}
		cards[g.card] = true
		all = append(all, g)
	}
	for day := -2; day <= 12; day++ { // day -2 is 28 June
		n := dice.between(29, 36)
		if day >= 10 { // the weekend with the party
			n += 14
		}
		for range n {
			add(day)
		}
	}
	return all
}

// list returns the cards that are good on a day.
func list(all []guest, day int) []guest {
	var good []guest
	for _, g := range all {
		if g.first <= day && day <= g.last {
			good = append(good, g)
		}
	}
	return good
}

// guests plays the list of each day and the barrier that reads it. A card gets
// in if it is in the list that the barrier has read last, and only then.
func guests(full time.Time) {
	all := campers()
	free := start // the barrier has one lane: one card after the other
	for day := 8; day <= 11; day++ {
		written := date(day, 4, 0, 2)
		for _, g := range all {
			if g.last == day-1 {
				say(written.Add(-2*time.Second), "INFO", "guests", "card %d ends, last day was %s", g.card, date(g.last, 0, 0, 0).Format(time.DateOnly))
			}
			if g.first == day {
				say(written.Add(-time.Second), "INFO", "guests", "card %d begins, last day is %s", g.card, date(g.last, 0, 0, 0).Format(time.DateOnly))
			}
		}
		today, n := date(day, 0, 0, 0).Format(time.DateOnly), len(list(all, day))
		size := fmt.Sprintf("%d bytes", n*46+31)
		if written.After(full) {
			size, n = "0 bytes", 0
		}
		say(written, "INFO", "guests", "list for %s written, %s", today, size)
		read := date(day, 4, 5, 0)
		say(read, "INFO", "barrier", "list for %s read, %d cards", today, n)
		if day == 10 {
			update := date(day, 20, 47, 12)
			say(update, "INFO", "update", "barrier 4.1 stopped")
			say(update.Add(9*time.Second), "INFO", "update", "barrier 4.2 installed")
			say(update.Add(11*time.Second), "INFO", "barrier", "version 4.2 started")
			say(update.Add(12*time.Second), "INFO", "barrier", "list for %s read, %d cards", today, n)
		}
		for _, at := range times(day, 22) {
			if at.Before(free) {
				at = free
			}
			valid := day
			if at.Before(read) {
				valid = day - 1
			} else if n == 0 {
				break
			}
			// Now and then somebody is a day too late or a day too early. The log
			// says so at 04:00, but it knows nothing about the 7th.
			if dice.below(40) == 0 {
				var strangers []guest
				for _, g := range all {
					if g.last == valid-1 && valid >= 8 || g.first == valid+1 {
						strangers = append(strangers, g)
					}
				}
				say(at, "WARN", "barrier", "request # card %d not in the list, closed", strangers[dice.below(len(strangers))].card)
			} else {
				good := list(all, valid)
				say(at, "INFO", "barrier", "request # card %d ok, open", good[dice.below(len(good))].card)
			}
			free = at.Add(9 * time.Second)
		}
	}
	queue(list(all, 11))
	say(byHand, "INFO", "barrier", "opened by hand, key 2")
}

// queue plays Saturday morning. Until seven, a car comes now and then, tries
// for a while and turns round. After that they stay and wait, more and more of
// them, and hold up their cards one after the other.
func queue(good []guest) {
	refuse := func(at time.Time, card int) time.Time {
		say(at, "ERROR", "barrier", "request # card %d refused", card)
		for try := range 3 {
			at = at.Add(2 * time.Second)
			say(at, "ERROR", "barrier", "card %d, try %d: list has 0 cards", card, try+2)
		}
		return at.Add(time.Duration(dice.between(5, 20)) * time.Second)
	}
	at := date(11, 5, 3, 24)
	for at.Before(date(11, 6, 58, 0)) {
		card := good[dice.below(len(good))].card
		for range dice.between(2, 5) {
			at = refuse(at, card)
		}
		at = at.Add(time.Duration(dice.between(240, 900)) * time.Second)
	}
	var waiting []int
	for at = date(11, 7, 2, 41); at.Before(byHand.Add(-20 * time.Second)); at = at.Add(time.Duration(dice.between(5, 40)) * time.Second) {
		if came := int(at.Sub(date(11, 7, 0, 0)).Minutes()) / 2; came >= len(waiting) {
			waiting = append(waiting, good[dice.below(len(good))].card)
		}
		at = refuse(at, waiting[dice.below(len(waiting))])
	}
}

func website(full time.Time) {
	pages := []string{"/", "/", "/", "/prices", "/prices", "/pitches", "/pitches", "/map", "/weather", "/bookings/new", "/login"}
	for day := 8; day <= 11; day++ {
		for _, at := range times(day, 95) {
			ms := dice.between(18, 95)
			switch dice.below(60) {
			case 0:
				say(at, "WARN", "web", "request # GET /pitches slow, %d ms", dice.between(2100, 4800))
			case 1:
				say(at, "WARN", "web", "request # GET /pool not found")
			case 2, 3, 4:
				if at.After(full) {
					say(at, "ERROR", "web", "request # POST /bookings failed: cannot write to /data")
					continue
				}
				say(at, "INFO", "web", "request # POST /bookings ok, %d ms", ms*3)
				say(at.Add(3*time.Second), "INFO", "mail", "confirmation sent")
			default:
				say(at, "INFO", "web", "request # GET %s ok, %d ms", pages[dice.below(len(pages))], ms)
			}
		}
	}
}

// house is what goes on every day, and the few things that people change.
func house() {
	burner := date(8, 17, 3, 55) // the second one, from then on below 56 degrees
	for day := 8; day <= 11; day++ {
		for quarter := range 24 * 4 {
			at := date(day, 0, quarter*15, 20)
			degrees := 580 + dice.below(25) - rhythm[at.Hour()]/4
			say(at, "INFO", "heating", "water %d.%d degrees", degrees/10, degrees%10)
			if degrees < 560 && at.After(burner) {
				say(at.Add(time.Second), "WARN", "heating", "water below 56 degrees, second burner on")
			}
		}
		say(date(day, 3, 30, 0), "CRITICAL", "power", "mains lost, running on battery")
		say(date(day, 3, 30, 45), "INFO", "power", "mains back, battery %d %%", 98-dice.below(4))
		for range 5 {
			at := date(day, dice.between(6, 22), dice.below(60), dice.below(60))
			say(at, "WARN", "mail", "server busy, trying again in 60 s")
			say(at.Add(time.Minute), "INFO", "mail", "sent at the second try")
		}
	}
	say(start, "INFO", "log", "new file on /logs, a disk of its own")
	say(date(8, 10, 21, 7), "INFO", "settings", "saved by tilda: web.welcome=Party")
	say(burner, "INFO", "settings", "saved by ole: heating.burner2_below=56")
	say(date(9, 11, 40, 31), "INFO", "settings", "saved by tilda: barrier.light_from=21:30")
	say(date(9, 16, 12, 40), "INFO", "settings", "saved by ole: pictures.keep_days=70")
	say(date(10, 9, 5, 18), "INFO", "settings", "saved by tilda: web.prices=2026-07")
	say(date(10, 18, 26, 2), "INFO", "settings", "saved by ole: mail.server=mail2")
}

// number gives each request its number, in the order of the log.
func number(events []event) []string {
	next, lines := 48_113, make([]string, len(events))
	for i, e := range events {
		text := []rune(e.text)
		if j := slices.Index(text, '#'); j >= 0 {
			next += 1 + dice.below(3)
			e.text = string(text[:j]) + fmt.Sprint(next) + string(text[j+1:])
		}
		lines[i] = e.text
	}
	return lines
}
