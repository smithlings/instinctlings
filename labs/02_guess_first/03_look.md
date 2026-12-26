# Now look

Put a line in the place of the comment A that prints what is there, and
nothing else:

```
Go           fmt.Println("A", len(b.things), b.kilos)
TypeScript   console.log("A", b.things.length, b.kilos)
Python       print("A", len(b.things), b.kilos)
Java         System.out.println("A " + b.things.size() + " " + b.kilos);
```

Do the same at B and at C, with the other letter. (In Python the line has to
begin in the same column as the comment.)

Run the parcel without the log, and hold what you see next to your guesses.
Then run it once more with `LOG=1`.

The programs in this folder are your own copies. You cannot break anything.
