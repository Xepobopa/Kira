# Kira: context for future sessions

## Purpose and scope

Kira is a personal, CEO-style AI assistant accessed through Telegram. The initial product is a reliable task manager: remember tasks, deadlines and importance; recommend daily priorities; deliver explicitly requested reminders; publish dated tasks to Apple Calendar.

Calorie tracking and finance assistance are future scope. Do not implement them now.

## Architecture decisions

- Use the existing Hermes Agent, not a newly built Hermes-like agent.
- Use Google's Gemini Developer API with an API key from Google AI Studio, targeting the free tier. Model: Gemini 3.5 Flash-Lite (`gemini-3.5-flash-lite`). This replaces Groq and GPT OSS 120B; do not install the Groq provider plugin.
- Google's model documentation lists free-tier input/output and function calling support: https://ai.google.dev/gemini-api/docs/models/gemini-3.5-flash-lite. Free-tier quotas and account eligibility still apply; actual Hermes/MCP requests have not been tested.
- Hermes documents a built-in `gemini` provider with `GOOGLE_API_KEY` or `GEMINI_API_KEY`; no separate Groq-style provider plugin is needed. Intended model configuration: `model.provider: gemini`, `model.default: gemini-3.5-flash-lite`. Keep keys out of the repository. Source: https://hermes-agent.nousresearch.com/docs/integrations/providers.
- Implement the custom MCP server and task-management backend in Go. Hermes remains the agent runtime; do not interpret Go as requiring a rewrite of Hermes.
- PostgreSQL is the authoritative task store, not conversation history.
- Persist tasks and run reminder scheduling independently of AI conversations. Saved tasks must survive restarts; AI provider unavailability must not erase or unschedule them.
- Telegram is the communication channel. The initial assistant is personal, intended for the owner's account.
- Sending relevant task data to the AI provider is acceptable to the user.
- Apple Calendar uses a private, read-only subscription link. The backend updates the feed; Apple controls refresh timing. Delays are acceptable; two-way Apple Calendar editing is not required.

## Command behavior

- Execute clear user commands immediately, without asking for approval, then report what actually changed.
- Ask only when indispensable information is missing or the target/change is genuinely ambiguous. Do not guess between multiple matching tasks.
- Claim success only after the underlying operation succeeds.
- Do not silently change commitments or deadlines based on AI recommendations.
- User prompts can specify task/date interpretation. Persistent preference behavior was proposed but not explicitly confirmed; do not represent it as settled.

## Tasks and dates

- Importance levels: high, normal, low. Default: normal. Keep importance distinct from deadline urgency.
- Do not invent clock times. The user decides when to work unless they explicitly specify a time.
- Distinguish a deadline ("finish by Friday") from a planned work date ("work on it Friday").
- Accepted date-only interpretation: due Friday means overdue Saturday, in the configured timezone; planned work Friday does not itself create a deadline.
- Explicit task instructions and user-supplied interpretation rules take precedence over date defaults.
- Timezone: Europe/Bratislava, including daylight-saving changes.
- Completion changes status to done for 24 hours from completion, then deletes the task. Do not build a permanent completion archive.
- Explicit deletion removes the task immediately. The user accepted deletion of the database record, not a hidden soft-delete archive.
- During the 24-hour retention period, completed tasks are separate from unfinished tasks.

## Daily planning

- Send an automatic morning task plan every day. This is an explicit exception to opt-in individual reminders.
- Kira chooses recommendations herself from all unfinished tasks, not just tasks due today.
- Include the complete unfinished-task list with the recommendations so the user can check the selection.
- Recommend what to do; do not automatically time-block the day or invent work times.
- The precise selection algorithm and task-capacity assumptions are not settled.

## Reminders

- Individual task notifications are opt-in. A deadline alone does not create a reminder.
- Honor explicit reminder instructions.
- After an outage, deliver a missed requested reminder once, showing its original due time, only if the task is still unfinished. Skip completed or deleted tasks.

## Working defaults, not confirmed requirements

The user ended the design interview because remaining questions were not important. Do not restart a long questionnaire; use conservative defaults unless a material implementation blocker requires a decision.

The following defaults were communicated afterward, but were not individually confirmed:

