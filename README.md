# wtdev

> Worktree-aware dev environment manager for Docker Compose projects. **Pre-alpha — Phase 1 (CLI MVP).**

Manage Docker Compose dev environments across all your `git worktree` checkouts from one CLI. See [`docs/design.md`](docs/design.md) for the full design.

## Status

This phase ships the CLI verbs `init`, `register`, `unregister`, `list`, `up`, `down`, `open`, `version`. The daemon (auto-spinup) and the TUI dashboard are coming in Phases 2 and 3. See `docs/plans/` for the roadmap.

## Install (from source)

```bash
git clone https://github.com/tsangiotis/wtdev.git
cd wtdev
make build
sudo install bin/wtdev /usr/local/bin/wtdev   # or copy somewhere on $PATH
```

Requires Go 1.22+, Docker (for runtime), and git.

## Quickstart

```bash
# Inside your project repo:
wtdev init --name myapp \
           --up 'docker compose up -d' \
           --down 'docker compose down' \
           --url 'http://{slug}.myapp.localhost'

# Then anywhere:
wtdev list                       # all worktrees across all registered projects
wtdev up <worktree>              # runs the configured up command
wtdev down <worktree>            # runs the configured down command
wtdev open <worktree>            # opens the URL in your browser
```

`<worktree>` can be the flat directory name (`feat-foo`), the branch name (`feat/foo`), an absolute path, or `<project>/<flat-name>` if names collide.

## Configuration

See [`docs/design.md` §6](docs/design.md) for the full `.wtdev.yml` schema. Minimum:

```yaml
name: myapp
up:   docker compose up -d
down: docker compose down
```

## License

MIT — see [`LICENSE`](LICENSE).
