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

The Go HTTP server exposes `/mcp` using the official MCP Go SDK. Startup creates `TasksService` (`internal/tasks.go`) and `NotesService` (`internal/notes.go`) once and injects them into MCP routing. MCP handlers adapt typed requests/responses and delegate to services; they do not access the database. TasksService owns task validation and recursive hierarchy assembly; NotesService validates note CRUD and link arguments. GORM persistence remains in `internal/database.go`; application types live in `internal/types.go`. Registered tools are `ping`, task CRUD (`get_task`, `list_tasks`, `create_task`, `update_task`, `delete_task`), and note CRUD (`get_note`, `list_notes`, `create_note`, `update_note`, `delete_note`). There is no backend User model, user service, ownership column, or account lookup tool. Task outputs use an explicit recursive JSON Schema because SDK type inference rejects recursive Go types. MCP authentication is not implemented; do not expose this endpoint publicly.

PostgreSQL 17 runs as the Compose `postgres` service with a persistent `postgres-data` volume, a health check, and no published database port. Root `.env` supplies `TG_USER_ID`, `HTTP_SERVER_PORT`, and `POSTGRES_PASSWORD`; Compose supplies database connection settings. The backend requires only `HTTP_SERVER_PORT` and `DATABASE_URL`, migrates the schema before serving, and closes the pool on shutdown. `TG_USER_ID` remains necessary for the Hermes morning-plan Telegram recipient, not backend identity. Docker Go stages use Go 1.25. The user authorized discarding old application data instead of implementing a legacy-user migration; do not add compatibility ownership plumbing. The current database already has no users table or ownership columns and was left untouched during this main-branch change.

`internal/database.go` provides task CRUD; UUIDs are generated by PostgreSQL. Task importance is high/normal/low, default normal. Status is todo/in_progress/done, default todo, constrained NOT NULL with a PostgreSQL CHECK. Nullable `done_at` (`timestamptz`) has the model CHECK `task_done_at` (`(status = 'done') = (done_at IS NOT NULL)`). Services validate supplied statuses; create omission defaults todo and update omission preserves the current value. Status-only patches preserve other fields. Transitioning to `done` sets `done_at`, patching an already-done task preserves it, and reopening clears it. Completion is rejected with unfinished descendants; unfinished tasks cannot be created, moved, or reopened under a done parent. A transaction-scoped PostgreSQL advisory lock serializes hierarchy/status checks without a user row. Background cleanup in `internal/server.go` runs at startup and hourly, deleting done tasks older than 24 hours bottom-up without dropping unfinished children. Deadlines and parents are nullable; parent FKs restrict deletion with children, and reparenting rejects cycles. Updates remain atomic patches with explicit clear_deadline/clear_parent flags. Date-only deadlines remain unimplemented; Hermes cron reminders are separate from task persistence.

`get_task` returns the full subtree; `list_tasks` returns roots with all descendants, including done tasks within their 24-hour retention window. Creating with `parent_uuid` adds a child; updating it moves the subtree; `clear_parent` detaches it as a root. MCP deadlines require RFC3339 timestamps with explicit timezones. Foreign keys are created explicitly after tables exist: task parent RESTRICT and both note-link endpoints CASCADE. `ensureForeignKey` names actual tables/columns because GORM inverse associations can make model-based constraint lookup skip the source FK.

Notes are available through NotesService and MCP CRUD tools; `agent/SOUL.md` documents their use. `Note` stores `full_content`, `short_description`, `topic`, `subtopic`, and `intent` as free-text strings. Full content must be nonblank; classification is optional. `NoteLink` stores outgoing `related` or `subnote` edges (containing note → child). UUID foreign keys require existing notes; self-links and unknown kinds are rejected. Subnote edges are checked for cycles, not restricted to a single parent; related edges may cycle and are directional. Transactions preserve atomic updates, but simultaneous conflicting subnote changes can bypass cycle checks; this tradeoff remains accepted for the personal bot.

