# Count at both ends

Now run a whole day with 31 orders:

```
go run . day
```

```
form          31
order book    31
night file    31
parcel firm   30
label         30
door          30
```

If 31 have gone in and 30 have come out, somebody should get a message **on
the same evening**, with the number of the order, also when nobody knows why
yet. That finds the semicolon, and also what nobody thinks of today.

Two things belong to it:

- The two numbers must come from both ends. Your program saying "31 sent" is
  only one end.
- The counter can stop, too. If the message only comes when something is
  wrong, then no message means: all is well, or the counter has stopped. So
  let it write one line each evening, "31 and 31", also when all is well.
