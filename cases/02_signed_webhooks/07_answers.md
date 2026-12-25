# Three answers that do not agree

First, what you did not ask about:

{{not asked 02_gate_first_look}}

An AI wrote the answers. None is marked as the best one. All three begin with
two questions that cost a minute each. To Tom: "What did you promise the
marketplace for the first of March?" And to the marketplace: "What can you
check already?"

**A. Standard Webhooks for all, with two kinds of keys.**
Each shop gets a secret of its own. The marketplace checks with the public
key. Both kinds are in the same standard, and one message may carry both
signatures.

- Why: 60 shops can check it as soon as you switch it on, and nobody has to
  write a letter with gaps.
- What it costs: the variant with the public key is new, from November 2026.
- I would change my mind if the marketplace could already check RFC 9421.

**B. Standard Webhooks for the shops, RFC 9421 for the marketplace.**
For the marketplace you fill the four gaps on one page, with the second
standard for the content, and both sides sign that page.

- Why: a large partner has programmers and a contract. An official standard
  and one page last longer there than something new.
- What it costs: two ways of signing, for years. One of them has a single
  user.
- I would change my mind if the marketplace said "either is fine". Then A is
  less work.

**C. Sign nothing. Say less.**
The message only says: "There is something new about order 4711." The shop
then asks your program, with its password.

- Why: a false message does no harm then. It leads to a question, and the
  answer is right. A message that arrives twice does no harm either.
- What it costs: the extension of the 60 shops would have to learn it. When
  your program is down, the shops know nothing.
- I would change my mind if the shops cannot be changed, or if there are so
  many messages that the questions become too many.

A and B check who sent a message. Neither of them helps against the "returned"
that came twice, because both were really from you. For that, the shop has to
remember the numbers of the messages that it has seen.

Which of the three would Tom like best, and is that a reason?
