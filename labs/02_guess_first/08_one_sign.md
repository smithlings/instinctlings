# One sign

There is a `<` where there should be a `<=`.

<!-- test: sed -i.bak -e 's|kilos < 5|kilos <= 5|' go/main.go -->

```
$ go run ./go 5
on the scale: 5 kg
price: 6.90
$ go run ./go 6
on the scale: 6 kg
price: 17.90
```

The program needed nothing more.

The two messages already differ. In the first one it was "sometimes", and
never when Nils looked. In the second one it was "always", with the log and
without.

The shop may need something more. Since when has it been like that, and who
has paid 11.00 too much?