`internal/database.go` exposes note CRUD without ownership parameters. Reads include outgoing links, not recursively expanded notes. `NotePatch` preserves nil strings; pointers to empty strings clear text. Nil Links preserves edges; a non-nil slice replaces all outgoing edges (empty clears them). Changes and link replacement are atomic. Deleting a note physically removes incoming/outgoing edges via cascade, never connected notes. Note outputs use string UUIDs and empty link arrays rather than null. `list_notes` returns all notes; topic/intent selection is performed by the agent, not a semantic search engine.


`scripts/morning-schedule.py` provisions the persistent `kira-morning-plan` job during `agent-init`, after copying `agent/` into the shared `hermes-data` volume and before the gateway starts. Per user preference, the initializer does not use the Hermes image: `agent/Dockerfile.init` starts from `python:3.14-slim`, downloads Hermes v0.23.3 source, and installs the small dependency subset needed to call its native cron API. Application code stays in the initializer image under `/opt/hermes`; the script runs from the read-only bind mount `/opt/data/morning-schedule.py`. Sharing the state volume alone does not install the Hermes library. Keep the source version compatible with gateway upgrades.

Both `agent-init` and `agent` bind-mount `scripts/morning-schedule.py` and `scripts/key_balance.py` read-only at their respective `/opt/data/` paths; scripts are not copied into the volume. Initialization excludes these mounts from ownership changes while assigning the profile and runtime state to the Hermes UID/GID. `quick_commands.balance` executes `/opt/data/key_balance.py`. The balance script reads the OpenRouter key from `$HERMES_HOME/.env`, falling back to repository `agent/.env` when `HERMES_HOME` is unset or empty for local execution. Isolated Docker verification validated dev/prod Compose configurations and exercised the actual initialization command with read-only mounts, cron provisioning, profile ownership, and balance missing-file reporting using a disposable volume with networking disabled. No live OpenRouter request was made.

The morning schedule is configured by `morning_plan.schedule` in `agent/config.yaml` (default `0 8 * * *`); timezone follows the profile (`Europe/Bratislava`). The agent-backed job fetches current tasks, suggests next actions without modifying tasks or inventing time blocks, and wishes the user a good day in Russian. Its prompt excludes done tasks but still traverses unfinished descendants beneath done parents. It explicitly allows `mcp-kira`, uses `attach_to_session: true`, and delivers to an explicit Telegram target. Compose passes root `.env`'s `TG_USER_ID` to agent-init; the provisioner requires that process setting before loading profile settings and never infers an owner. `MORNING_PLAN_CHAT_ID` overrides `TELEGRAM_HOME_CHANNEL` or the configured owner's private chat; `MORNING_PLAN_THREAD_ID` overrides `TELEGRAM_HOME_CHANNEL_THREAD_ID`. Provisioning reconciles the existing managed job's owner prompt without creating duplicates, preserves pause/execution state and unrelated jobs, and recreates a deleted managed job. It does not send a message or invoke Gemini.

Hermes MCP configuration connects to `${KIRA_MCP_URL}`; Compose supplies `http://backend:${HTTP_SERVER_PORT}/mcp`. Compose service names are postgres, agent-init, agent, and backend in both dev/prod configurations. The main-branch single-user cutover was exercised with the real Go entry point, PostgreSQL, and an HTTP MCP SDK client, with backend `TG_USER_ID` empty: task/note CRUD, hierarchy and completion guards, atomic patches, concurrent conflicting reparenting, note-link cascades, repeat schema initialization, and bottom-up done-task cleanup passed. The disposable schema contained only tasks, notes, and note_links, with no ownership columns. Temporary verification code, container, and database were removed; existing application data and Hermes state were untouched. Earlier isolated cron provisioning verified explicit Telegram recipient selection, reconciliation, and failure without TG_USER_ID rather than fallback. No Telegram messages or model-generated plans were exercised.

Before implementing, verify Hermes's actual Gemini, Telegram, and MCP integration contracts. Provider/model documentation has been checked, but no live runtime compatibility or account-specific free-tier quota has been verified. Reuse Hermes capabilities where appropriate rather than duplicating them in Go.

Keep README.md short and product-focused. Keep durable engineering context and the distinction between confirmed decisions and working defaults here.
