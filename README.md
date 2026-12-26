# instinctlings

> "In my book, experience outranks everything."
>
> Captain Rex, *Star Wars: The Clone Wars*

He is right, so this will not give you instinct. What you can practise here is smaller:
stopping at a request that sounds clear, and noticing what you have not asked.

Each case begins with a short message, as it could reach you at work. You write down what you
would do, find out more, decide, and compare your reasons with others.

## Start

You need [git](https://git-scm.com/install) 2.28 or later, [Go](https://go.dev/doc/install)
1.27 or later, and a text editor. You do not have to know Go.

```
git clone https://github.com/smithlings/instinctlings && cd instinctlings
go run ./cmd/instinctlings start
```

The first case takes about 40 minutes. You can stop at any time, and the same command goes on
from there.

## Known issues

> I had some problems with go as I personally felt that the tooling options for some of the cases didn't mix well
> I may end up revisiting some exercises and worst case scenario, rebuild this.

- It has only been run on Linux. On Windows, use Git Bash, which comes with git. macOS, Windows
  and the checks on GitHub are untested.
- The parts that you have not reached are ordinary files, and `AUTHOR.md` in the folder of a
  piece gives everything away.

## Guides

- [What there is](guides/pieces.md): all cases, labs and investigations
- [Working on a case](guides/usage.md): answers, drills, and what the runner cannot tell you
- [How the runner works](guides/runner.md) and [writing a case](guides/writing-cases.md), for
  contributors
- [Sources](CREDITS.md)

## LLM assistance

This project was made with the help of LLMs.

## Licence

MIT. See [LICENSE](LICENSE).
