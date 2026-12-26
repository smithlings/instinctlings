// This program belongs to the lab "On a calm day". It plays an afternoon with
// a clock. Every step costs minutes, and other people do not wait. Nothing in it
// is real: it opens no file and no connection.
//
// You do not have to read it. It gives away what will happen.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	begin       = 16*60 + 42 // the clock at the start
	strangerAt  = 5          // minutes until somebody uses the key
	strangerPer = 30         // mails a minute by the stranger
	ownPer      = 3          // mails a minute by the shop
	warningAt   = 14
	customerAt  = 30
	closing     = 180 // minutes until everybody goes home
	keeps       = 120 // minutes for which the shop keeps a mail that it cannot send
)

type afternoon struct {
	out     io.Writer
	minute  int
	oldKey  bool // the public key still works
	newKey  bool // a new one exists
	shop    bool // the shop uses the new one
	remind  bool // the reminders use the new one
	asked   bool
	found   bool // it is known that the reminders use the key
	told    bool
	foreign int // mails by the stranger
	waiting int // own mails that wait
	lost    int // own mails that waited for too long
	offAt   int
}

func main() {
	a := &afternoon{out: os.Stdout, oldKey: true}
	a.play(os.Stdin)
}

const menu = `  look mails      what does the mail company count?             1 minute
  look code       what is public now?                           2 minutes
  ask sami        what exactly happened?                        2 minutes
  tell ada        the boss should know                          1 minute
  off             switch the public key off                     1 minute
  new             make a new key                                1 minute
  put shop        give the new key to the ticket shop           6 minutes
  clean           take the key out of the history of the code   25 minutes
  done            I think it is over`

func (a *afternoon) say(format string, args ...any) { fmt.Fprintf(a.out, format+"\n", args...) }

func (a *afternoon) clock() string {
	return fmt.Sprintf("%d:%02d", (begin+a.minute)/60, (begin+a.minute)%60)
}

func (a *afternoon) play(in io.Reader) {
	a.say("%s. Sami has just written to you. What do you do?\n\n%s", a.clock(), menu)
	lines := bufio.NewScanner(in)
	for a.minute < closing {
		fmt.Fprintf(a.out, "\n%s > ", a.clock())
		if !lines.Scan() {
			a.say("")
			return
		}
		word := strings.Join(strings.Fields(strings.ToLower(lines.Text())), " ")
		if word == "done" {
			break
		}
		if !a.step(word) {
			a.say("I know these:\n\n%s", menu)
			if a.found {
				a.say("  put reminders   give the new key to the reminders             6 minutes")
			}
		}
	}
	a.end()
}

// pass lets the time go by, with all that happens in it.
func (a *afternoon) pass(minutes int) {
	for range minutes {
		a.minute++
		if a.oldKey && a.minute > strangerAt {
			a.foreign += strangerPer
		}
		if !a.oldKey && !a.shop {
			a.waiting += ownPer
			if a.minute-a.offAt > keeps {
				a.waiting -= ownPer
				a.lost += ownPer
				if a.lost == ownPer {
					a.say("%s  The shop has kept the first mails for two hours. It throws them away now.", a.clock())
				}
			}
		}
		if a.oldKey && a.minute == warningAt {
			a.say("%s  A mail from the mail company: \"You are sending many more mails than usual.\"", a.clock())
		}
		if a.foreign > 0 && a.minute == customerAt {
			a.say("%s  A customer writes: \"Why do you send me advertising for pills?\"", a.clock())
		}
	}
}

func (a *afternoon) step(word string) bool {
	switch word {
	case "look mails":
		a.pass(1)
		a.say("Sent today with the public key: 1,204 by us until 16:40, and %d by an address that we do not know.", a.foreign)
		if !a.oldKey && !a.remind {
			a.found = true
			a.say("Refused since it is off: one a minute, from our own reminders program. It uses the same key.")
			a.say("(You can now give it the new one: put reminders)")
		}
	case "look code":
		a.pass(2)
		a.say("The commit is gone from the list of changes. But somebody has made a copy of the")
		a.say("whole project at 16:41, and the key is in it.")
	case "ask sami":
		a.pass(2)
		a.asked = true
		a.say("Sami: \"16:39 pushed, 16:41 deleted. It is the key for the mails. I am so sorry.\"")
	case "tell ada":
		a.pass(1)
		a.told = true
		a.say("Ada: \"Thank you for telling me at once. Do what is in the plan. What do you need from me?\"")
	case "off":
		if !a.oldKey {
			a.say("It is off already.")
			return true
		}
		a.pass(1)
		a.oldKey, a.offAt = false, a.minute
		a.say("The public key does not work any more, for nobody.")
		if !a.shop {
			a.say("The ticket shop keeps its mails and sends them later. It can do that for two hours.")
		}
	case "new":
		if a.newKey {
			a.say("You have made one already.")
			return true
		}
		a.pass(1)
		if a.oldKey {
			a.say("The mail company: \"You have two keys, and that is the limit. Please switch one off first.\"")
			a.say("The second one is called \"newsletter\" and was used today at 16:30.")
			return true
		}
		a.newKey = true
		a.say("Here it is. Nobody uses it yet.")
	case "put shop", "put reminders":
		if word == "put reminders" && !a.found {
			return false
		}
		if !a.newKey {
			a.say("You have no new key yet.")
			return true
		}
		a.pass(6)
		if word == "put reminders" {
			a.remind = true
			a.say("The reminders go out again.")
			return true
		}
		a.shop = true
		a.say("The shop has it. The %d mails that waited go out now.", a.waiting)
	case "clean":
		a.pass(25)
		a.say("Done. The history of our project is clean. The copy that somebody made is not ours.")
	default:
		return false
	}
	return true
}

func (a *afternoon) end() {
	a.say("\n%s. This is how it went:\n", a.clock())
	if a.oldKey {
		evening := (18*60 - begin - max(a.minute, strangerAt)) * strangerPer
		a.say("  The public key still works. The stranger has sent %d mails so far. If nobody", a.foreign)
		a.say("  does anything, it will be %d at 18:00.", a.foreign+max(evening, 0))
	} else {
		a.say("  The public key worked until %d:%02d. The stranger has sent %d mails.", (begin+a.offAt)/60, (begin+a.offAt)%60, a.foreign)
	}
	switch {
	case a.shop:
		a.say("  %d of our own mails came late.", a.waiting)
	case !a.oldKey:
		a.say("  The ticket shop cannot send any mails.")
	}
	if a.lost > 0 {
		a.say("  %d of our own mails are lost.", a.lost)
	}
	if !a.oldKey && !a.remind {
		a.say("  Tomorrow 60 people come to a concert that was moved. Nobody has reminded them.")
	}
	switch {
	case !a.told && a.foreign > 0:
		a.say("  Ada hears about it from a customer.")
	case !a.told:
		a.say("  Ada does not know about it yet.")
	}
}
