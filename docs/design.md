# wtdev — design

**Status:** draft, pre-implementation
**Author:** Tasos Sangiotis
**Last updated:** 2026-05-04

## 1. Summary

`wtdev` is an open-source command-line tool that automates the dev-environment lifecycle for git worktrees in any Docker Compose project. A single static binary provides three modes — one-shot CLI, interactive TUI, and an optional background daemon — sharing one config file (`.wtdev.yml`) and one global state directory (`~/.config/wtdev/`).

The motivating workflow: a developer (or an agent like Claude Code) runs `git worktree add .worktrees/feat-foo …` to start work on a feature. With `wtdev` configured for the project and its daemon running, the new worktree's full Docker Compose stack comes up automatically (when the project opts in), reachable at a deterministic URL. The TUI dashboard shows every worktree across every registered project at a glance, with live container status, health probes, and one-keystroke up/down/logs/open actions.

Without the daemon, the same binary still works — auto-spinup is lost, but every other command runs by talking directly to git and Docker.

## 2. Goals

1. **Zero-friction worktree environments.** Creating a new worktree should not require remembering to run `make dev`, `cd`, copy secrets, or read a project-specific README. With auto-spinup enabled, the stack is up and reachable by the time the developer thinks to use it.
2. **Project-agnostic.** The tool itself knows nothing about Mechbase, Maintnode, or any specific stack. All project knowledge lives in a per-repo `.wtdev.yml` file.
3. **One binary, three modes.** CLI, TUI, and daemon ship as one statically linked Go binary. The daemon is optional — the CLI/TUI degrade gracefully when it's not running.
4. **Agent-friendly.** Imperative subcommands return structured progress and clear exit codes so automation (Claude Code, scripts, CI) can drive `wtdev` reliably.
5. **Cross-platform.** macOS and Linux are first-class. Windows works for CLI/TUI; daemon supervision is documented but secondary.

## 3. Non-goals (v1)

- Multi-host orchestration, remote daemons, multi-user authentication.
- Centralised log aggregation, log search, secrets management, resource quotas, auto-restart of crashed containers, worktree templating, GitHub PR integration, plugin system.
- v1 ships only the TUI as a dashboard (no web UI yet).
- v1 supports only Docker Compose runtimes; non-Docker (Tilt, devcontainers, raw `npm run dev`) is reserved as a config extension (`runtime: compose`) for future versions.

A more complete out-of-scope list is in §10.

## 4. Mental model and components

### 4.1 Three modes, one binary

| Mode | Persistence | Purpose |
|---|---|---|
| `wtdev <subcommand>` | one-shot | `init`, `register`, `list`, `status`, `up`, `down`, `logs`, `open`, `shell`, `new`, `rm` |
| `wtdev tui` | foreground interactive | live dashboard, keyboard-driven actions |
| `wtdev daemon` | background process | filesystem-watches `.git/worktrees/` for every registered repo, fires auto-spinup, polls Docker events and health probes |

The CLI and TUI each prefer to talk to the daemon over a Unix socket if it's running (so they read cached health and benefit from already-warm Docker connections), and fall back to direct git/Docker calls if it isn't. Without the daemon, auto-spinup-on-create is lost, but every other command still works.

### 4.2 State

- **Per-repo config:** `<repo>/.wtdev.yml` — committed to the repo so the team shares conventions. Schema in §6.
- **Global registry:** `~/.config/wtdev/projects.json` — list of repos `wtdev` knows about (paths, last-validated config hash). Updated by `wtdev register` / `wtdev unregister`.
- **State cache:** `~/.config/wtdev/state.db` — SQLite. Caches worktree last-seen state, user preferences (pinned worktrees), the list of "untracked" worktrees discovered after daemon downtime. Source of truth is always `git worktree list` + `docker ps`; the DB exists to make the TUI feel instant.
- **IPC:** `~/.config/wtdev/daemon.sock` — Unix domain socket; HTTP-over-unix-socket protocol (§5.4).
- **Logs:** `~/.config/wtdev/daemon.log` — JSON-line structured logs, rotated at 10 MB.

## 5. Daemon and worktree-detection mechanics

### 5.1 Detection signal

