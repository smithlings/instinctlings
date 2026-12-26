# By the official standard

You work for a company with parcel lockers. People order in small web shops
and collect their parcels at a locker. When that happens, your program sends a
message to the program of the shop: "collected", or "returned". Such messages
are called webhooks. There are 64 receivers. They can also ask your program
about an order at any time, with a password.

On Tuesday, Tom, who talks to the shops, writes to you:

> The shops are asking how they can be sure that a message really comes from
> us and not from somebody who pretends. I have looked, and there is an
> official standard for signing such messages, RFC 9421. Please build it in,
> completely. Then we are on the safe side and never have to talk about this
> again. Can you start on Monday?

To sign means here: we send a number along that is made from the message and a
key. Who gets the message can check whether the two fit. You do not have to
know more.

(The company, the shops and the people are invented. The standards are real,
and so is what the case says about them. You get little help here.)
