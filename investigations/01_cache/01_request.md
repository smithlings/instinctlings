# Put a cache in front of it

Filip sells board games, in a small shop and on his own website. He writes:

> In the evening my pages are so slow that people go away. My brother-in-law
> says: put a cache in front of the database, everybody does that. Can you do
> it this week?

You have measured, one evening at eight:

```
page                                               takes
front page, ten games with pictures                2.1 s
one game: text, price, "3 left in the shop"        1.8 s
basket                                             0.4 s
my orders, with name and address                   0.6 s
```

About 300 people come in such an hour. Each looks at the front page and at
some of the 800 games, and ten of them buy something. Filip changes prices by
hand, mostly on Thursdays.

This is an investigation. No trap is hidden here. You go and look what a cache
is, and then you see whether it fits. Plan 20 minutes, which is a guess.
(Filip, his shop and the numbers are invented.)
