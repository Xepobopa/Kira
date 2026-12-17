# Kira

Personal AI assistant on Telegram, powered by Hermes Agent and Gemini 3.5 Flash-Lite (`gemini-3.5-flash-lite`) through Google AI Studio's API free tier, subject to quotas.

## What Kira does

- Remembers tasks, deadlines, importance, and status: to do, in progress, or done.
- Sends a daily morning plan with recommendations and the full unfinished-task list.
- Executes your commands and reports changes; sends individual task reminders only when requested.
- Publishes dated tasks to a private Apple Calendar subscription.
- Keeps completed tasks for 24 hours, then automatically deletes them via hourly cleanup (parent tasks cannot be completed while child tasks are unfinished).

Uses Go for the custom MCP server/backend and PostgreSQL for task storage. Single-user, without backend accounts. Timezone: Europe/Bratislava.

Calorie tracking and finance assistance are planned for later.