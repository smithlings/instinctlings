# instinctlings

> "In my book, experience outranks everything."
>
> Captain Rex, *Star Wars: The Clone Wars*

He is right, and so this will not give you instinct. Only experience does
that. What you can practise here is smaller: to stop at a request that sounds
clear, and to notice what you have not asked.

Each case begins with a short message, as it could reach you at work. You
write down what you would do, find out more, decide, and compare your reasons
with others. At the end your first answers stand next to your last ones.

This repo is young and will probably need more work. If you like it, look in
again once in a while: pieces may have been added, repaired or taken out.

## The first evening

You need about 40 minutes, two terminals and a text editor. When git, Go and
the course are there ([Start](#start) says how), it is one command:

```
go run ./cmd/instinctlings start
```

It begins with `strange_line`: three settings that nobody can explain, and a
Git history in which you search for the reason. The runner shows a page, asks
now and then what you think, and waits while you write that into a file. With
less time, stop after part 7. The same command goes on from there, another
day, and then with the next piece.

The first four pieces are the short way: together they are about 6,700 words
to read. If you only ever do these, that is fine.

## What there is

`start` offers the pieces in this order. A lab is a case with something to
run.

1. `strange_line`, a lab: three settings that nobody can explain, and a Git
   history.
2. `guess_first`, a lab: a small program goes wrong until somebody looks. In
   Go, TypeScript, Python or Java.
3. `nine_oclock`: a good rule about times is to be used for everything.
4. `just_in_case`: a way back is planned for Monday morning.
5. `same_address`: two accounts with the same email address. A long one. Plan
   an hour, or two evenings.
6. `slower_answers`: a number has gone up, and somebody wants to undo what
   seems to be the reason.
7. `calm_day`, a lab: a plan for a bad day, and then the day comes.
8. `who_is_right`: some readers have paid, and the program says that they have
   not.
9. `full`, a lab: a soup kitchen wants a limit of 40.
10. `write_it_new`: an old program that nobody understands, and three weeks
    for a new one.
11. `who_clicked`: a login helps in one place, so it should also help in
    another.
12. `one_parcel`, a lab: an order goes through six places, and one of them
    loses it.
13. `zero_by_friday`: a report has found 40 weak places, and somebody wants to
    write "zero".
14. `an_export_button`: two people ask for the same button.
15. `cache`, an investigation: "put a cache in front of the database".
16. `endpoints`, an investigation: somebody has left, and there is a list.
17. `docx`, an investigation: the same list, as a Word file, please.
18. `backup`, an investigation: an insurance asks whether there is one.
19. `big_log`, an investigation: the barrier of a campsite stays shut, and
    there is a log with 13,276 lines. Plan an hour.
20. `no_error`, an investigation: a bill is wrong, and all steps are ok.
21. `saturday`, an investigation: a plan for the week, and on Saturday at nine
    it has to work.
22. `what_next`: the last page, about what you learn next.
23. `signed_webhooks`, an extra: somebody wants to follow an official standard
    completely. It needs the most words from our trade, and its facts age
    quickly. They are from December 2026.

There are seven investigations. There you go and look for yourself. In the
first four you write down what you think, search the web and a few files, and
then see some of our side. After that you look into a real program of your own
choice. You need a browser for them. In the last three you go backwards: from
something that went wrong to where it began, or from the day on which
something has to work to today. For these you need only the files and an
editor. The runner only sees that you wrote something. Whether you looked is
up to you.

There are also 24 drills, a minute or two each. Some requests here, in the
drills and in the cases, are exactly what they seem.

Most pieces take 20 to 30 minutes, `strange_line` about 40, `same_address` and
`big_log` an hour. Nobody has measured that, we have guessed it. Do one piece
on a day, and when you have the time to write a few sentences. Reading alone
will do little.

## Start

You need [git](https://git-scm.com/install) 2.28 or later,
[Go](https://go.dev/doc/install) 1.27 or later, and a text editor. You do not
have to know Go. These two commands show whether git and Go are there:

```
git --version
go version
```

Then:

```
git clone https://github.com/smithlings/instinctlings
cd instinctlings
go run ./cmd/instinctlings start
```

The first start took 11 seconds here, the next ones less than one. If your Go
is older, from 1.21 on, it should download 1.27 by itself, says
[its documentation](https://go.dev/doc/toolchain). We have not tried that.
What Go builds takes about 50 MB in its own folder, and `go clean -cache`
deletes it.

`start` shows one part of the case and waits for Enter. When it asks you
something, it names a file in the folder `journal/`. Leave the terminal open,
write your answers in that file with your editor, save, and press Enter in the
terminal.

- A few words are enough for an answer. "First I ask Mara" is one too.
- `skip` goes on without an answer, `back` shows the part before.
- Stop with `stop` or Ctrl+C, whenever you like. The same command goes on from
  there on another day.

`go run ./cmd/instinctlings drill` asks five short questions. What you missed
comes back the next day, and the rest later. More than half of the drills
belong to a case or a lab. They come a week or more after you have finished
it.

At the end of a case you write down one real decision of your own and a date.
`go run ./cmd/instinctlings due` shows it to you when that day has come.
`go run ./cmd/instinctlings start nine_oclock` begins with a piece of your
choice, and `go run ./cmd/instinctlings help` lists the other commands.

Git ignores `journal/`, so your answers stay on your computer, and an update
with `git pull` does not touch them. To begin again from the start, give that
folder another name.

## What it cannot do

- It sees that you wrote something. It cannot tell a good answer from a bad
  one, and gives no points.
- An AI wrote all of it, also the notes and the answers that you compare yours
  with. No experienced developer has checked them yet, so disagree with them.
  What they say about the real world comes from sources that are linked next
  to it, and what is invented says so.
- These cases cannot show whether you notice more afterwards. Your own work
  will.
- It does not teach a language or a tool.

## Known quirks

- No learner has gone through it yet. If you get stuck, the fault may be ours.
- It has only been run on Linux. On Windows, use Git Bash, which comes with
  git. macOS, Windows and the checks on GitHub are untested.
- The parts that you have not reached are ordinary files in `cases/`, `labs/`,
  `investigations/` and `drills/`. You can open them at any time, but then
  there is little left to find out.
- `AUTHOR.md` in the folder of a piece gives everything away.

## More

- [How the runner works](guides/runner.md), and how a case is built
- [Writing a case](guides/writing-cases.md)
- [Sources](CREDITS.md)

## Licence

MIT. See [LICENSE](LICENSE).