Every `git worktree add …` creates a metadata directory at `<repo>/.git/worktrees/<flat-name>/` containing `gitdir`, `HEAD`, `commondir`. The daemon `fsnotify`-watches `<repo>/.git/worktrees/` for each registered repo and treats subdirectory `Create`/`Write` events as a *signal to re-poll*, not the truth itself. After a 500 ms debounce window (events bundled per-path), the daemon runs `git worktree list --porcelain` and considers the worktree "ready" only when it appears in that output with a resolvable checkout path. That confirmed entry is the trigger for `auto_up: on_create`.

This indirection means we don't have to reason about the order in which git writes the various metadata files — `git worktree list` is git's own answer to "is this fully wired up?" and is cheap to call.

We deliberately do not watch the worktree's checkout directory (`<repo>/<worktrees_dir>/<flat-name>/`); checkouts can appear at filesystem-watch level before git has finished registering them.

### 5.2 Removal

`git worktree remove <name>` deletes both the checkout and the metadata directory. The same fsnotify watcher catches the `Remove` event on `.git/worktrees/<flat-name>/`. If the project's config has `auto_down: on_remove`, the daemon runs the configured `down` command first, then lets git finish pruning.

A periodic reconcile (`git worktree list` vs daemon state, every 60 s) catches manually-deleted worktree directories that didn't go through `git worktree remove`. Orphaned containers from those are also `down`'d.

### 5.3 Multi-project watching

On startup, the daemon reads `~/.config/wtdev/projects.json` and opens one fsnotify watcher per registered repo. When `wtdev register <path>` adds a new repo, the CLI sends `POST /projects` over the Unix socket; the daemon adds the watcher live. The daemon also watches `projects.json` itself, so manual edits are picked up.

### 5.4 Recovery on restart

When the daemon starts, it enumerates every registered repo's worktrees, diffs against the last-seen state in `state.db`, and:

- **Missed create events** are *not* retroactively turned into `up` actions. The new worktrees are recorded in the daemon's state with status `untracked` and surfaced in the TUI as "discovered while daemon was down — press `u` to bring them up". This is the conservative choice: `make dev` is heavy, and the user may have created a worktree for a 2-line docs fix that doesn't need a stack.
- **Missed remove events** *do* trigger cleanup. Containers belonging to a worktree whose checkout no longer exists are unreachable orphans regardless, so `down` is benign.
- **Crashed containers** for known worktrees are noted (status flips from `up` to `down`) but not auto-restarted. Use Docker's `restart: unless-stopped` for that.

