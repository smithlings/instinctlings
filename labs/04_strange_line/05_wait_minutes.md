# wait_minutes: take it out

An AI wrote this verdict and the next two. Compare the reasons with yours.

```
$ git log --format="%as %an: %s%n%n%b" -S wait_minutes
2021-04-12 Tomas: Wait 40 minutes before sending

The server in the warehouse restarts at 02:15 and is not ready before
02:45. Lists that arrived in between were empty. Shop 3 opened without
prices twice last week.
```

A very good reason, in 2021. Is it still so? This message cannot know. This
time we search for the server:

```
$ git log --format="%as %an: %s%n%n%b" -i --grep="warehouse was"
2023-05-08 Tomas: Send the list to the new file server

The one in the warehouse was switched off on Friday. The new one runs
day and night. Only the address changes.
```

For more than three years, the program has been waiting for a server that is
gone. Perhaps Tomas did not think of the line when he changed the address.
Perhaps he wanted to change one thing at a time. We cannot know, and on Monday
it takes one minute to ask him.

If we are wrong, 16 shops open without prices, like shop 3 in 2021. So try it
first: send one list at 02:10 and see whether it arrives whole. After that,
take the line out.

Tonight we gain nearly nothing by that. But the next one who reads this will
ask the same question and search for as long as you did. If you decided to
leave the line and to write next to it "the server for this is gone since
2023", that is fair, and it saves that time as well. Only then somebody will
ask why it is still there.
