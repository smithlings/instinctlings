# Two libraries
- kind: sure
- answers: yes / no
- right: no
- nothing wrong: yes
---
When your program starts, it reads its ten settings from a file. Two libraries
can do that, and you know one of them well. A colleague says: "Choose with
data, and not by habit. Let us measure which one is faster." It would take an
afternoon.

Would the result change what you do?
---
No. The colleague is right that data is better than habit, but this is data
for another question. Ten lines are read once. Even if one library was a
hundred times faster, nobody would notice, and you would still take the one
you know. So the question can stay open, although it has an answer.

It would change something if the program started thousands of times a day, or
read files with a million lines. "What would I do differently?" is a quick way
to find out which questions to drop.
