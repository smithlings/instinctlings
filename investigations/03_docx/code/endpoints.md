# Endpoints of the tool library

Jonas, March 2025

- Live: https://tools.example/api
- Test: https://test.tools.example/api

| No | Request | Note |
| --- | --- | --- |
| 1 | GET /tools | all tools, for the website |
| 2 | GET /v1/tools | the old one, nobody needs it any more |
| 3 | GET /tools/{number} | one tool, and whether it is there |
| 4 | POST /loans | somebody takes a tool home |
| 5 | GET /loans/{number}/return | for the sign at the door |
| 6 | GET /members?name={text} | search |
| 7 | GET /password/reset | new password |
| 8 | GET /reminders/send | see cron |
| 9 | DELETE /tools/{number} | |
| 10 | GET /year/close | January |
| 11 | GET /health | |

Key for 6, 8, 9 and 10: birch-ladder-88
