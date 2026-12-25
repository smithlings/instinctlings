# Side by side

**Before you looked**

{{first 02_gate_before}}

**After it**

{{first 06_gate_program}}

What stands only below, you have found out today. If both say the same, you
knew it already.

## What we would write to Filip

> I first want to see what takes 1.8 seconds. Five visitors a minute are not
> many. I will measure again in the morning, when hardly anybody is there. If
> it is just as slow then, it is not the crowd, and perhaps I can repair it.
> Until then the front page alone gets a cache, for one minute.

- What that helps: on the front page, one visitor a minute waits, and the few
  after him do not.
- Why not the page of a game: there are 800. Even if each of the 300 visitors
  opens ten, that is 3000 pages in an hour, and the same game comes about
  every 16 minutes. A copy that lives for one minute is gone by then, and
  nearly everybody waits 1.8 seconds as before. Microsoft's page names this,
  too: where most requests do not find a copy, the cache may cost more than it
  brings.
- What it costs: a price on the front page can be a minute old. Then somebody
  sees 39 euros there, and 42 on the page of the game. Filip should know that
  before. "3 left in the shop" is asked fresh each time.
- We would not keep the basket and the orders. They are quicker already, and
  they belong to one person.
- We would change our mind if Filip sends a mail about one game to thousands
  of people. Then many ask for the same page in the same minute, and a copy of
  that one helps.

We had looked at Redis. When its memory is full, it depends on a setting. With
`noeviction` it throws nothing away, and new entries get an error. With
`allkeys-lru`, what nobody has used for the longest time has to go. If one
sets nothing, there is no limit on a 64-bit system, says the same page. So
Redis never thinks that it is full. It can grow until the computer has no
memory left. That is our conclusion, the page does not say it.
[Redis: key eviction](https://redis.io/docs/latest/develop/reference/eviction/)

## What you found on the way

{{first 03_gate_look}}
