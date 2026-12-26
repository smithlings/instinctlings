# first_line: keep it, and write the reason next to it

`git blame` names Femi for this line, and Femi knows nothing about it. He only
moved the equals signs:

```
$ git log --format="%h %as %an: %s" config/export.conf
c68e9f6 2025-03-17 Femi: Align the settings
c52dd7c 2023-05-08 Tomas: Send the list to the new file server
033cc43 2022-05-30 Lena: Open shops 10 to 16
6738215 2022-02-14 Lena: Move the settings to config/
$ git log --format="%as %an: %s%n%n%b" -S first_line
2021-09-20 Tomas: Put "sep=;" in front of the list

The old till software drops the first line of a file and says nothing.
The watering can never had a price in the shops. Now it drops this line
instead. The new software knows "sep=;" and leaves it out by itself.
```

And is it still so? The message from 2021 cannot know that. The newest change
does, and so does a file of today:

```
$ git log -1 --format="%as %an: %s%n%n%b"
2026-02-03 Tomas: New tills in shops 7 and 8

Shop 9 keeps the old one until it moves to the new building.
$ cat docs/tills.md
# Tills

- Shops 1 to 8: new software
- Shop 9: old software
- Shops 10 to 16: new software
```

One shop is left. The till in the office has the new software, so Femi's test
could not have shown this. Delete the line once more and ask the other till:

<!-- test: sed -i.bak /first_line/d config/export.conf -->

```
$ ../till old
sent at 02:50 to files.garden.example

  Watering can   no price
  Bird house        24.50
  Garden gloves      7.89
  Flower pot         3.25

3 of 4 products have a price
```

<!-- test: git restore config/export.conf -->

The day shop 9 moves, the line can go. Nobody will think of it then, unless it
says so itself. (Put it back now: `git restore config/export.conf`)
