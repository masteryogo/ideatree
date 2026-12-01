# ideatree

**English** · [Português (Brasil)](https://github.com/masteryogo/ideatree/blob/main/README.pt-BR.md)

[![npm version](https://img.shields.io/npm/v/%40masteryogo%2Fideatree?color=22C55E)](https://www.npmjs.com/package/@masteryogo/ideatree)
[![Release](https://github.com/masteryogo/ideatree/actions/workflows/release.yml/badge.svg)](https://github.com/masteryogo/ideatree/actions/workflows/release.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](https://github.com/masteryogo/ideatree)

**Tree-based ideation in the terminal** built on an **MCP Server + Watch-mode TUI** architecture sharing `.ideas/tree.json` as the single source of truth.

Keep working inside your favorite coding agent (**Antigravity**, **Claude Code**, or **Codex**) while your tree of ideas, critiques, and decisions is maintained in `.ideas/tree.json` — and **optionally** inspect and manipulate everything live in a side-pane TUI, with no Go installation or repo clone required.

![ideatree — MCP + TUI Watch Architecture](https://raw.githubusercontent.com/masteryogo/ideatree/main/docs/image.png)

> **Opening the TUI is not required:** once the MCP server is connected, your coding agent automatically starts and stops `ideatree mcp` in the background. You can use the full tree, cognitive modes, unblock triggers, and `export_spec` purely from chat — and open `ideatree watch` only when you want a live visual view or keyboard shortcuts.

## Why it exists

Linear chats are great for direct answers, but terrible for real thinking: good insights get buried in scrollback and models agree too quickly. **ideatree** adds a structured thinking mechanic without replacing your coding agent:

- **Tree thinking, not a flat list:** branch directions, prune weak paths, and shift focus without polluting context.
- **Controlled friction modes:** switch between *Divergent*, *Devil's Advocate*, and *Convergent* depending on the stage of the idea.
- **Live scratchpad:** decisions marked `accepted` stay pinned and compile into a clean `SPEC.md` with one command or shortcut.
- **Zero lock-in:** your coding agent still handles the model, authentication, and codebase context; `ideatree` only handles the graph and UX.

---

## Quick install (via npm / npx)

No Go toolchain or `git clone` needed. Prebuilt native binaries are delivered automatically via platform `optionalDependencies` (`win32-x64`, `darwin-arm64`, `darwin-x64`, `linux-x64`, `linux-arm64`), with no `postinstall` script.

### 1. Connect the MCP Server to your coding agent

**Antigravity (CLI & App)** — add to `~/.gemini/config/mcp_config.json`:

```json
{
  "mcpServers": {
    "ideatree": {
      "type": "stdio",
      "command": "npx",
      "args": ["-y", "@masteryogo/ideatree", "mcp"]
    }
  }
}
```

**Claude Code:**

```bash
claude mcp add ideatree -- npx -y @masteryogo/ideatree mcp
```

**Codex CLI** — add to `~/.codex/config.toml`:

```toml
[mcp_servers.ideatree]
command = "npx"
args = ["-y", "@masteryogo/ideatree", "mcp"]
```

### 2. Open the TUI in Watch mode *(optional)*

You **do not need** to open the TUI to use `ideatree` with your coding agent — the MCP server works standalone. Launch Watch mode whenever you want to inspect the tree live or prune/focus with the keyboard (even mid-session):

Run directly with `npx` (zero pre-install):

```bash
npx -y @masteryogo/ideatree watch
```

Or install globally for instant startup:

```bash
npm install -g @masteryogo/ideatree
ideatree watch
```

---

## Workflow

**Chat-only (nothing to open in the terminal):**
1. Open your coding agent in your project folder and ask it to start an `ideatree` session (e.g. *"use ideatree to explore ideas for X"*).
2. The agent creates and updates `.ideas/tree.json` automatically (branching, switching cognitive modes, accepting/pruning nodes, and generating `SPEC.md`).

**With the Watch-mode TUI in a side pane *(optional)*:**
1. Open a split pane in your terminal (Windows Terminal / tmux) in the project folder and run:
   ```bash
   ideatree watch
   ```
2. In the other pane, chat normally with your coding agent (or initialize a session manually):
   ```bash
   ideatree init "My new project" --summary "Initial context"
   ```
3. Navigate the tree in the TUI (`Enter` to switch focus, `a` to accept, `x` to prune, `m` to cycle modes) and keep chatting with the agent — it picks up the updated state automatically via `get_context()`.
4. When scope is locked, press `e` in the TUI (or run `ideatree export` / ask for `export_spec` in chat) to compile accepted decisions into `SPEC.md`.

---

## Cognitive modes and unblock triggers

| Mode | Posture applied to the coding agent |
| :--- | :--- |
| `divergent` | Generates breadth (3–5 distinct branches per turn) and orthogonal alternatives without premature filtering |
| `devil_advocate` | Attacks assumptions, hunts hidden complexity, and logs flaws as `critique` nodes before proposing solutions |
| `convergent` | Cuts bloat, promotes settled decisions to `accepted`, prunes secondary paths, and prepares `SPEC.md` |

Unblock triggers supported by `set_mode(mode, trigger)`:
- `invert_premise` — assumes the active node's core premise is inverted/wrong and branches from there
- `cut_scope_80` — cuts 80% of scope keeping only the core value
- `premortem` — assumes failure in 6 months and logs concrete failure causes as `critique`
- `first_principles` — reduces the problem to irreducible technical and user constraints

---

## MCP Tools

| Tool | Description |
| :--- | :--- |
| `init_session` | Creates `.ideas/tree.json` with root node `n1` |
| `get_context` | Returns active node, path to root, direct children, accepted scratchpad, and active mode directives |
| `add_nodes` | Inserts multiple nodes (`idea`, `decision`, `critique`, `question`) in a single atomic call |
| `update_node` | Updates status (`open`, `accepted`, `pruned`), type, title, or summary |
| `set_active_node` | Moves session focus (`active_node_id`) |
| `set_mode` | Switches cognitive mode and optionally fires an unblock trigger |
| `export_spec` | Compiles `accepted` nodes (ignoring `pruned` subtrees), open risks, and discarded paths into `SPEC.md` |

> All tools accept an optional `project_dir` parameter to target specific workspaces when the MCP server runs globally.

---

## TUI Shortcuts (`ideatree watch`)

| Key | Action |
| :--- | :--- |
| `j` / `k` or `↑` / `↓` | Navigate nodes |
| `g` / `G` | Jump to first / last node |
| `Enter` | Set selected node as `active_node_id` |
| `a` | Mark as `accepted` (promote to Scratchpad) |
| `x` | Prune branch (`pruned`) |
| `o` | Reopen node (`open`) |
| `m` | Cycle cognitive mode (`Divergent` → `Devil's Advocate` → `Convergent`) |
| `e` | Export `SPEC.md` |
| `r` | Reload manually from disk |
| `q` | Quit TUI |

---

## Development & Release

Build and test locally (requires Go):

```powershell
go vet ./...
go test -count=1 ./...
go build -o ideatree.exe ./cmd/ideatree
```

Build all npm packages locally into `dist/npm/`:

```powershell
node scripts/build-npm-packages.mjs --version 0.1.0
```

Publish a new version via GitHub Actions (`.github/workflows/release.yml`):

1. Configure the `NPM_TOKEN` repository secret with a **Granular Access Token** (`Read and write` + **Bypass 2FA** enabled).
2. Create and push a semver tag:
   ```powershell
   git tag v0.1.1
   git push origin v0.1.1
   ```
