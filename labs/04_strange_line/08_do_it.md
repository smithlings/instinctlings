# Leave it better than you found it

Two small things are left, and they are the reason why somebody will not have
to do all this again in three years. Do them in the repository of the lab. Let
us say that Tomas has answered "yes, that can go", and that the list sent at
02:10 arrived whole.

1. Take out `wait_minutes` and commit that alone. Your message is for a person
   who finds a list that arrived too early. What does that person need to
   know?
2. Write a comment above `first_line`. It should also say when the line can
   go.

```
git add config/export.conf
git commit
git show
```

(`git commit` opens an editor for the message. With
`git commit -m "one line" -m "the reason"` you do not need one.)

<!-- pause -->
