# A letter with four gaps

This is one of your messages, as it arrives at a shop. No person types it.
Your program sends it over the internet to an address that the shop has given
you, and the program of the shop reads it:

```
to:     lockers.shop-of-ines.example
order:  4711
news:   returned
```

Everybody who knows the address can send something that looks the same.

There are two kinds of keys. With a **secret**, both sides have the same key.
So both can check, and both could also sign. With a **public key**, only we
can sign, and everybody can check.

You do not have to read the standard now. Try something else first. A shop has
a programmer, Ines, and she has to check your messages. Write to her what to
do:

```
Dear Ines, to see whether a message is from us,

1. take these parts of the message:       ____
2. take the key from here:                ____
3. calculate with this method:            ____
4. do not accept it if it is older than:  ____
```

Tom has told you: "completely, by RFC 9421". How many gaps can you fill with
that?

If you like, look for it yourself for ten minutes. The best place to begin is
[section 1.4 of the standard](https://www.rfc-editor.org/rfc/rfc9421#section-1.4).
Then go on.

<!-- pause -->
