# Kira

Personal AI assistant on Telegram, powered by Hermes Agent and Gemini 3.5 Flash-Lite (`gemini-3.5-flash-lite`) through Google AI Studio's API free tier, subject to quotas.

## What Kira does

- Remembers tasks, deadlines, importance, and status: to do, in progress, or done.
- Sends a daily morning plan with recommendations and the full unfinished-task list.
- Executes your commands and reports changes; sends individual task reminders only when requested.
- Publishes dated tasks to a private Apple Calendar subscription.
- Keeps completed tasks for 24 hours, then automatically deletes them via hourly cleanup (parent tasks cannot be completed while child tasks are unfinished).
- Looks up food by barcode or text, saves products and dishes with ingredients, and records meals and eaten portions without changing past diary entries when fridge foods change.
- Returns consumed calories and macros for each portion, calculated from its eaten weight and food snapshot.

Uses Go for the custom MCP server/backend and PostgreSQL for task storage. Single-user, without backend accounts. Timezone: Europe/Bratislava.

Set `OPEN_FOOD_FACTS_USER_AGENT` in the root `.env` to an identifying application User-Agent, preferably with contact information. Open Food Facts reads need no API key.

Finance assistance remains future scope.

Documentation: [MCP tools](docs/mcp-tools.md) · [Database tables](docs/database.md).