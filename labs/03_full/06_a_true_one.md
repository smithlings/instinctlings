# A true one

On 18 November 2025, many websites that use Cloudflare could not be reached
for some hours. In one of its programs there was a limit, and it was there for
a good reason. A list could have at most 200 entries, because the program sets
aside the memory for them beforehand. Normally there were about sixty. The
limit was "well above our current use", they write.

On that day, a change in another place made the list much longer than usual.
The limit was reached, and for this case the new version of the program had
only one answer: it stopped. The old version was still in use, too. It went on
and reported no error, but it gave every visitor the same wrong score, zero.
That is our "silent".
[Cloudflare's report](https://blog.cloudflare.com/18-november-2025-outage/)

The limit did what a limit is for. It noticed that something was wrong with
the list. What came next was missing, for example: "too long, I go on working
with the one from yesterday, and tell somebody".
