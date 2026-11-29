# gh-release

A concurrent release tracker TUI. The application is provider-oriented so GitHub is an implementation, not the application model.

## Requirements

- Go 1.26+

## Run

```sh
go run ./cmd/gh-release
```

Optional GitHub authentication can be configured with `github.token`. Authentication is useful for avoiding the low unauthenticated API rate limit.

```toml
[github]
token = "ghp_..."

[gitlab]
token = "glpat-..."

[forgejo]
token = "..."

# Where release assets are saved (default: ~/Downloads).
download_dir = "/storage/emulated/0/Download"

concurrency = 4

[[repositories]]
provider = "github"
host = "github.com"
owner = "charmbracelet"
name = "bubbletea"
```

Results are cached in `~/.config/gh-release/cache.json`: the table renders instantly from the cache at startup, refreshes in the background, and rows whose fetch failed keep the cached release with a `stale` marker while the error is still reported in the status line.

Repositories without releases fall back to their latest tag, shown as `tag` in the status column.

Keys:

- `r` refresh
- `q` / `Ctrl-C` quit
- arrow keys / `j` / `k` navigate the table
