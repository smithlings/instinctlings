# He repaired it by looking

An AI wrote this explanation and what follows. Without the log you see this:

<!-- test: cp go/main.go keep.txt -->
<!-- test: sed -i.bak 's|// \([ABC]\)$|say("\1", b)|' go/main.go -->
<!-- test: echo 'func say(p string, b *box) {' >> go/main.go -->
<!-- test: echo 'fmt.Println(p, len(b.things), b.kilos) }' >> go/main.go -->

```
$ go run ./go 4 2 12
on the scale: 4 kg
A 1 4
B 3 4
price: 6.90
C 3 4
```

If you wrote 18 at B, this is where your guess and the program part. The box
has three things in it and the weight of one. When the first thing was on the
scale, the display asked for the total, and the box remembered 4. After that,
two more things went in, and nobody told the number.

And this is what Nils saw:

```
$ LOG=1 go run ./go 4 2 12
on the scale: 4 kg
A 1 4
B 3 4
log: 18 kg, things: 3
price: 17.90
C 3 18
```

At B it is still wrong. Then comes the line for the log. `describe` counts
again from the beginning, so that the log is right, and it leaves the new
number in the box. The price comes after that.

So Nils did not see the fault, because his looking had just repaired it. He
concluded that there was none, and that left Nadia.

"Sometimes" has an explanation now, too. With one thing in the box, the
remembered weight is always right. In a small box, with 1 and 2 kilos, it is
wrong, but the price is the same.
