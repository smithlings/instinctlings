# How we would go

An AI wrote this, and it is one way. If yours was shorter, keep yours. All
commands have been run on this file, in the folder in which it lies. A number
at the beginning is the number of the line. On Windows, use Git Bash, or the
way with an editor in part 6.

**1. The end.** When was the first card refused?

```
$ grep -n 'ERROR barrier' campsite.log | head -n 2
12553:2026-07-11 05:03:24 ERROR barrier: request 57391 card 1132 refused
12554:2026-07-11 05:03:26 ERROR barrier: card 1132, try 2: list has 0 cards
```

At three minutes past five, long before Tilda came. And there is a word to go
on with: the list has 0 cards.

**2. Why is the list empty?**

```
$ grep -n 'list for' campsite.log | tail -n 5
8395:2026-07-10 04:00:02 INFO guests: list for 2026-07-10 written, 10059 bytes
8400:2026-07-10 04:05:00 INFO barrier: list for 2026-07-10 read, 218 cards
12158:2026-07-10 20:47:24 INFO barrier: list for 2026-07-10 read, 218 cards
12536:2026-07-11 04:00:02 INFO guests: list for 2026-07-11 written, 0 bytes
12538:2026-07-11 04:05:00 INFO barrier: list for 2026-07-11 read, 0 cards
```

Every night at four, one part writes the list, and five minutes later the
barrier reads it. Last night "written" meant 0 bytes. The barrier only does
what the list says.

**3. Why could nothing be written at four?** Did anything else go wrong before
that?

```
$ grep -n ERROR campsite.log | head -n 2
12236:2026-07-10 21:16:20 ERROR camera3: not saved: no space left on /data
12237:2026-07-10 21:17:30 ERROR camera2: not saved: no space left on /data
```

The disk was full, since a quarter past nine on Friday evening. That the list
lies on the same disk is not written anywhere. But nothing else fits as well.

Is this the beginning? Look at your own chain once more. What do you
think? Add it at the end of your file for part 3 before you go on.

<!-- pause -->
