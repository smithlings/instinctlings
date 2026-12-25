# Writing a case

Before you write a line, finish this sentence:

> After this case, somebody who works on something quite different will ask:
> ...

If you cannot finish it, there is no case yet. If the sentence names the
subject of the case ("how do I compare addresses?"), it is a lesson about that
subject. Look for the question behind it ("which word here hides a
decision?"). Then imagine three requests from other places in which the
question helps, and one in which it only costs time. The last one belongs in
the case too.

[How the runner works](runner.md) has the form of the files. The rest is here.

## The order, and why

1. **The request**, as it would arrive: short, friendly, and wrong or unclear
   in a way that is easy to miss. Do not hint that something is missing.
2. **A first look**, before any help. The learner needs an answer to compare
   with later, also if it is "nothing".
3. **Something they find out themselves.** Let them be wrong about a small
   thing before you explain it.
4. **How somebody could have noticed**, without knowing the subject.
5. **The decision.** "First I find out ..." counts as one.
6. **Answers that do not agree**, each with its price and the fact that would
   change its mind. Reasons come before any outcome.
7. **What really happened somewhere**, with a source.
8. **A second request from far away.** If both look alike, the learner only
   sees that they look alike.
9. **The idea in one or two sentences, and when it is wrong.**

A lab has the same bones, with something to run in place of 3.

## An investigation

It is for a word that everybody uses, such as cache or backup. The learner
finds out what is behind it, for one person who has asked.

1. **The request**, with the few facts that one needs.
2. **Before you look.** What would I answer now, and what is this thing? The
   last page puts that beside the later words.
3. **Go and look.** Three or four words to search for and one hint where to
   begin. No list of links, or the learner only reads what we chose.
4. **Some of our side**, with sources that you have read yourself. It says who
   wrote it, and leaves room for what the learner has found.
5. **A real program of his own choice**, held against the same request.
6. **Side by side.** First his words from before and after, then what we would
   write, what it costs, and what would change our mind.

Nobody can check whether he looked. So do not test it, and say that openly.

Two of them go another way, from a result back to its cause (`05_big_log`,
`06_no_error`), and `07_saturday` goes back from a goal to today. There, 3 to
5 are files to search, his own way back, and then ours, with the wrong turns
that we would take. For such a piece:

- Exactly one explanation fits everything, and somebody who does not know the
  program can find it.
- The loudest line is not the cause. A line in the file rules out what tempts.
- A big file is made by a small program with a fixed seed, in `tools/`. A test
  compares both, and looks up every number and command in the texts.
- Nothing before the last gate gives the cause away. A test looks for the
  words.

## Rules

- "Ask more" must not always be right, and neither may "do nothing".
- Show what people could know at that moment. Do not write that an expert
  would have seen it.
- Who in the story could simply be asked? Say so, also when there is another
  way to find out.
- In some pieces, let the request or the plain reading be right. After three
  pieces with a trap, the learner expects a trap everywhere and stops reading
  the words.
- A question must not contain its answer, and neither may a heading.
- A guess that the learner makes with a pencil belongs in a gate, and stands
  next to the solution. For a small one, a `<!-- pause -->` is enough.
- The last part does not tell again what the learner has just found out.
- A piece does not speak of another one. The order may change.
- Read every source yourself and note the day. What you could not open is left
  out, or marked. What is invented is called invented.
- Say so when an AI wrote an answer. Do not call it an expert.
- Simple words and short sentences. Give a person a name and something to
  lose.
- Output of a command in a lab is copied from a real run. A block that starts
  with `$` is run again by the tests and has to be the same.

## Done means

- You can finish the sentence at the top, and it is in `AUTHOR.md`.
- You went through it with the runner in a terminal of 24 lines: with empty
  answers, with one word each, with "I ask first", and with a stop in the
  middle.
- Nobody can guess the good answer from the length or the tone of the choices.
- Somebody who decides differently from you finds a fair reason for it in part
  6.
- Every fact has a source in `CREDITS.md`, with a date.
- `verify` and `go test ./...` pass.

What only a learner can show is whether they ask the question the next time.
Ask them a few weeks later.
