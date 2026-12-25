# How we would go

An AI wrote this, and it is one way. The commands have been run on these
files. With an editor, open the file and look for the row that begins with 12.
On Windows, use the editor or Git Bash.

**1. What do we know for certain?** The two ends. On the bill it is wrong. At
the meter it is right, there is a photo with 21. What the meter showed at the
beginning, only the first file says:

```
$ grep -n '^12,' 1_readings.csv
13:12,2,21
```

From 2 to 21, that makes 19. So we look for a 19, and somewhere on the way it
is lost.

**2. Now into the middle,** between that file and the bill:

```
$ grep -n '^12,' 2_used.csv
5:12,19
```

Still right. So nothing before this file has to be looked at any more.

**3. The middle of what is left:**

```
$ grep -n '^12,' 3_flats.csv
13:12,Kaya,74
```

Wrong. The bill only multiplies that: 74 times 4.20 is 310.80. So it happens
between file 2 and file 3.

**4. Whose 74 is it?**

```
$ grep -n ',74$' 2_used.csv
13:2,74
```

It belongs to meter 2. It stands in line 13, just as Mrs Kaya does in the
other file. Look at the order in file 2:

```
$ head -n 6 2_used.csv
meter,m3
1,31
10,26
11,33
12,19
13,47
```

After 1 comes 10. The meters are sorted there like words, the flats like
numbers. The next step seems to put row beside row, without looking whether
the numbers fit.

Before you go on: look at the other rows in these two files. Whom did you name
when we asked who has to know about this? Would you add anybody?

<!-- pause -->
