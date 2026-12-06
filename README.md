# jamri

A time tracker for the command line. Start a task, pause for lunch, stop when you are done, and look back at where the day went. One command per action, no daemon, and the history lives in a local SQLite file.

![jamri status and history](docs/screenshot.png)

## Installation

Requires Go 1.27+ and a C compiler, because the SQLite driver uses CGO.

```sh
CGO_ENABLED=1 go install github.com/pr0sp3ro/jamri/cmd/jamri@latest
```

The binary goes to `$(go env GOPATH)/bin`. From a clone, `./scripts/install.sh` builds it into `~/.local/bin` instead, which is also where the optional shutdown service expects it.

## Tracking time

```sh
jamri start dev "API pagination"     # start a task, the category is optional
jamri pause lunch                    # pause, without a reason it asks for one
jamri resume
jamri status                         # API pagination  01:23:45, or idle
jamri stop
```

Starting a new task ends the current one, so switching is a single command. Pauses do not count as work time. `start`, `stop`, `resume` and `add` print nothing on success, which keeps them script-friendly.

Elapsed time keeps running through sleep and shutdown until you stop the task. To stop it automatically when you log out or shut down, enable the systemd user service with `./scripts/enable-shutdown-stop.sh`.

## What you can do

- **Rate how the work went.** `jamri stop --quality good --focus high` saves free-text notes on the task you are ending. `start` accepts the same options for the task it replaces.
- **Timebox a task.** `jamri start reading "Rust book" --max-time 45m` shows a desktop notification and plays a sound once 45 minutes of work have passed. The check runs on `jamri status`, so it needs a status bar that calls it regularly.
- **Log work after the fact.** `jamri add meetings "Sprint planning" --from 12:00 --to 13:00` records a finished task for today, or for another day with `--date 2026-12-03`. Overlapping an existing task is rejected.
- **Fix a mistake.** `jamri edit 42 --name "Code review" --category dev` changes the name, category, quality or focus of a finished task. IDs are shown in history.
- **Group work by category.** Categories are created on first use. `jamri category list`, `add` and `rename` manage them, and a rename applies to past tasks too.

## History

```sh
jamri history                         # today
jamri history yesterday
jamri history week                    # since Monday
jamri history month
jamri history 2026-12-01 2026-12-06   # inclusive range
jamri history week --details          # with quality, focus and every pause
```

Each day gets its own table with work and pause totals. Tasks running past midnight are split across days for display. A task that is still open shows `active` or `paused` as its end time.

## Status bars

`jamri status` prints one line, so any bar can show it. Run it every second to get a ticking clock.

**tmux**:

```tmux
set -g status-right "#(jamri status)"
set -g status-interval 1
```

**Waybar**:

```json
"custom/jamri": {
  "exec": "jamri status",
  "interval": 1
}
```

**dmenu**, bound to a key in your window manager:

```sh
#!/usr/bin/env bash
set -euo pipefail

choice=$(printf 'start\npause\nresume\nstop\n' | dmenu -i -p 'jamri:') || exit 0

case "$choice" in
  start)  name=$(dmenu -p 'Task:' </dev/null) && [[ -n "$name" ]] && jamri start "$name" ;;
  pause)  reason=$(dmenu -p 'Reason:' </dev/null) || exit 0; jamri pause "$reason" ;;
  resume) jamri resume ;;
  stop)   jamri stop ;;
esac
```

## Storage

The database is created at `~/.local/share/jamri/jamri.sqlite3` (or `$XDG_DATA_HOME/jamri/jamri.sqlite3`) and upgraded automatically when jamri is updated. Times are recorded in the local timezone. If the system clock jumps backward, new timestamps are held at the latest recorded one, so the order of events is preserved.

## License

[MIT](LICENSE)
