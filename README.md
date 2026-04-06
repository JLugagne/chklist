# chklist

A CLI task tracker built for AI coding agents. Two levels — features and tasks — stored in a local embedded database. Zero files, zero parsing, zero wasted tokens. Also runs as an MCP server.

## Why

AI coding agents spend thousands of tokens reading, parsing, and updating markdown files to track what they're doing. TASKS.md, PRODUCT.md, features.json, task-1.md, task-1_SUMMARY.md — every status check means reading files, interpreting tables, and reasoning about what comes next.

chklist eliminates all of that. One command tells the agent what to work on. One command stores the result. The agent stops being a project manager parsing spreadsheets and starts writing code.

```
$ chklist feature next
01JRM5X9K3P7Q2W4N8B6T0YGAH

$ chklist task next 01JRM5X9K3P7Q2W4N8B6T0YGAH
01JRM7A2B4C6D8E0F1G2H3J4K5

$ chklist task start 01JRM7A2B4C6D8E0F1G2H3J4K5
# RED: AuthService tests

**ID:** 01JRM7A2B4C6D8E0F1G2H3J4K5
**Feature:** 01JRM5X9K3P7Q2W4N8B6T0YGAH
**Status:** running
**Retries:** 0

## Content

Write failing tests for AuthService.Login and AuthService.Refresh...
```

No file reads. No glob patterns. No guessing filenames. Just the data the agent needs, nothing more.

## Install

```bash
go install github.com/JLugagne/chklist/cmd/chklist@latest
```

Requires Go 1.25+.

## Storage

