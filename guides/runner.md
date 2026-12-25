# How the runner works

The runner shows a case one part at a time, waits for your written answers,
and remembers them. It knows nothing about the subject of any case. All
content is in Markdown files, so another repo can copy `cmd/` and bring its
own content.

## A case folder

Cases are in `cases/`, labs in `labs/`. Both have the same form:

```
cases/01_same_address/
  01_request.md             a text
  02_gate_first_look.md     a gate, because its name starts with gate_
  02_gate_first_look.facts.md   what the learner is told, for each box they tick
  03_gate_six_pairs.md      a gate
  04_who_says_so.md         a text
  ...
  06_gate_decide.md         a gate
  07_answers.md             a text
  AUTHOR.md                 for authors, never shown by the runner
labs/02_guess_first/
  code/                     programs, copied to the learner's journal
```

The numbers give the order of the parts. A lab is a case with a `code/`
folder. `order.txt` names all pieces in the order in which `start` and `list`
show them. The learner sees the names without their numbers, and `start
same_address` finds them.

`investigations/` has the same form, too. There may be files in `code/`, and
they come to the journal in the same way. Three things differ:

- A gate opens as soon as anything is written in it, under any heading.
- Under each gate, the runner says that it only sees that something was
  written.
- `list` shows them apart from the others.

## Hidden parts are not secret

The parts you have not reached are ordinary files. You can open them at any
time. The runner only does not show them yet, so that nobody reads on by
accident.

## Gates

A gate is a Markdown file with questions. Each `## ` heading is one question.
Under it, lines that start with `>` are the author's help. Everything else is
the learner's answer.

- The runner copies the gate to `journal/`, and the learner writes there.
- A question is answered when there is at least one letter or digit under its
  heading that is not a comment or one of the author's `>` lines. A `>` line
  that the learner wrote or changed counts as theirs. One word is enough. "Ask
  Mara first" is a full answer.
- The runner sees **that** something was written. It cannot see whether it is
  good, and it says so.

Two comments under a heading ask for something special:

| Comment | What the learner must do |
| --- | --- |
| `<!-- pick 1 to 2 -->` | tick one or two boxes of a list such as `- [ ] people` |
| `<!-- date -->` | write a date after today, as `2027-03-01` |
| `<!-- date or words -->` | write a date, or a few words if no date is needed |

When a gate with boxes has a `.facts.md` file next to it, the runner shows the
facts for the ticked boxes, and only those. A later part lists the others, so
the learner sees what they did not ask.

## Going on without an answer

`skip` always works. The runner writes down that the gate was skipped, and
shows that at the end next to the other first answers. Nothing is locked.

## First answers

When a gate opens the next part, the runner stores a copy of the answers. It
writes that copy once and never again. The last part of a case shows it, so
the learner compares what they think now with what they wrote then. Two lines
do this in a text:

| Line in a text | What the runner puts there |
| --- | --- |
| `{{first 02_gate_first_look}}` | the first answers of that gate |
| `{{not asked 02_gate_first_look}}` | the facts for the boxes that were not ticked |

## What a learner wrote is never overwritten

Everything of the learner is in one folder, `journal/`, which Git ignores.

- The runner creates a file of the learner only where there is none. It never
  writes to one that is there, also when an editor saves at the same moment.
- For each gate the runner keeps the version of the questions that the learner
  got. If the author changes the case later, the learner's file is still
  checked against the old questions. The runner says that there is a new
  version and where it is.
- If the learner has not written anything yet, the runner says that they can
  delete their file to get the new version.
- `code/` is copied to the journal once. A later change does not touch the
  copy.
- Progress is stored by the names of the parts, so an added part does not move
  anybody to a wrong place.

What the runner notes for itself is in `journal/.state/`. It reads these notes
again before each change, so two terminals can be open at the same time. These
notes are written under another name first and then renamed, so Ctrl+C or a
full disk leaves the old ones whole. If you delete that folder, your texts
stay and the cases start again.

## On the screen

`start` stops when the terminal is full and waits for Enter, so nothing
scrolls away unread. `next` prints everything up to the next gate. If a text
asks something and the next one has the answer, put `<!-- pause -->` at its
end, and `next` stops there, too. Links and bold text
lose their Markdown signs. Ctrl+C ends the runner at any moment. A part counts
as read only when the learner goes on from it, so the same part comes first
the next time.

## Drills

A drill is one file in `drills/`: a few settings, the question, and the
explanation, divided by lines with `---`.

```
# The title, which must not give away the idea
- kind: choose
- answers: decide / find out
- right: decide
- nothing wrong: yes
- after: 14 days from cases/01_same_address
---
The question.
---
The explanation. It always says what would turn the answer around.
```

| Kind | What happens |
| --- | --- |
| `choose` | pick one of the answers and give a reason |
| `sure` | the same, and say how sure you are, from 50 to 100 percent |
| `open` | write one line, then judge yourself: yes, partly or no |

`nothing wrong` and `after` can be left out. `nothing wrong: yes` marks a
drill in which there is no trap. `after` holds a drill back until some days
after a case was finished.

One round is five drills. A missed one can come back the next day. One you got
comes back after 3, 7, 21 and then 60 days. Missed ones are asked first, then
new ones. After eight first answers of the kind `sure` the runner shows how
often you were right at each level of confidence.

## Decisions with a date

The last gate of a case asks for one real decision of the learner's own, with
a date to look at it again. `due` lists these dates. It reads them from the
learner's files, so a date can be changed or added there at any time, and it
says when it cannot read one. When a date has come, `due` puts the questions
of `decisions/look_back.md` in the journal. If the learner answers with a new
date, the decision comes back on that day.

## What `verify` checks

`verify` is for authors and for CI. For each case and lab it checks that:

- the folder has only files the runner knows, starts with a text and ends with
  one;
- there are at most four gates, and none is already answered as shipped;
- boxes, facts and the lines in `{{ }}` belong together, and every gate and
  every unasked fact is shown again later;
- a case has a gate with a date (labs and investigations need none);
- `order.txt` names each piece once;
- `AUTHOR.md` is complete and has a date on which the sources were checked;
- links to files lead to a file, no line is wider than 80 characters, and
  there is no em-dash.

Then it goes through the case like a learner, in a throwaway folder: once with
empty files, which must not open anything, once with short answers, and once
with `skip` at every gate.

For drills it checks the settings, that there are enough of the kind `sure`
for the table, and that at least a quarter have nothing wrong. Otherwise
"something is wrong" is always a good guess.

It cannot check that a case is true, or that it teaches anything.
