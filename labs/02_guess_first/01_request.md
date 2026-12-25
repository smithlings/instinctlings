# Whenever somebody looks

You look after the program at the counter of a small parcel shop. A customer
puts one thing after the other into a box on the scale, and the program says
what it costs: 6.90 up to 5 kilos, 17.90 above. On Thursday, Nadia from the
counter writes to you:

> Since last week it sometimes charges too little. Yesterday I sent 18 kilos
> for 6.90, and we had to pay the rest. Nils has looked twice. Each time he
> switched the log on, and each time the price was right. Now he thinks that I
> type it in wrong.

This is a lab with a small program. It is there four times, in Go, TypeScript,
Python and Java, and it does the same in each. Take the language that you know
best. If you know none of them, take Python. For Go you have everything
already, the others need Node 22.18, Python 3.9 or a JDK 11, or later ones.

Open a second terminal in the folder of the course, and stay in this folder
for the rest of the lab:

```
cd journal/labs/02_guess_first/code
```

Run Nadia's parcel, three things of 4, 2 and 12 kilos, with one of these
lines:

```
go run ./go 4 2 12
node typescript/desk.ts 4 2 12
python3 python/desk.py 4 2 12
java java/Desk.java 4 2 12
```

Then do what Nils did. Write `LOG=1` and a space in front of the same line,
and run it again. (On Windows this works in Git Bash. In PowerShell, type
`$env:LOG=1` on a line of its own before, and `$env:LOG=''` to switch it off.)

(The shop and the people are invented.)
