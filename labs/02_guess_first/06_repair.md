# Two repairs, and one that only looks like one

- **Forget the number when something is added.** Move the line that sets
  `kilos` to 0 from `describe` to the end of `add`. The next one who asks
  makes the box count again, and `describe` changes nothing any more.
- **Do not remember it at all.** Add up the things each time, and throw
  `kilos` away. Three things are added up quickly, and then no number can be
  out of date.
- Leave the log on. The price is right from then on. It is also wrong again on
  the day when somebody tidies up and takes the log out, and nobody will know
  why.

With each of the first two, the log changes nothing any more. The check is
Nadia's parcel **without** the log, because that was the one that went wrong.
With the first repair:

<!-- test: cp keep.txt go/main.go -->
<!-- test: sed -i.bak '/^	b.kilos = 0$/d' go/main.go -->
<!-- test: sed -i.bak 's|^	b.things = .*|&; b.kilos = 0|' go/main.go -->

```
$ go run ./go 4 2 12
on the scale: 4 kg
price: 17.90
$ LOG=1 go run ./go 4 2 12
on the scale: 4 kg
log: 18 kg, things: 3
price: 17.90
```

To Nadia and Nils, for example: "You typed it in correctly. The program forgot
everything after the first thing, and the log happened to put that right. It
is repaired, please try a parcel with the log off."
