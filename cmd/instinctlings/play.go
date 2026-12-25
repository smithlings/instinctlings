package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

var insert = regexp.MustCompile(`^\{\{(first|not asked) ([a-z0-9_]+)\}\}$`)

var (
	link       = regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]+)\)`)
	strong     = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	blankLines = regexp.MustCompile(`\n{3,}`)
)

// plain takes away the Markdown that only gets in the way on a terminal. A
// link that spans two lines stays as it is.
func plain(text string) string {
	return strong.ReplaceAllString(link.ReplaceAllString(text, "$1 <$2>"), "$1")
}

const ruler = "----------------------------------------------------------------------"

// player takes a learner through units, drills and decisions.
type player struct {
	root    string
	units   []*unit
	journal *journal
	in      *bufio.Reader
	out     io.Writer
	now     time.Time
	rows    int // height of the terminal, 0 when there is none
	cols    int
}

func (p *player) say(format string, args ...any) { fmt.Fprintf(p.out, format+"\n", args...) }

func (p *player) today() string { return p.now.Format(time.DateOnly) }

// current is the unit to go on with when the learner names none: the last one
// they used, or else the first one that is not finished.
func (p *player) current() *unit {
	open := func(u *unit) bool { return p.journal.position(u) < len(u.parts) }
	for _, u := range p.units {
		if u.id == p.journal.state.Last && open(u) {
			return u
		}
	}
	for _, u := range p.units {
		if open(u) {
			return u
		}
	}
	return nil
}

func (p *player) list() error {
	if _, err := p.readDates(); err != nil {
		return err
	}
	look := 0
	for _, u := range p.units {
		if u.investigation() {
			look++
			continue
		}
		p.say("  %-18s %-4s  %-34s %s", u.name(), u.kind(), u.title, p.status(u))
	}
	if look > 0 {
		p.say("\ninvestigations, in which you go and look for yourself:")
	}
	for _, u := range p.units {
		if u.investigation() {
			p.say("  %-24s %-34s %s", u.name(), u.title, p.status(u))
		}
	}
	p.say("")
	if pool, _, _, err := p.drillPool(); err == nil && len(pool) > 0 {
		p.say("drills: %d you can do today", len(pool))
	}
	if n := len(p.dueDecisions()); n > 0 {
		p.say("decisions: %d to look at again. The command due shows them", n)
	}
	return nil
}

func (p *player) status(u *unit) string {
	at := p.journal.position(u)
	switch {
	case !p.journal.started(u):
		return "not started"
	case at == len(u.parts):
		text := "finished " + p.journal.progress(u).Finished
		if n := len(p.journal.progress(u).Skipped); n > 0 {
			text += fmt.Sprintf(", %d skipped", n)
		}
		return text
	}
	return fmt.Sprintf("part %d of %d", at+1, len(u.parts))
}

// begin notes that the learner works on u, and gives them the lab's code.
func (p *player) begin(u *unit) error {
	if u.hasCode() {
		if _, err := p.journal.copyCode(u); err != nil {
			return err
		}
	}
	return p.journal.update(func(s *state) { s.Last = u.id })
}

// start is the conversation: one part, then the learner says how to go on.
func (p *player) start(u *unit) error {
	if err := p.begin(u); err != nil {
		return err
	}
	view := p.journal.position(u)
	if view == len(u.parts) {
		p.say("You finished this one on %s. You can read it again from the start.", p.journal.progress(u).Finished)
		view = 0
	}
	fresh := true
	var news bytes.Buffer // what passing a gate brought, shown with the next part
	for {
		if fresh {
			word, err := p.paged(func() error {
				news.WriteTo(p.out)
				return p.show(u, view)
			})
			if err != nil || word == "stop" {
				return err
			}
			if word == "back" {
				view = max(view-1, 0)
				continue
			}
		}
		fresh = true
		at := p.journal.position(u)
		waiting := u.parts[view].gate && view == at
		if waiting {
			fmt.Fprint(p.out, "\nEnter: I have saved my answers   skip: go on without   back   stop\n> ")
		} else {
			fmt.Fprint(p.out, "\nEnter: go on   back   stop\n> ")
		}
		word, ok := p.read()
		if err := p.journal.reload(); err != nil {
			return err
		}
		switch {
		case !ok || isStop(word):
			p.stopped()
			return nil
		case word == "back" || word == "b":
			if view == 0 {
				p.say("This is the first part.")
				fresh = false
				continue
			}
			view--
			continue
		case word != "" && (word != "skip" || !waiting):
			if waiting {
				p.say("Please write your answers in the file, not here. I know: Enter, skip, back, stop.")
			} else {
				p.say("I know: Enter, back, stop.")
			}
			fresh = false
			continue
		}
		if view >= at {
			out := p.out
			p.out = &news
			passed, err := p.pass(u, view, word == "skip")
			p.out = out
			if err != nil {
				return err
			}
			if !passed {
				news.WriteTo(p.out)
				fresh = false
				continue
			}
		}
		if view++; view == len(u.parts) {
			p.finished(u)
			return nil
		}
	}
}

func isStop(word string) bool { return word == "stop" || word == "quit" || word == "q" }

func (p *player) stopped() {
	p.say("Stopped. Your place and your texts are kept. The command start goes on from here.")
}

// paged prints what show prints, one screen at a time, so that nothing leaves
// the screen before it was read. It breaks between paragraphs where it can.
// Without a terminal it prints everything at once. It returns "stop" or "back"
// when the learner typed that in between.
func (p *player) paged(show func() error) (word string, err error) {
	out, text := p.out, &bytes.Buffer{}
	p.out = text
	err = show()
	p.out = out
	if err != nil || p.rows == 0 {
		fmt.Fprint(p.out, text)
		return "", err
	}
	// The question after the last page takes three lines, "more" takes one.
	room := max(p.rows, 10) - 1
	used, rest := 0, p.height(text.String())+2
	for _, paragraph := range paragraphs(text.String()) {
		height := p.height(paragraph)
		if used > 0 && used+height > room-1 && used+rest > room {
			for word = "?"; word != ""; {
				fmt.Fprint(p.out, "-- Enter: more   back   stop --")
				var ok bool
				if word, ok = p.read(); !ok || isStop(word) {
					p.stopped()
					return "stop", nil
				}
				if word == "back" || word == "b" {
					return "back", nil
				}
			}
			used = 0
		}
		fmt.Fprint(p.out, paragraph)
		used += height
		rest -= height
	}
	return "", nil
}

// paragraphs cuts text after blank lines. A heading stays with what follows it.
func paragraphs(text string) []string {
	var all []string
	for paragraph := range strings.SplitAfterSeq(text, "\n\n") {
		if n := len(all); n > 0 && strings.HasPrefix(lastLine(all[n-1]), "#") {
			all[n-1] += paragraph
		} else {
			all = append(all, paragraph)
		}
	}
	return all
}

func lastLine(text string) string {
	text = strings.TrimSpace(text)
	return text[strings.LastIndex(text, "\n")+1:]
}

// height is how many lines of the terminal text takes.
func (p *player) height(text string) int {
	n := 0
	for line := range strings.Lines(text) {
		n += max(1, (utf8.RuneCountInString(line)+p.cols-2)/p.cols)
	}
	return n
}

func (p *player) read() (string, bool) {
	line, err := p.in.ReadString('\n')
	line = strings.TrimSpace(line)
	return strings.ToLower(line), err == nil || line != ""
}

// next is start without questions: it checks the open gate and then shows
// everything up to the next one, or up to a part that asks for a pause.
func (p *player) next(u *unit, skip bool) error {
	if err := p.begin(u); err != nil {
		return err
	}
	at := p.journal.position(u)
	if at == len(u.parts) {
		p.say("You finished this one on %s. Type start and its name to read it again.", p.journal.progress(u).Finished)
		return nil
	}
	if u.parts[at].gate {
		if _, err := readText(p.journal.answerFile(u.id, u.parts[at].name)); errors.Is(err, fs.ErrNotExist) && !skip {
			return p.show(u, at)
		}
		passed, err := p.pass(u, at, skip)
		if err != nil || !passed {
			return err
		}
		at++
	} else if skip {
		p.say("There is no open question here, so there is nothing to skip.")
		return nil
	}
	for ; at < len(u.parts); at++ {
		if err := p.show(u, at); err != nil {
			return err
		}
		if u.parts[at].gate {
			p.say("\nType next when you have saved your answers, or skip to go on without.")
			return nil
		}
		if _, err := p.pass(u, at, false); err != nil {
			return err
		}
		if u.parts[at].pause {
			p.say("\nStop here and do that first. Type next to go on.")
			return nil
		}
	}
	p.finished(u)
	return nil
}

func (p *player) finished(u *unit) {
	p.say("\n%s\nThat was the last part of %s.", ruler, u.name())
	done := 0
	for _, prog := range p.journal.state.Units {
		if prog.Finished != "" {
			done++
		}
	}
	if done <= 1 {
		p.say("The runner saw that you wrote something. It cannot see how good it was.")
	}
	for _, d := range p.journal.state.Decisions {
		if d.Unit == u.id && d.Closed == "" {
			p.say("Your own decision comes back on %s. The command due shows it then.", d.Date)
		}
	}
}

// pass marks the part as done. For a gate it first checks the learner's file,
// unless they skip, and then shows the facts they asked for.
func (p *player) pass(u *unit, i int, skip bool) (bool, error) {
	part, skipped, date := u.parts[i], false, ""
	if part.gate {
		if _, _, err := p.journal.openGate(u.id, part.name, part.path); err != nil {
			return false, err
		}
		r, text, err := p.journal.checkGate(u.id, part.name, p.today())
		if err != nil {
			return false, err
		}
		if u.investigation() && !r.empty {
			r.problems = nil
		}
		if len(r.problems) > 0 && !skip {
			p.say("\nNot yet, in %s:", slashed(p.journal.answerFile(u.id, part.name)))
			if r.empty {
				p.say("  There is nothing in the file yet. Did you save it?")
			} else {
				for _, problem := range r.problems {
					p.say("  %s", problem)
				}
			}
			p.say("One word is enough, and \"I have to ask somebody\" is an answer.")
			return false, nil
		}
		if err := p.journal.keepFirst(u.id, part.name, text); err != nil {
			return false, err
		}
		skipped, date = len(r.problems) > 0, r.date
		if skipped {
			p.say("\nNoted: you went on without all the answers.")
		} else if err := p.showFacts(part, r.picks); err != nil {
			return false, err
		}
		if r.undated {
			p.say("\nThere is no date, so I will not remind you. If you want that, write one like %s", nextMonth(p.today()))
			p.say("in %s, at any time.", slashed(p.journal.answerFile(u.id, part.name)))
		}
	}
	return true, p.journal.update(func(s *state) {
		prog := s.unit(u.id)
		if slices.Contains(prog.Passed, part.name) {
			return // in another terminal
		}
		prog.Passed = append(prog.Passed, part.name)
		if skipped {
			prog.Skipped = append(prog.Skipped, part.name)
		}
		if date != "" {
			s.Decisions = append(s.Decisions, &decision{Unit: u.id, Gate: part.name, Date: date})
		}
		if i == len(u.parts)-1 && prog.Finished == "" {
			prog.Finished = p.today()
		}
	})
}

func (p *player) show(u *unit, i int) error {
	part := u.parts[i]
	text, err := readText(part.path)
	if err != nil {
		return err
	}
	p.say("\n%s\n%s  part %d of %d   (%s)\n", ruler, u.name(), i+1, len(u.parts), slashed(part.path))
	if !part.gate {
		return p.showText(u, text)
	}
	mine := p.journal.answerFile(u.id, part.name)
	questions := blankLines.ReplaceAllString(plain(strings.TrimSpace(comment.ReplaceAllString(text, ""))), "\n\n")
	if i < p.journal.position(u) {
		p.say("%s\n\nYou have been here already. Your file is %s.", questions, slashed(mine))
		_, first, err := p.journal.firstAnswers(u.id, part.name)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return p.showFacts(part, p.picks(u.id, part.name, first))
	}
	newer, untouched, err := p.journal.openGate(u.id, part.name, part.path)
	if err != nil {
		return err
	}
	p.say("%s\n", questions)
	p.say("Open this file in your editor: %s", slashed(mine))
	p.say("Write under each heading and save. Lines that start with > are ours.")
	if u.investigation() {
		p.say("We only see that you wrote something. Whether you looked is up to you.")
	}
	switch {
	case untouched:
		p.say("These questions have a newer version, and your file has the old one.")
		p.say("You have not written in it yet. To get the new one, delete your file and start again.")
	case newer:
		p.say("These questions have a newer version. Your file is kept, with those you got.")
		p.say("The new version is %s.", slashed(part.path))
	}
	return nil
}

// picks returns the boxes in the first answers of a gate that the learner did
// not skip.
func (p *player) picks(unitID, gate string, first map[string]string) []string {
	if prog := p.journal.state.Units[unitID]; prog != nil && slices.Contains(prog.Skipped, gate) {
		return nil
	}
	given, err := readText(p.journal.givenFile(unitID, gate))
	if err != nil {
		return nil
	}
	var picks []string
	for _, q := range parseGate(given) {
		if q.max > 0 {
			picks = append(picks, ticked(q, first[q.heading])...)
		}
	}
	return picks
}

func (p *player) showFacts(part part, picks []string) error {
	if part.facts == "" || len(picks) == 0 {
		return nil
	}
	text, err := readText(part.facts)
	if err != nil {
		return err
	}
	p.say("\nYou asked about: %s. This is what you find out.", strings.Join(picks, ", "))
	for _, f := range parseGate(text) {
		if slices.Contains(picks, f.heading) {
			p.say("\n### %s\n\n%s", f.heading, plain(strings.TrimSpace(f.body)))
		}
	}
	return nil
}

// showText prints a text and fills in its {{ }} lines.
func (p *player) showText(u *unit, text string) error {
	for line := range strings.Lines(blankLines.ReplaceAllString(plain(strings.TrimSpace(comment.ReplaceAllString(text, ""))), "\n\n") + "\n") {
		m := insert.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			fmt.Fprint(p.out, line)
			continue
		}
		var err error
		if m[1] == "first" {
			err = p.showFirst(u, m[2])
		} else {
			err = p.showUnasked(u, m[2])
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (p *player) showFirst(u *unit, gate string) error {
	questions, first, err := p.journal.firstAnswers(u.id, gate)
	if errors.Is(err, fs.ErrNotExist) {
		p.say("  (You did not get to these questions.)")
		return nil
	}
	if err != nil {
		return err
	}
	if slices.Contains(p.journal.progress(u).Skipped, gate) {
		p.say("  (You went on here without all the answers.)")
	}
	for _, q := range questions {
		answer := own(first[q.heading], q.help)
		if q.max > 0 {
			answer = strings.Join(ticked(q, first[q.heading]), ", ")
		}
		if !written(answer) {
			answer = "(nothing)"
		}
		p.say("  %s", q.heading)
		for line := range strings.Lines(answer) {
			p.say("  | %s", strings.TrimRight(line, "\n"))
		}
	}
	mine, err := readText(p.journal.answerFile(u.id, gate))
	kept, keptErr := readText(p.journal.firstFile(u.id, gate))
	if err == nil && keptErr == nil && mine != kept {
		p.say("  (You changed this later, in %s.)", slashed(p.journal.answerFile(u.id, gate)))
	}
	return nil
}

func (p *player) showUnasked(u *unit, gate string) error {
	i := u.index(gate)
	if i < 0 || u.parts[i].facts == "" {
		return nil
	}
	text, err := readText(u.parts[i].facts)
	if err != nil {
		return err
	}
	_, first, err := p.journal.firstAnswers(u.id, gate)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	picks := p.picks(u.id, gate, first)
	for _, f := range parseGate(text) {
		if !slices.Contains(picks, f.heading) {
			p.say("### %s (you did not ask)\n\n%s\n", f.heading, plain(strings.TrimSpace(f.body)))
		}
	}
	return nil
}
