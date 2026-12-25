# What you find out

## people

Who has to check the signatures? 60 of the 64 are small shops. None of them
has a programmer. They all use the same ready-made extension for their shop
software, and another company makes it. You write to that company and get an
answer on the same day:

> We can check messages that are signed by "Standard Webhooks", with a secret
> for each shop. You only have to switch it on. The variant with public keys
> is new, we plan it for the summer. Nobody has asked us for RFC 9421 yet.

Three shops have their own programmers. The last receiver is a large
marketplace.

## data

A message has the number of the order and one word. No names, no addresses.
With "returned", most shops pay the money back to the customer at once,
without a person who looks at it.

## time

If a shop does not answer, your program sends the message again, for up to
three days. Last year a shop got the same "returned" twice and paid back
twice. Both messages were really from you.

Tom has promised the marketplace something for the first of March.

## money

For you it is about a week of work, with either standard. The three shops with
their own programmers pay for theirs, about a day each. The 60 small ones pay
nothing if the extension can do it. If it cannot, there is nobody whom they
could pay.

## rules

The contract with the marketplace says: "The receiver must be able to check
where a message comes from, without being able to make such a message." So a
secret that both sides know is not enough there. Who can check with it can
also sign with it.
