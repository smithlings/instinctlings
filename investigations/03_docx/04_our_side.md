# Some of our side

An AI wrote this page. Your ways may be better ones.

**By hand.** Copy the table into the word processor and make it look nice. For
eleven lines that is ten minutes, we guess. The tenth time is when a line gets
forgotten.

**With a converter.** pandoc reads the list as it is and writes a docx:

```
pandoc -o endpoints.docx endpoints.md
```

It can also take the look of another Word file, with `--reference-doc`. We
have read that in its manual and not tried it, because it is not installed
here. [pandoc](https://pandoc.org/MANUAL.html)

LibreOffice can do it without a window, too. We have tried this one, with
version 25.2 on Linux. There it needs the list as HTML, and the table arrives
in the Word file as a table:

```
soffice --headless --convert-to docx:"MS Word 2007 XML" endpoints.html
```

The same command takes `endpoints.md` as well, and gives no warning. But then
there is no table in the Word file, only the lines with their strokes. So open
what comes out before you send it. Since version 26.2, LibreOffice reads
Markdown, say its release notes. We have not tried that one.
[26.2](https://wiki.documentfoundation.org/ReleaseNotes/26.2)

**From a description.** One writes down once, in a fixed form, what each
endpoint wants and gives back. OpenAPI is such a form, and calls itself a
"standard, programming language-agnostic interface description for HTTP APIs".
Programs then make a page out of it. Somebody has to write that description
first, and to keep it true.
[OpenAPI](https://spec.openapis.org/oas/latest.html)

**The last line of the list is a key.** Whoever has it can open the members.
It must not go to the town hall in any of these ways. As it stands in a file
that several people have, it is time for a new one.

If you search for a converter, you mostly find websites. Some say that the
file stays in your browser, and at least one says that it goes to their
server. With this list, take the key out before you paste it anywhere.
