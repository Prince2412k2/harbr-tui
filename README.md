# Harbr TUI

Terminal UI for the Harbr deployment platform.  
Built with **Bubble Tea** (Go) + **Lipgloss** styling.

---

## Quick Start

```bash
# Install deps
make deps

# Run directly
make run

# Or build binary
make build
./harbr-tui
```

Requires **Go 1.22+**.

---

## Screens

| Key | Screen |
|-----|--------|
| `1` / `tab` | Apps list (default) |
| `2` | Deploy queue |
| `3` | Domains |
| `?` | Help overlay |
| `q` | Quit |

### Apps Screen
- **Sidebar** (left, 30ch): list of all apps with status dots
- **Content pane** (right): selected app summary, detail rows, stats

| Key | Action |
|-----|--------|
| `↑↓` / `j k` | Navigate app list |
| `L` | Open live logs for selected app |
| `e` | Open env vars editor |
| `r` | Trigger redeploy |
| `s` | Stop / start app |

### Logs View (press `L`)
- Service tabs for multi-service apps
- Live log streaming with follow mode
- Log levels colour-coded: INFO=cyan, WARN=amber, ERRO=red, DEBG=dim

| Key | Action |
|-----|--------|
| `f` | Toggle follow mode |
| `↑↓` | Scroll (disables follow) |
| `1/2/3` | Switch service tab |
| `c` | Clear log buffer |
| `esc` | Back to app summary |

### Env Vars (press `e`)
- Navigate rows, `enter` to edit inline
- Secret values masked as `••••••••`
- After editing: prompt to redeploy now or save only

| Key | Action |
|-----|--------|
| `↑↓` | Navigate |
| `enter` | Edit selected var |
| `n` | Add new variable |
| `d` | Delete selected var |
| `esc` | Cancel / back |

### Queue Screen
- Active deploy slots with animated progress bars
- Waiting queue
- Completed history (success / failed)

### Domains Screen
- Read-only overview
- TLS cert status per domain

---

## Architecture

```
harbr-tui/
  cmd/
    harbr-tui/
      main.go           ← tea.NewProgram entry point

  internal/
    models/
      models.go         ← shared types + mock data
    styles/
      styles.go         ← all lipgloss styles, colour tokens, helpers
    ui/
      model.go          ← root Bubble Tea model (Update / View / Init)
```

### Design Tokens

All colours match the HTML design guide:

| Token | Hex | Use |
|-------|-----|-----|
| `bg` | `#0e0e0c` | Terminal background |
| `bg2` | `#161613` | Bars, sidebars |
| `line2` | `#3a3a36` | Borders |
| `fg` | `#c8c4b4` | Default text |
| `fg-bright` | `#eae6d8` | Selected / heading text |
| `green` | `#4ade80` | Running status |
| `amber` | `#fbbf24` | Deploying / warnings |
| `red` | `#f87171` | Failed / errors |
| `blue` | `#60a5fa` | Queued / info |
| `cyan` | `#67e8f9` | Keys / env var names |
| `sel` | `#2a3a4a` | Selected item background |
| `sel-border` | `#3a6a9a` | Selected item border |

### Wiring to Real Backend

The mock data in `internal/models/models.go` is the extension point.  
Replace `MockApps()`, `MockDeploys()`, `MockLogs()`, etc. with real HTTP calls to the harbrd API.

Suggested additions:
- `internal/api/client.go` — typed HTTP client wrapping the harbrd REST API
- JWT token storage (e.g. `~/.harbr/token`)
- `tea.Cmd`-based async fetch (return a `tea.Cmd` that hits the API, send result as a `tea.Msg`)
- SSE/WebSocket subscription for live logs in `ViewLogs`

Example async fetch pattern:
```go
func fetchApps(client *api.Client) tea.Cmd {
    return func() tea.Msg {
        apps, err := client.ListApps()
        if err != nil {
            return errMsg(err)
        }
        return appsMsg(apps)
    }
}
```

---

## Font

IBM Plex Mono — same as the web UI. The terminal renderer uses whatever font the host terminal is configured with. Set IBM Plex Mono in your terminal emulator for a consistent look.