- Daily briefing at 08:00 Europe/Bratislava.
- Calendar feed contains explicitly dated tasks, not undated tasks or unapproved AI suggestions.
- Date-only calendar entries are all-day; explicitly timed entries preserve their time.
- No calendar alarms by default. Completed/deleted tasks leave the feed.
- Text-first Telegram interaction.
- Single-server deployment, persistent storage, HTTPS calendar feed, Telegram polling.

## Implementation status and next work

The Go HTTP server exposes `/mcp` using the official MCP Go SDK. Startup creates `UsersService` (`internal/users.go`), `TasksService` (`internal/tasks.go`), and `NotesService` (`internal/notes.go`) once and injects them into MCP routing. MCP handlers only adapt typed requests/responses and delegate to services; they do not access the database. UsersService handles Telegram-ID lookup; TasksService owns task validation and recursive hierarchy assembly; NotesService validates user-scoped note CRUD and link arguments. GORM persistence remains in `internal/database.go`. Registered tools are `ping`, `get_user`, task CRUD (`get_task`, `list_tasks`, `create_task`, `update_task`, `delete_task`), and note CRUD (`get_note`, `list_notes`, `create_note`, `update_note`, `delete_note`). Application types live in `internal/types.go`. Task outputs use an explicit recursive JSON Schema because SDK type inference rejects recursive Go types. Tool behavior has been exercised over HTTP with the Go SDK client against PostgreSQL, not through Hermes. MCP authentication is not implemented: caller-supplied `tg_user_id` scopes operations but does not prove identity. Do not expose this endpoint publicly.

PostgreSQL 17 runs as the Compose `postgres` service with a persistent `postgres-data` volume, a health check, and no published database port. Root `.env` supplies `TG_USER_ID`, `HTTP_SERVER_PORT`, and `POSTGRES_PASSWORD`; Compose supplies database connection settings. Startup migrates the schema and ensures exactly the explicit `TG_USER_ID` owner exists before accepting HTTP requests, then closes the pool on shutdown. `Config.TelegramUserID` is parsed only from process `TG_USER_ID`; Compose loads it from root `.env`. The backend does not read agent/.env or infer identity from allowlists. Missing/invalid IDs fail startup. `Database.EnsureUser` uses ON CONFLICT DO NOTHING against the Telegram unique index, preserving existing UUIDs and data. Selecting a different configured owner creates/fetches that user; it does not delete or migrate existing users/tasks/notes. Docker Go stages use Go 1.25.

`internal/database.go` provides user CRUD and user-scoped task CRUD. User Telegram IDs are unique; UUIDs are generated by PostgreSQL. Task importance is high/normal/low, default normal. Status is todo/in_progress/done, default todo, constrained NOT NULL with a PostgreSQL CHECK. Startup migration backfills pre-status tasks to todo. Services validate supplied statuses; create omission defaults todo and update omission preserves the current value. Task MCP inputs, recursive output schema, and every nested task output include status. Status-only patches preserve other fields; completing or reopening a parent does not change descendants. Done tasks remain readable/listed and are not physically deleted automatically. Deadlines and parents are nullable; parent foreign keys enforce same-user ownership, reparenting rejects cycles, and deletion restricts parents with children. Updates remain atomic patches with explicit clear_deadline/clear_parent flags. Date-only deadlines and automatic 24-hour completion retention remain unimplemented; Hermes cron reminders are separate from task persistence.

Task tools take `tg_user_id` and resolve an existing user; lookup does not create arbitrary accounts. Backend startup provisions only the explicit configured owner. `get_task` returns the full subtree; `list_tasks` returns root tasks with all descendants, including done tasks. Creating with `parent_uuid` adds a child; updating it moves the subtree; `clear_parent` detaches it as a root. MCP deadlines require RFC3339 timestamps with explicit timezones. Temporary PostgreSQL/HTTP MCP smoke scenarios verified status migration/backfill, default/create/update/reopen behavior, omitted-field preservation, nested independent statuses, invalid status and NULL constraints, ownership isolation, owner creation before serving, stable owner UUID after restart, and failure before serving for invalid owners. Temporary databases/code were removed.

