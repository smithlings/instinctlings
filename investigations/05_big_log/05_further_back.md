# And why was the disk full?

Here one can stop, because it sounds like an answer. But disks do not fill up
by themselves on a Friday.

**4. Since when does it fill up?** Every hour there is a line about the disk.
We compared one and three o'clock, when hardly anything happens:

```
$ grep -n ' 0[13]:00:.*disk:' campsite.log
19:2026-07-08 01:00:01 INFO disk: /data 91.0 % used
43:2026-07-08 03:00:01 INFO disk: /data 81.7 % used
4150:2026-07-09 01:00:01 INFO disk: /data 91.0 % used
4172:2026-07-09 03:00:01 INFO disk: /data 81.7 % used
8267:2026-07-10 01:00:01 INFO disk: /data 91.1 % used
8291:2026-07-10 03:00:01 INFO disk: /data 91.1 % used
12428:2026-07-11 01:00:01 INFO disk: /data 100.0 % used
12452:2026-07-11 03:00:01 INFO disk: /data 100.0 % used
```

In two nights, something makes room. In the night to Friday, nothing does.

**5. What happens there at two o'clock?**

```
$ grep -n cleanup campsite.log
34:2026-07-08 02:00:04 INFO cleanup: pictures older than 7 days: 2313 removed
4162:2026-07-09 02:00:04 INFO cleanup: pictures older than 7 days: 2314 removed
8280:2026-07-10 02:00:04 INFO cleanup: pictures older than 70 days: 0 removed
12440:2026-07-11 02:00:04 INFO cleanup: pictures older than 70 days: 0 removed
```

**6. Who says 70?** It must stand between line 4162 and line 8280.

```
$ grep -n settings campsite.log
1092:2026-07-08 10:21:07 INFO settings: saved by tilda: web.welcome=Party
2886:2026-07-08 17:03:55 INFO settings: saved by ole: heating.burner2_below=56
5609:2026-07-09 11:40:31 INFO settings: saved by tilda: barrier.light_from=21:30
6755:2026-07-09 16:12:40 INFO settings: saved by ole: pictures.keep_days=70
9001:2026-07-10 09:05:18 INFO settings: saved by tilda: web.prices=2026-07
11589:2026-07-10 18:26:02 INFO settings: saved by ole: mail.server=mail2
```

Line 6755, on Thursday at twelve minutes past four. Nothing further up
explains it. From here on, only Ole can help.

A day of pictures takes about 9 percent of the disk. Seven days fit on it. For
seventy, one would need more than six such disks.
