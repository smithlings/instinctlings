# Working on a case

`start` shows one part of the case and waits for Enter. When it asks you something, it names a
file in the folder `journal/`. Leave the terminal open, write your answers in that file with
your editor, save, and press Enter in the terminal.

- A few words are enough for an answer. "First I ask Mara" is one too.
- `skip` goes on without an answer, `back` shows the part before.
- Stop with `stop` or Ctrl+C. The same command goes on from there on another day. In the first
  case, the end of part 7 is a good place to stop.
- `go run ./cmd/instinctlings start nine_oclock` begins with a piece of your choice.

At the end your first answers stand next to your last ones. You also write down one real
decision of your own and a date. `go run ./cmd/instinctlings due` shows it to you when that day
has come. `go run ./cmd/instinctlings help` lists the other commands.

Git ignores `journal/`, so your answers stay on your computer, and an update with `git pull`
does not touch them. To begin again from the start, give that folder another name.

## What it cannot do

- It sees that you wrote something. It cannot tell a good answer from a bad one, and gives no
  points.
- It cannot show whether you notice more afterwards.
- It does not teach a language or a tool.

## Go

The first start took 11 seconds here, the next ones less than one. If your Go is older, from
1.21 on, it should download 1.27 by itself, says
[its documentation](https://go.dev/doc/toolchain). We have not tried that. What Go builds takes
about 50 MB in its own folder, and `go clean -cache` deletes it.
