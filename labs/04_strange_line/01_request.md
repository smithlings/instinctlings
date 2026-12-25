# The strange line

You work for a chain of 16 garden shops. Every night a program sends the new
prices to the tills. On Thursday, Femi writes to you:

> I am tidying up the price export. Three lines in the settings make no sense
> to me: `wait_minutes`, `first_line` and `round_prices`. Nobody in the office
> knows them, and Tomas, who knows the most, is on holiday until Monday. I
> took all three out and made a test run, and it is green. May I delete them
> for good?

This is a lab, so you can try it. There is no programming in it. Open a second
terminal in the folder of the course and run this:

```
go run ./journal/labs/04_strange_line/code
```

It builds a small Git repository in a new folder, outside of the course, and
prints a line that begins with `cd`. Run that line, too. You stay in that
folder for the rest of the lab.

Now do what Femi did. `../till` is the test run. It makes the list for tonight
and shows what the till in the office reads from it.

1. Read `config/export.conf` and run `../till`.
2. Delete the three lines in your editor, save, and run `../till` again.
3. Put them back: `git restore config/export.conf`

(The shops and the people are invented, and so is the history. The commands
are the real ones. Plan 40 minutes, which is a guess. With less time, stop
after part 7, when all three lines have an answer. `start` goes on from
there.)