Agents that explicitly want eager spinup call `wtdev up <name>` (which is also what `wtdev new --up` and the TUI's `u` keystroke do).

### 5.5 Container status streams

Two streams independently update the cache:

1. **Docker events (`/events` endpoint of the engine).** Real-time start/stop/die/health events. The daemon subscribes once per Docker host (just one in v1), filters by `label=com.docker.compose.project=<project>` for known projects, and updates `state.db` immediately.
2. **Health probes.** For every worktree whose config defines a `health:` URL, the daemon hits it on a configurable interval (default 15 s) with a 1 s timeout. 2xx → green, 5xx → red, no response or timeout → yellow. Configurable per-project via `health_interval:`; set to `0s` to disable.

### 5.6 IPC protocol

HTTP-over-unix-socket at `~/.config/wtdev/daemon.sock`. Plain JSON request/response bodies. Routes:

```
GET  /worktrees                     list everything
GET  /worktrees/{id}                detail
POST /worktrees/{id}/up             {wait_health: bool, timeout_s: int}
POST /worktrees/{id}/down           {volumes: bool}
POST /worktrees/{id}/logs           SSE stream
POST /projects                      register a repo
DELETE /projects/{path}             unregister
GET  /events?stream=1               SSE stream of all daemon events
GET  /health                        liveness
```

Why HTTP: every contributor knows how to debug it with `curl --unix-socket`. No custom protocol means no custom debug tools.

### 5.7 Daemon supervision

`wtdev daemon install` writes the appropriate unit file for the platform:

- **macOS:** `~/Library/LaunchAgents/dev.wtdev.daemon.plist`, KeepAlive=true, RunAtLoad=true.
- **Linux:** `~/.config/systemd/user/wtdev.service`, `Restart=on-failure`. User must `loginctl enable-linger $USER` for it to survive logout — `wtdev daemon install` prints a hint if linger isn't enabled.
- **Windows:** documented manual setup; not auto-installed in v1.

When supervised by launchd or systemd, the daemon runs in the foreground and the supervisor handles restart and stdout/stderr capture. `wtdev daemon (start|stop|restart|status|logs|uninstall)` are direct controls that talk to the supervisor when one is installed and fall back to direct fork-and-detach (with a pidfile at `~/.config/wtdev/daemon.pid`) otherwise.

## 6. Config schema (`.wtdev.yml`)

YAML, committed to the repo. Comments preserved by `goccy/go-yaml`. Validation runs on every read; one bad config makes that one project show as `error` in `wtdev list` but does not crash the daemon.

### 6.1 Minimum viable config

```yaml
name: my-app
up:   docker compose up -d
down: docker compose down
```

Every other field has a sensible default.

### 6.2 Full schema (annotated, mechbase example)

```yaml
# ─── Identity ───────────────────────────────────────────
name: mechbase                  # required; [a-z0-9-]+, max 32 chars (DNS + filesystem safe)

# ─── Worktree layout ────────────────────────────────────
worktrees_dir: .worktrees       # default: .worktrees (relative to repo root)
slug_from: dirname              # default: dirname
                                # options: dirname | branch | regex:<pattern>
                                # regex must capture exactly one group

# ─── Lifecycle commands ─────────────────────────────────
# All run with cwd = the worktree's checkout directory.
# Auto-exported environment: WTDEV_NAME, WTDEV_SLUG, WTDEV_PROJECT,
# WTDEV_HOSTNAME, WTDEV_BRANCH.
up:    make dev                 # required
down:  make dev-down            # required
logs:  make dev-logs            # optional; default: docker compose logs -f
shell: make dev-shell           # optional; default: docker compose exec web bash

# ─── Discovery ──────────────────────────────────────────
url:    http://{slug}.mechbase.localhost           # for `wtdev open`
health: http://{slug}.mechbase.localhost/ping      # green/yellow/red status
health_interval: 15s            # default 15s; set 0s to disable

# ─── Container association ──────────────────────────────
project_name: mechbase-{slug}   # default: "{name}-{slug}"
                                # used as COMPOSE_PROJECT_NAME and to filter
                                # `docker ps` by label
                                # com.docker.compose.project=<this value>

# ─── Auto behaviour (per-project defaults) ──────────────
auto_up:   on_create            # default: never. options: never | on_create
auto_down: on_remove            # default: on_remove. options: never | on_remove
```

### 6.3 Templating

Variables available in `url:`, `health:`, `project_name:`, and the env exported to commands:

| Variable | Source |
|---|---|
| `{name}` | `name:` from config |
| `{slug}` | derived per `slug_from:` (e.g., `feat-hero-pulse` for `.worktrees/feat-hero-pulse`) |
| `{project}` | computed `project_name:` (e.g., `mechbase-feat-hero-pulse`) |
| `{branch}` | current branch in the worktree |

Auto-exported environment variables (available to all lifecycle commands):

| Variable | Resolves to |
|---|---|
| `WTDEV_NAME` | `{name}` |
| `WTDEV_SLUG` | `{slug}` |
| `WTDEV_PROJECT` | `{project}` |
| `WTDEV_BRANCH` | `{branch}` |
| `WTDEV_HOSTNAME` | host portion of templated `url:`, or empty if `url:` is unset |
| `WTDEV_URL` | full templated `url:`, or empty if unset |
| `COMPOSE_PROJECT_NAME` | same as `WTDEV_PROJECT` (so plain `docker compose` calls work) |

### 6.4 Defaults rationale

- `auto_up: never` is the new-user-safe default. Mechbase opts in by setting `on_create`. A user who installs `wtdev` and runs `wtdev init` should never be surprised by stacks coming up uninvited.
- `auto_down: on_remove` is safe in all cases. The worktree is gone; the containers are unreachable orphans; cleanup is benign.

### 6.5 `wtdev init` flow

Run inside a repo with no `.wtdev.yml`:

1. Detect `Makefile` and grep for a `dev:` target. Detect `docker-compose.yml` / `compose.yaml`.
2. Prompt for `name` (default = repo dirname).
3. Suggest `up`/`down` based on detection (`make dev` vs `docker compose up -d`).
4. Ask for hostname pattern (offer to leave blank if no proxy is in use).
5. Ask `auto_up?` (yes → `on_create`, no → `never`).
6. Write `.wtdev.yml`, suggest `git add .wtdev.yml`, run `wtdev register .` so the daemon picks it up.

## 7. CLI surface

### 7.1 Subcommands

```
# Setup
wtdev init                    Interactive: write .wtdev.yml in current repo
wtdev register [path]         Add repo to global registry (default: cwd)
wtdev unregister [path]       Remove repo from registry; does NOT delete .wtdev.yml
wtdev config                  Validate current repo's .wtdev.yml; print effective config

# Daily verbs (target = a worktree)
wtdev list                    Table of every worktree across every project
wtdev status [<wt>]           Detailed status (one wt or all). --json for machine output.
wtdev up <wt>                 Bring stack up. Blocks until health is green
                              (or, if no health: configured, until `docker ps`
                              shows all configured containers running).
                                --no-wait      return after `up -d` returns
                                --timeout 120  readiness-wait timeout in seconds
wtdev down <wt>                 --volumes      docker compose down -v
wtdev logs <wt>                 --no-follow    tail and exit
wtdev open <wt>               Open url: in browser
wtdev shell <wt>              Run the configured shell command

# Worktree lifecycle
wtdev new <name>              git worktree add + register + optional up
                                --branch <b>   check out / create branch
                                --base <ref>   base ref for new branch
                                --up | --no-up override auto_up for this one
                                --wait-health  block until green (implies --up)
wtdev rm <wt>                 git worktree remove + auto_down cleanup
                                --force        even with uncommitted changes
                                --keep-stack   skip the down step

# TUI / daemon
wtdev tui                     Interactive dashboard
wtdev daemon (start|stop|restart|status|logs|install|uninstall)
wtdev version
```

### 7.2 Worktree resolution

`<wt>` accepts, in priority order, and must resolve uniquely:

1. Flat directory name (e.g., `feat-hero-pulse`).
2. Branch name (e.g., `fix/hero-pulse-chip-only`).
3. Path (relative or absolute).
4. Project-qualified — `mechbase/feat-hero-pulse` — only required when ambiguous.

If `<wt>` is omitted and the current working directory is inside a worktree, that worktree is used. Ambiguous input exits with the candidate list.

### 7.3 Agent ergonomics

`wtdev new` and `wtdev up` are the verbs an agent will reach for most.

- Default progress output is human-readable on stdout/stderr.
- `--json` switches to one structured event per stdout line: `{"event":"compose_up_started","worktree":"feat-foo","ts":"…"}` etc. Final line is `{"event":"done","ok":true}` or `{"event":"done","ok":false,"error":"…"}`.
- Exit code is non-zero on failure with a clear message (e.g., `health probe failed after 120s`).
- `wtdev up <wt> --wait-health --json` is the canonical "stack is ready" signal.

## 8. TUI

Built with `charmbracelet/bubbletea` + `bubbles` + `lipgloss`. Single-pane vertical layout: table of worktrees on top, detail panel for the selected row in the middle, log tail at the bottom, keybinding footer. The TUI subscribes to the daemon's `GET /events?stream=1` SSE stream and re-renders on each event — no polling. Without the daemon, the TUI shows a banner ("daemon not running — actions will run inline; start with `wtdev daemon start`") and falls back to direct git/Docker calls.

### 8.1 Layout

```
┌─ wtdev ───────────────────────── 9 worktrees · 3 up · 1 starting · 5 down ─┐
│  PROJECT     WORKTREE                       BRANCH                  STATUS │
│  mechbase    (main)                         main                    ● up   │
│▶ mechbase    feat-hero-pulse                fix/hero-pulse-chip…    ● up   │
│  mechbase    feat-maintnode-device-add      feat/maintnode-devi…    ◐ start│
│  mechbase    fix-staging-ping-blocking      fix/staging-ping-bl…    ○ down │
│  mechbase    feat-measurement-new-screen    feat/measurement-ne…    ○ down │
│  maintnode   (main)                         main                    ⊘ untrk│
│                                                                            │
│ ── feat-hero-pulse ──────────────────────────────────────────────────────  │
│ URL    http://feat-hero-pulse.mechbase.localhost  ↗                        │
│ Stack  mechbase-feat-hero-pulse · 5/5 up · health 200 OK (4s ago)          │
│ HEAD   7e6162e fix(point-hero): pulse only the status chip on critical     │
│                                                                            │
│ ── log tail ─────────────────────────────────────── (press L to expand) ── │
│ web-1     | INFO GET /asset/123 200 42ms                                   │
│ celery-1  | INFO Task measurements.recompute received                      │
│                                                                            │
│ [u] up  [d] down  [l] logs  [o] open  [s] shell  [n] new  [Del] rm         │
│ [/] filter   [Space] mark   [U/D] bulk up/down   [?] help   [q] quit       │
└────────────────────────────────────────────────────────────────────────────┘
```

### 8.2 Status icons and colors

- `● up` (green) — all configured containers running, health probe green
- `◐ start` (yellow, animated spinner) — `up` in progress
- `○ down` (gray) — no containers
- `✗ error` (red) — containers crashed or health red
- `⊘ untrk` (blue) — discovered after daemon restart, never seen alive

When `health:` is unconfigured, the status column reflects only container state and the health dot is hidden.

### 8.3 Interaction

- Arrows / `j` / `k` to move; `Enter` expands details (full URL list, container table, recent events).
- `/` enters fuzzy filter (matches across project, worktree name, branch).
- `Space` toggles row mark; uppercase keys (`U`, `D`) act on marked rows. Unmarked → action targets the cursor row.
- `L` expands the log tail into a full-screen stream view; `Esc` returns.
- `n` opens a modal: project picker → worktree name → branch → "[x] Bring up after create".
- `Del` triggers `wtdev rm` with confirmation.

## 9. Tech stack and distribution

### 9.1 Language: Go

Reasons:

- Single statically-linked binary cross-compiled to all targets.
- The cluster of OSS tools closest in shape (`lazydocker`, `k9s`, `lazygit`, `dive`, `ctop`) are all Go — patterns and contributors are familiar.
- `charmbracelet/bubbletea` is the most polished TUI stack in any language.
- `fsnotify`, `docker/docker/client`, and HTTP-over-unix-socket are first-class.
- Pure-Go SQLite (`modernc.org/sqlite`) keeps cross-compile painless — no CGO.

Rust was the strongest alternative; Python and TS were rejected due to distribution friction (heavy bundles, runtime requirements).

### 9.2 Key libraries

| Concern | Library |
|---|---|
| CLI subcommands, help, completion | `spf13/cobra` |
| TUI core | `charmbracelet/bubbletea` |
| TUI widgets | `charmbracelet/bubbles` (table, list, textinput, spinner) |
| TUI styling | `charmbracelet/lipgloss` |
| Interactive forms (init wizard) | `charmbracelet/huh` |
| Filesystem watching | `fsnotify/fsnotify` |
| YAML config | `goccy/go-yaml` (better errors, comment-preserving) |
| Docker engine | `docker/docker/client` (official SDK) |
| IPC | stdlib `net/http` + custom Unix-socket dialer |
| SQLite | `modernc.org/sqlite` (pure Go, no CGO) |
| Logging | stdlib `log/slog` for daemon JSON; `charmbracelet/log` for dev pretty output |
| Release pipeline | `goreleaser` |

### 9.3 Repo layout

```
wtdev/
├── cmd/wtdev/                  entrypoint + cobra subcommand registration
│   ├── main.go
│   ├── init.go                 wtdev init
│   ├── up.go                   wtdev up
│   ├── …
│   └── tui.go                  wtdev tui (dispatches into internal/tui)
├── internal/
│   ├── config/                 .wtdev.yml parsing, validation, defaults
│   ├── registry/               ~/.config/wtdev/projects.json
│   ├── state/                  SQLite schema + queries
│   ├── git/                    wrapper over `git worktree …`
│   ├── docker/                 Docker SDK + events stream subscriber
│   ├── daemon/                 watcher, scheduler, IPC server
│   ├── ipc/                    HTTP-over-unix-socket client + server
│   ├── proc/                   command runner with WTDEV_* env injection
│   └── tui/                    Bubble Tea models, views, update functions
├── docs/
│   ├── design.md               this document
│   ├── config-reference.md
│   └── architecture.md
├── .goreleaser.yml
├── Makefile                    contributor convenience
├── go.mod
├── go.sum
├── LICENSE                     MIT
└── README.md
```

### 9.4 Distribution

```
brew install tsangiotis/wtdev/wtdev      # primary; brew tap repo homebrew-wtdev
scoop install wtdev                      # scoop bucket repo scoop-wtdev
go install github.com/tsangiotis/wtdev@latest   # for Go users
```

Each GitHub release (cut by `goreleaser`) produces signed binaries for `darwin-{amd64,arm64}`, `linux-{amd64,arm64}`, `windows-amd64`, plus a brew formula bump and scoop manifest update in their respective tap repos. `.deb` and `.rpm` packages built via `nfpm`. AUR / nixpkgs / Chocolatey added later if there's demand.

### 9.5 License

MIT. Matches the niche (k9s, lazygit, lazydocker), removes contributor friction, no patent clauses to worry about for a tool of this scope.

### 9.6 GitHub repository

`github.com/tsangiotis/wtdev` for the main code. Brew tap and scoop bucket live in `github.com/tsangiotis/homebrew-wtdev` and `github.com/tsangiotis/scoop-wtdev` respectively (auto-managed by goreleaser).

## 10. Out of scope for v1

### 10.1 Deferred (probable v2)

| Feature | Why not v1 |
|---|---|
| Lifecycle hooks (`pre_up` / `post_up` / `pre_down` / `post_down`) | The configured `up` command can already do its own setup; we'll add hooks the first time a real user asks. |
| Per-worktree config override (`<wt>/.wtdev/local.yml`) | The `--up` / `--no-up` flags on `wtdev new` cover the immediate need. |
| Multi-stack composition (one project, several compose stacks) | Reserved as a `stacks: [...]` schema extension; v1 = one stack per worktree. |
| Non-Docker runtimes (Tilt, devcontainers, raw `npm run dev`) | v1 commits to Docker Compose. Reserve `runtime: compose` in config so a future `runtime: tilt` is a clean addition. |
| Web UI on `localhost:9090` | Daemon is already an HTTP server; a small lift later. TUI suffices for v1. |
| Notifications (`notify: on_unhealthy`) | Opt-in noise; add when there's demand. |

### 10.2 Explicit non-goals

| Feature | Reasoning |
|---|---|
| Secrets management | Out of scope. `wtdev` runs your `up` command and gets out of the way. If you have a secrets workflow, call it from `up`. |
| Log aggregation / search across containers | `wtdev logs` forwards to the configured `logs` command. Centralized log storage is a different product. |
| Resource quotas | The user decides. We may surface a passive warning in the TUI footer when system memory is tight, but won't block. |
| Auto-restart on container crash | That's `restart: unless-stopped` in compose. Wtdev observes; Docker decides. |
| Worktree scaffolding / templates | `wtdev new` is `git worktree add` + register + optional up. Templating is the user's `post_up` once we have hooks. |
| GitHub PR integration | Possible separate `wtdev-gh` plugin once we have a plugin system. |

### 10.3 Outside the architecture

| Thing | Why not (ever) |
|---|---|
| Multi-host / remote daemon | One daemon per local machine. Teammates share the `.wtdev.yml` via the repo and run their own daemons. |
| Authentication / multi-user on shared box | Single-user assumption. Standard Unix file permissions on `~/.config/wtdev/` are the security model. |
| Plugin system | YAGNI until contributors ask for it. |

## 11. Open questions and future work

- **Brew tap auto-publish on tag.** Goreleaser supports it but needs a `HOMEBREW_TAP_GITHUB_TOKEN`. Decide whether we use a personal access token or a fine-grained token at first release time.
- **Health probe authentication.** Some apps gate `/ping` behind auth. Out of scope for v1; document as a known limitation. Future: optional `health_headers:` in config.
- **Telemetry.** We deliberately collect none. If we later want anonymous install / version metrics, design opt-in + transparent.
- **Symlinked / case-sensitive filesystem edge cases.** macOS APFS is case-insensitive by default; need to ensure slug derivation and Docker label filtering are case-consistent. Validate with a Linux integration test.

## 12. Glossary

- **Worktree** — a `git worktree` checkout. Stored at `<repo>/.worktrees/<flat-name>/` by convention; the corresponding metadata lives at `<repo>/.git/worktrees/<flat-name>/`.
- **Stack** — the set of Docker containers brought up by a single project's `up` command, identified by Docker Compose project name (default `<wtdev-name>-<slug>`).
- **Slug** — the per-worktree string used in `{slug}` templating; derived from the worktree's directory name by default.
- **Daemon** — the long-running `wtdev daemon` process. Optional; supervises auto-spinup and caches container state.
- **Untracked worktree** — a worktree that exists on disk but was never recorded by the daemon (typically because it was created while the daemon was down).
