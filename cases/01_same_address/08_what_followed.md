# It has gone wrong in both directions

The school is invented, so its story has no ending. But both mistakes have
happened, at large companies.

**Two accounts, one mailbox.** In 2018 James Fisher got a real mail from
Netflix: his card was declined, please enter a new one. It was not his
account. Somebody had signed up with his Gmail address, with a dot that he
never uses. For Netflix these were two customers. For Gmail they were one
mailbox, his. He nearly paid for a stranger.
[His report](https://jameshfisher.com/2018/04/07/the-dots-do-matter-how-to-scam-a-gmail-user/)

**One account, two mailboxes.** In 2019 John Gracey showed how the mail for a
new GitHub password could go to a stranger. When somebody forgot a password,
GitHub made the address simpler before it searched for the account. The
Turkish letter ı, which has no dot, became a normal i. So `mıke@` found the
account of `mike@`, and the mail for the new password went to `mıke@`, as
typed.
[His report, with GitHub's answer](https://dev.to/jagracey/hacking-github-s-auth-with-unicode-s-turkish-dotless-i-460n)

Netflix compared too strictly for this case, and GitHub not strictly enough. A
better rule could have stopped each of them, and GitHub took one: the typed
address now has to match the stored one. For Netflix it would have had to know
Gmail's dots, and those of every other provider. Two habits do not need such
knowledge:

- Send mail only to the address that is stored, and never to the one just
  typed. This is Gracey's advice.
- An address counts as somebody's only after they clicked a link that was sent
  to it. Then nobody can sign up with the address of another person without
  that person noticing.

Fisher does not think much of the second one here. For him, the main fault is
with Gmail, which gives people addresses that they never asked for. But the
school cannot change Gmail.
