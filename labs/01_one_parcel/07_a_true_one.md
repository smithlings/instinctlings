# A true one

On 31 January 2017, somebody at GitLab deleted the wrong database by mistake.
It was noticed after a second or two, and by then about 300 GB were gone. So
they went to look for the backups.

The daily ones were not there. The program that made them had an old version
and stopped with an error, every time. There was a message for that, by mail.
But these mails lacked a sign that the receiver wanted to see, so it refused
them. "This means we were never aware of the backups failing, until it was too
late."
[GitLab's report](https://about.gitlab.com/blog/postmortem-of-database-outage-of-january-31/)

Each of the three stations did what it had been told: the backup reported its
error, the mail went out, and the receiver refused what it could not trust.

What helped in the end was a copy that somebody had made by hand, six hours
before, for a test.
