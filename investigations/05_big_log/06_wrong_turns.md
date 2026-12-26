# Where we would go wrong at first

**To the loudest part.** Counting is quick:

```
$ grep ERROR campsite.log | cut -d' ' -f4 | sort | uniq -c | sort -rn
    456 barrier:
    112 camera2:
     92 camera3:
     84 camera1:
      9 web:
```

The barrier shouts most, because it writes four lines for every card that it
refuses there, and people hold up their cards again and again. That does not
show where it began.

**To the update.** On Friday at 20:47 the barrier got a new version (line
12155). Half an hour later comes the first error. That looks like the answer,
and we would have believed it for a while. But the new version read the list
with 218 cards (line 12158), and then it let people in:

```
$ tail -n +12155 campsite.log | grep -c 'card .* ok, open'
17
```

**To the worst word.** There is only one part that says CRITICAL:

```
$ grep -n CRITICAL campsite.log
50:2026-07-08 03:30:00 CRITICAL power: mains lost, running on battery
4177:2026-07-09 03:30:00 CRITICAL power: mains lost, running on battery
8297:2026-07-10 03:30:00 CRITICAL power: mains lost, running on battery
12457:2026-07-11 03:30:00 CRITICAL power: mains lost, running on battery
```

Every night at the same second, and 45 seconds later the mains are back, also
in the nights before two good days. It looks like a test of the battery.

**To the full disk, and no further.** If you only make room, the cards work
again by ten. That is right for this morning. But every day fills another 9
percent, and nothing is removed.

## With an editor only

In any editor that shows the numbers of the lines, search from the top for
these, one after the other. The first hit is the line that you need. For the
fourth one, go through all four hits.

```
search for            first hit
ERROR barrier         line 12553
list for 2026-07-11   line 12536
ERROR                 line 12236
removed               line 34
=70                   line 6755
```

We have looked up these numbers with grep, and not in every editor.
