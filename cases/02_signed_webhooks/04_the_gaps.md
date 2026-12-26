# Four gaps, and nobody has filled them

None of the four. The pages were read on 2026-12-25.

RFC 9421 calls itself "a general-purpose tool". Who uses it "MUST specify, at
a minimum," a list of things. Among them are the parts that are signed, how
one gets the key, and which methods are allowed. That a signature says when it
was made is only recommended. So all four gaps are left to you. The same
standard has to fit a bank and a weather station.
[RFC 9421, 1.4](https://www.rfc-editor.org/rfc/rfc9421#section-1.4)

One more sentence in it is easy to miss. The standard "does not define a means
to directly cover HTTP message content". For that you need a second standard
and have to say so. Without it, somebody on the way could turn "collected"
into "returned", and the signature would still fit.
[RFC 9421, 1](https://www.rfc-editor.org/rfc/rfc9421#section-1)

It is a good box of parts, and "completely" is an order to build something
from it. Two companies can both follow it, and one still cannot check the
messages of the other.

There is a second, smaller standard, made only for messages like yours. It is
called Standard Webhooks. The same letter by its rules:

```
1. the number of the message, the time, and the content, in this order
   (with our public key, a name for the receiver comes first)
2. a secret that only you and we have, or our public key
3. one method for each of the two, with its name
4. (left to you. The ready-made programs for it take 5 minutes)
```

[Standard Webhooks](https://github.com/standard-webhooks/standard-webhooks/blob/main/spec/standard-webhooks.md)

It is not an official standard of the internet. A company started it that
sells the sending of such messages.