Notes are available through NotesService and MCP CRUD tools; `agent/SOUL.md` documents their use. `internal/types.go` defines user-owned `Note` records with `full_content`, `short_description`, `topic`, `subtopic`, and `intent` as free-text strings. The service requires nonblank full content; classification is optional. `NoteLink` stores multiple outgoing edges per note: `related` or `subnote` (containing note → child). Composite foreign keys prohibit cross-user links; self-links and unknown link kinds are rejected. Subnote edges are checked for cycles, not restricted to a single parent; related edges may cycle and are stored directionally. Note mutations do not explicitly lock the owner row. Transactions preserve atomic updates, but simultaneous conflicting subnote changes can bypass cycle checks; this tradeoff is accepted for the personal bot.

`internal/database.go` exposes `CreateNote`, `GetNote`, `ListNotes`, `UpdateNote`, and `DeleteNote`, scoped by user UUID. Reads include outgoing link records, not recursively expanded notes. `NotePatch` preserves nil string fields; pointers to empty strings clear text. A nil Links slice preserves edges, while a non-nil slice replaces all outgoing edges (empty clears them). Changes and link replacements are atomic. Deleting a note physically removes its incoming/outgoing edges via cascade, never connected notes; deleting a user with notes is restricted. Startup migrates both `notes` and `note_links`. Note tools resolve an existing user by `tg_user_id`, do not register users, and return string UUIDs with empty link arrays rather than null. `list_notes` returns all notes; topic/intent selection is performed by the agent, not a semantic search engine. A temporary Go SDK client scenario exercised actual HTTP startup, MCP discovery and note CRUD against an isolated PostgreSQL database, including omission/clear semantics, ownership failures, invalid inputs, cycle rejection, rollback and connected-note preservation. Temporary verification code and database were removed.


`script/morning-schedule.py` provisions the persistent `kira-morning-plan` job during `agent-init`, after copying `agent/` and the script into the shared `hermes-data` volume and before the gateway starts. Per user preference, the initializer does not use the Hermes image: `agent/Dockerfile.init` starts from `python:3.14-slim`, downloads Hermes v0.23.3 source, and installs the small dependency subset needed to call its native cron API. Application code stays in the initializer image under `/opt/hermes`; the script runs from `/opt/data/morning-schedule.py` in the volume. Sharing the state volume alone does not install the Hermes library. Keep the source version compatible with gateway upgrades.

The morning schedule is configured by `morning_plan.schedule` in `agent/config.yaml` (default `0 8 * * *`); timezone follows the profile (`Europe/Bratislava`). The agent-backed job fetches current tasks, suggests next actions without modifying tasks or inventing time blocks, and wishes the user a good day in Russian. Its prompt excludes done tasks but still traverses unfinished descendants beneath done parents. It explicitly allows `mcp-kira`, uses `attach_to_session: true`, and delivers to an explicit Telegram target. Compose passes root `.env`'s `TG_USER_ID` to agent-init; the provisioner requires that process setting before loading profile settings and never infers an owner. `MORNING_PLAN_CHAT_ID` overrides `TELEGRAM_HOME_CHANNEL` or the configured owner's private chat; `MORNING_PLAN_THREAD_ID` overrides `TELEGRAM_HOME_CHANNEL_THREAD_ID`. Provisioning reconciles the existing managed job's owner prompt without creating duplicates, preserves pause/execution state and unrelated jobs, and recreates a deleted managed job. It does not send a message or invoke Gemini.

Hermes MCP configuration connects to `${KIRA_MCP_URL}`; Compose supplies `http://backend:${HTTP_SERVER_PORT}/mcp`. Compose service names are postgres, agent-init, agent, and backend in both dev/prod configurations. A compiled backend and real HTTP MCP get_user were verified against isolated PostgreSQL using root TG_USER_ID with conflicting legacy owner settings, confirming only the explicit owner was inserted. Isolated cron provisioning verified the same owner selection, existing-job reconciliation, and failure without TG_USER_ID rather than fallback. No Telegram messages or model-generated daily plans were exercised; live containers and existing persistent application data were not changed.

Before implementing, verify Hermes's actual Gemini, Telegram, and MCP integration contracts. Provider/model documentation has been checked, but no live runtime compatibility or account-specific free-tier quota has been verified. Reuse Hermes capabilities where appropriate rather than duplicating them in Go.

Keep README.md short and product-focused. Keep durable engineering context and the distinction between confirmed decisions and working defaults here.
