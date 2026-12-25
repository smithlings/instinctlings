# Half a second
- kind: sure
- answers: follow it / let it go
- right: follow it
---
On a test system, a login with a wrong name is refused, as it should be. But
that now takes 0.8 seconds. Before the last update it was 0.3.

It is the same every time. During that time the program that checks the logins
is computing, and you have no idea what. A tool that looks for memory errors
has also begun to complain, about a library which that program loads.

Nothing is broken. Do you follow it, or let it go?
---
This is close to what Andres Freund saw in March 2024. He followed it and
found a back door in xz, a small library that had just reached test versions
of several Linux systems.

Most half seconds are nothing, and nobody can follow all of them. This one is
new since the update, and it is there every time. There is a second oddity in
the same place, and that place is the door of the machine. He could not know
what he would find.

With one slow login, with one that was always slow, or with a program that
draws icons, letting it go would be right.
[His message](https://www.openwall.com/lists/oss-security/2024/03/29/4)
