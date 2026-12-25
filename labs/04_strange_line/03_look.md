# Ask the history

A repository remembers more than its files do. Every change has a date, a name
and a message. These commands do not change anything:

```
git log --oneline               all changes, the newest first
git blame config/export.conf    the last change of each line
git show 1234567                one change, with its whole message
git log -S first_line           changes in which this word came or went
git log -i --grep=price         changes with this word in the message
```

If a command fills the screen, move with the arrow keys and leave with `q`.

Take about 15 minutes, and find out what you can about the three lines. Look
at the other files as well. Write down what you find, and also where you found
nothing.

Go on when you have something for each line.