Everything lives in `.chklist/tasks.db` — a single [bbolt](https://github.com/etcd-io/bbolt) file in the current directory. No external database, no network, no setup. Delete the directory to start fresh.

## Features and Tasks

chklist has two levels of hierarchy:

- **Features** are high-level work items (a product feature, a user story, a milestone). They form a DAG — a feature can have multiple parents, and cycles are rejected.
- **Tasks** are units of work within a feature (write tests, implement handler, run review). They move through a clear lifecycle: pending → running → done (or blocked if something goes wrong).

### Feature Commands

```bash
# Create a feature — pipe the full spec from stdin
echo "Implement JWT-based auth with refresh tokens" | chklist feature create "User Authentication"
# Returns: 01JRM5X9K3P7Q2W4N8B6T0YGAH

# List all features
chklist feature list
# | ID | Title | Parent |
# | --- | --- | --- |
# | 01JRM5... | User Authentication |  |
# | 01JRM6... | RBAC | 01JRM5... |

# List with descriptions instead of parents
chklist feature list --content

# Show full details for a single feature (includes computed status)
chklist feature show <id>

# Show feature + all its tasks in one call
chklist feature show <id> --tasks

# Set dependencies — auth must finish before RBAC can start
chklist feature link <auth-id> <rbac-id>

# Remove a dependency
chklist feature unlink <auth-id> <rbac-id>

# Check computed status
chklist feature check <id>
# Returns: pending, ready, blocked, or done

# Find all features ready to work on
chklist feature next

# Delete a feature and all its tasks
chklist feature delete <id>
```

### Task Commands

#### Normal flow

```bash
# Create a task — pipe instructions from stdin
echo "Write failing tests for AuthService..." | chklist task create <featID> "RED: AuthService tests"
# Returns: 01JRM7A2B4C6D8E0F1G2H3J4K5

# Create with dependencies
chklist task create <featID> "GREEN: AuthService impl" --depends-on <scaffoldTaskID>,<testTaskID>

# Find pending tasks whose dependencies are all done
chklist task next <featID>
# Returns one ULID per line

# Claim a task and get full details (marks it running — no other agent can claim it)
chklist task start <taskID>
# Returns: title, status, content (including any update trace), dependency summaries

# Mark done — prints next pending task IDs and next ready feature IDs
chklist task done <taskID>

# Store a completion summary
echo "Implemented AuthService, 12 tests passing" | chklist task summarize <taskID>
```

#### Listing and inspecting

```bash
# List tasks for a feature
chklist task list <featID>
# | ID | Title | Status | Retries |
# | --- | --- | --- | --- |
# | 01JRM7... | RED: AuthService tests | pending | 0 |
# | 01JRM8... | GREEN: AuthService impl | pending | 0 |

# Filter by status
chklist task list <featID> --status pending
chklist task list <featID> --status running
chklist task list <featID> --status blocked

# List all blocked tasks across all features
chklist task blocked

# Inspect a task — full details: content, block reason, update trace, summary
chklist task inspect <taskID>

# Inspect with summaries of done dependencies
chklist task inspect <taskID> --with-deps
```

#### Recovery flow

```bash
# Something went wrong — block the task with a reason
echo "Test runner crashes on ARM, need different approach" | chklist task block <taskID>
# Task is now blocked. Retries incremented.

# List blocked tasks to find what needs attention
chklist task blocked
# | ID | Title | Feature | Retries |

# Inspect to see full context and block reason
chklist task inspect <taskID>

# Append new instructions (prepended with a separator so the full history is visible in task start)
echo "Use QEMU instead of native runner" | chklist task update <taskID>

# Unblock — back to pending (or error if max retries exceeded)
chklist task unblock <taskID>

# Pick it up again
chklist task next <featID>
chklist task start <taskID>
# Full content shown including original instructions + appended updates
```

#### Other

```bash
# Task dependencies
chklist task link <parentTaskID> <childTaskID>
chklist task unlink <parentTaskID> <childTaskID>

# Delete
chklist task delete <taskID>
```

### Global Stats

```bash
chklist stats
# features: 0 pending, 1 ready, 0 blocked, 1 done
# tasks: 0 pending, 0 blocked, 2 done
# next: 01JRM6X4P8Q2R5W7N3B9T1YGAH
```

One command, three lines. The orchestrator knows the full state of the project — including what to work on next — without reading a single file.

## Status Logic

Feature status is **computed**, never set manually:

| Status | Condition |
|---|---|
| **pending** | At least one parent feature is not done |
| **ready** | All parents done (or no parents), has incomplete tasks or no tasks yet |
| **blocked** | At least one child task is blocked |
| **done** | All child tasks are done (requires at least one task) |

Task status is **explicit** — set by commands:

| Status | Set by | Notes |
|---|---|---|
| **pending** | Default on creation; restored by `task unblock` | |
| **running** | `task start` | Exclusive claim — only one agent can hold this |
| **blocked** | `task block` | Requires a reason via stdin; retries incremented |
| **done** | `task done` | Terminal — cannot be reopened |

## Retry Circuit Breaker

Every `task block` increments the retry counter. When the counter hits the configured maximum, `task unblock` fails:

```bash
# task block always goes to blocked, retries++
echo "test failure" | chklist task block <id>     # retries: 1
echo "Use new approach" | chklist task update <id>
chklist task unblock <id>                          # OK → pending

echo "still failing" | chklist task block <id>    # retries: 2
echo "Try yet another way" | chklist task update <id>
chklist task unblock <id>                          # OK → pending

echo "same error" | chklist task block <id>        # retries: 3
chklist task unblock <id>                          # Error: task exceeded maximum retries
```

The task stays blocked. The agent moves on to productive work instead of burning tokens in an infinite retry loop.

### Configuration

Create `.chklist/config.json` next to the database:

```json
{
  "max_retries": 3,
  "db_timeout": 2
}
```

- `max_retries` — default 3. How many block/unblock cycles before the task is permanently stuck.
- `db_timeout` — default 2 (seconds). How long to wait for the database lock before failing. Prevents agents from hanging when another process holds the file.

## Content and Update Trace

Task instructions are stored in the database. When a task is updated after being blocked, new instructions are appended to the content with a separator — so `task start` always shows the full history in one read:

```bash
# Original instructions at creation
echo "Write failing tests for AuthService..." | chklist task create <featID> "RED: Tests"

# After blocking and diagnosis, append new instructions
echo "Skip the mock approach, use a real in-memory store" | chklist task update <taskID>

# task start shows everything
chklist task start <taskID>
# ## Content
#
# Write failing tests for AuthService...
#
# ---
#
# Skip the mock approach, use a real in-memory store
```

No more hunting through separate update files. The agent gets the complete instruction history in a single call.

## DAG Dependencies

Features form a directed acyclic graph. A feature can have multiple parents:

```bash
chklist feature link <auth-id> <dashboard-id>
chklist feature link <billing-id> <dashboard-id>
# Dashboard depends on both Auth and Billing
```

Cycles are rejected at link time:

```bash
chklist feature link <A> <B>  # OK: A is parent of B
chklist feature link <B> <A>  # Error: cycle detected in feature DAG
```

Deleting a feature cleans up references — child features that had the deleted feature as a parent are automatically updated.

## Task Dependencies

Tasks within a feature can depend on each other:

```bash
# Set at creation time
SCAFFOLD=$(echo "..." | chklist task create <featID> "Scaffold types")
TESTS=$(echo "..." | chklist task create <featID> "RED: Tests" --depends-on $SCAFFOLD)
IMPL=$(echo "..." | chklist task create <featID> "GREEN: Impl" --depends-on $SCAFFOLD,$TESTS)

# Or link after creation
chklist task link <parentTaskID> <childTaskID>
chklist task unlink <parentTaskID> <childTaskID>
```

`task next` only returns tasks whose dependencies are all done — the agent never picks up a task it can't start yet.

`task start` with `--with-deps` gives the full context from completed dependencies in one call:

```bash
chklist task start $IMPL --with-deps
```

Output:

```
# GREEN: Impl

**ID:** 01JRM8...
**Feature:** 01JRM5...
**Status:** running
**Depends On:** 01JRM7A..., 01JRM7B...

## Content

Implement AuthService to pass tests...

## Dependency Summaries

### Scaffold types (01JRM7A...) — done

Scaffold complete. All project files created...

### RED: Tests (01JRM7B...) — done

Red phase complete. All 8 tests compile and fail against stubs...
```

## Designed for AI Agents

chklist is purpose-built for AI coding pipelines. Every design decision optimizes for how agents actually work:

**Compact output.** Markdown tables, one-line statuses, ULID-only responses. Minimal tokens in, minimal tokens out.

**Computed status.** The agent never reasons about "is this feature done?" — it asks `feature check` and gets a word back. No parsing, no cross-referencing, no thinking tokens spent on project management.

**`feature next` and `task next` do the thinking.** Instead of reading a dependency graph, computing which features or tasks are unblocked, and deciding what to work on — one command, one answer.

**`task start` is an exclusive claim.** If a task is already running, no other agent can accidentally pick it up. Concurrency handled at the data layer, not in agent prompts.

**Full context in one read.** `task start` shows the complete instruction history including all updates appended after blocking. No piecing together separate files.

**`task blocked` for triage.** One command shows every blocked task across all features. The human or orchestrator can prioritize without scanning every feature individually.

**Retry limits.** A stuck task doesn't become an infinite token drain. Three attempts, then move on.

**No files to manage.** No risk of stale status in a markdown file after a crash. No dual-write bugs. No "which file has the canonical status?" confusion. The database is transactional.

## MCP Server

chklist can run as an [MCP](https://modelcontextprotocol.io) stdio server, exposing all operations as tools so any MCP-compatible client (Claude Desktop, Cursor, etc.) can use it directly without shell access.

```bash
chklist --mcp
```

All CLI operations are available as MCP tools with the same output format:

| Tool | Equivalent CLI |
|---|---|
| `feature_create` | `feature create` |
| `feature_list` | `feature list` |
| `feature_show` | `feature show [--tasks]` |
| `feature_delete` | `feature delete` |
| `feature_link` | `feature link` |
| `feature_unlink` | `feature unlink` |
| `feature_check` | `feature check` |
| `feature_next` | `feature next` |
| `task_create` | `task create [--depends-on]` |
| `task_list` | `task list [--status]` |
| `task_next` | `task next` |
| `task_start` | `task start [--with-deps]` |
| `task_inspect` | `task inspect [--with-deps]` |
| `task_blocked` | `task blocked` |
| `task_done` | `task done` |
| `task_block` | `task block` |
| `task_unblock` | `task unblock` |
| `task_update` | `task update` |
| `task_summarize` | `task summarize` |
| `task_delete` | `task delete` |
| `task_link` | `task link` |
| `task_unlink` | `task unlink` |
| `stats` | `stats` |

Domain errors are returned as `isError: true` responses so the model can see and recover from them.

To use with Claude Desktop, add to your `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "chklist": {
      "command": "chklist",
      "args": ["--mcp"]
    }
  }
}
```

## Architecture

- Go 1.25, [cobra](https://github.com/spf13/cobra) CLI
- [bbolt](https://github.com/etcd-io/bbolt) embedded key-value store
- ULIDs for all identifiers (monotonic, sortable)
- Hexagonal architecture (ports & adapters): CLI and MCP are separate inbound adapters over the same application service
- [modelcontextprotocol/go-sdk](https://github.com/modelcontextprotocol/go-sdk) v1.4.1 for MCP

## License

MIT
