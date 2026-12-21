```text
██╗  ██╗██████╗
██║ ██╔╝██╔══██╗
█████╔╝ ██████╔╝
██╔═██╗ ██╔═══╝
██║  ██╗██║
╚═╝  ╚═╝╚═╝   prompt pockets
```

**`kp` is a tiny macOS CLI for keeping reusable coding-agent prompts one
keystroke away.** It prints the prompt you ask for, copies the exact same body
to your clipboard after a read-back verification, and stays out of the way.

<!-- BEGIN KIT-MANAGED README BADGES -->
[![Last commit](https://img.shields.io/github/last-commit/jamesonstone/kp)](https://github.com/jamesonstone/kp/commits) [![Open issues](https://img.shields.io/github/issues/jamesonstone/kp)](https://github.com/jamesonstone/kp/issues) [![Pull requests](https://img.shields.io/github/issues-pr/jamesonstone/kp)](https://github.com/jamesonstone/kp/pulls) [![Release](https://img.shields.io/github/v/release/jamesonstone/kp)](https://github.com/jamesonstone/kp/releases)
<!-- END KIT-MANAGED README BADGES -->

No accounts. No sync service. No paste injection. Just local prompt utilities
that feel good in a shell.

## Why Use It?

- 🧠 Keep high-signal prompts in one predictable place.
- ✍️ Start a task from scratch in your editor with `kp task`.
- 📋 Copy prompt bodies only after `pbpaste` matches the expected text.
- 🪶 Use bare commands such as `kp review`, not a heavy command tree.
- 🧰 Create and edit your own Markdown prompts.
- 🔍 Inspect and stop processes by port when you need to clean up a dev server.
- 🏗️ Scaffold lightweight agent/review docs for other repos.
- 🔒 Stay local-only: no network calls, telemetry, or cloud storage.

`kp` is early, practical, and intentionally small. The current release targets
macOS because it depends on `pbcopy` and `pbpaste`.

## Install From Source

```sh
git clone https://github.com/jamesonstone/kp.git
cd kp
make build
./bin/kp
```

For a local `go install`:

```sh
make install
kp --version
```

## Quick Start

```sh
# open the interactive launcher
kp

# see the grouped help page
kp --help

# resolve unclear details from context; ask only when ambiguous and costly to get wrong
kp clarify

# ask the current coding agent to write a temporary Markdown handoff
kp handoff

# independently review the current branch or PR for correctness
kp review

# drive GitHub Copilot inline next suggestions in VS Code
kp inline

# iteratively refine subjective work until it converges on consumer quality
kp iterate

# coordinate context-derived PR merges and deployments
kp merge

# pre-authorize shipping the current task through merge and deploy
kp ship

# start a task from scratch in your editor
kp task

# print the blank task template
kp task --output-only > prompt.txt

# browse prompts interactively
kp list

# set up a Cursor cloud environment
kp cursor env-setup

# run a legacy prompt from the v0 compatibility namespace
kp v0 clarify

# inspect listeners on a port
kp find-port 4005

# add your own prompt
kp new rubber-duck

# preview repo support-file scaffolding
kp scaffold --dry-run
```

The launcher is a two-pane picker: prompts and commands on the left, each with
the command that runs it directly (`kp review`, `kp task`, `kp cursor env-setup`),
and a live preview of the selection on the right. Prompts, including `kp task`
and Cursor prompts, come first; Find port and Help sit under commands; legacy
`v0` prompts stay out. Colors
come from your terminal theme's basic palette, so they suit light and dark
backgrounds, and `NO_COLOR` turns them off.

`kp task` (formerly `kp init`, which still works) builds a prompt for a new
conversation, or a new task inside an existing thread. It opens the template
in your editor (`$KP_EDITOR`, `$EDITOR`, then `nvim`, then `vi`) with five
sections: objective, context the agent can't discover, invariants,
constraints, and definition of done. Write as much as you like under each
heading; blank lines and indentation are kept, and `<!-- comments -->` are
removed. Save and quit to print and copy the prompt. If a section is empty,
the file reopens with a note at the top; delete everything, or quit with
`:cq`, to cancel. The finished prompt leaves the approach to the agent and
closes by asking it to investigate independently, show evidence against your
definition of done, and stop to ask if that conflicts with an invariant.

| Key                          | Action                                   |
| ---------------------------- | ---------------------------------------- |
| `j`/`k`, `↑`/`↓`, Tab/Shift-Tab | Move (wraps at both ends)             |
| Enter                        | Run the selected item                    |
| Esc                          | Clear the filter, or leave               |
| Ctrl-C                       | Leave                                    |
| Type, or `/`                 | Filter by label or command               |
| Ctrl-D/Ctrl-U, PgDn/PgUp     | Scroll the preview                       |
| Home/End                     | First or last item                       |

The picker draws on the terminal directly, so stdout carries only the selected
prompt. Select Help for the complete command reference.

## Command Guide

| Command                    | What It Does                                                      | Best Used In                      | Status          |
| -------------------------- | ----------------------------------------------------------------- | --------------------------------- | --------------- |
| `kp`                       | Open the launcher for prompts (including `kp task`), Find port, and Help. | Interactive terminals             | ✅ ready        |
| `kp --help`                | Show the grouped help page without opening the launcher.          | Terminal discovery, docs, scripts | ✅ ready        |
| `kp task`                  | Start a task from scratch: fill in the template in your editor, then print and copy it. `kp init` is an alias. | Starting a coding-agent task      | ✅ ready        |
| `kp task --output-only`    | Print the blank task template without copying.                    | Pipes, scripts, local files       | ✅ ready        |
| `kp clarify`               | Print and copy a prompt instructing the agent to resolve unclear details from context and ask only when evidence is ambiguous and a wrong answer would be costly to correct. | Implementation tasks              | ✅ ready        |
| `kp handoff`               | Print and copy a prompt asking the coding agent to write a temporary Markdown handoff. | Resuming work in a fresh agent chat | ✅ ready        |
| `kp inline`                | Print and copy the high-performance prompt template for GitHub Copilot inline next suggestions in VS Code. | Drafting coding-agent prompts     | ✅ ready        |
| `kp iterate`               | Print and copy a convergent iteration prompt anchored on a cold consumer test, defect rubric, anti-bloat guardrail, and explicit stop condition. | Subjective rulesets, specs, docs, UI, refactors | ✅ ready        |
| `kp merge`                 | Print and copy the context-aware merge/deployment prompt.         | Cross-repo release coordination   | ✅ ready        |
| `kp review`                | Print and copy a read-only correctness review of the branch/PR against its target and stated intent. | Coding-agent chats              | ✅ ready        |
| `kp ship`                  | Print and copy the task-delivery pre-authorization prompt.        | Coding-agent chats that should land through merge | ✅ ready        |
| `kp cursor env-setup`     | Print and copy the Cursor cloud environment setup prompt.         | Cursor cloud environments         | ✅ ready        |
| `kp cursor`                | List Cursor-specific commands.                                     | Terminal discovery                | ✅ ready        |
| `kp v0 <name>`             | Print and copy a legacy prompt, unchanged from its former root command. | Existing habits and scripts       | ✅ ready        |
| `kp <name> --copy`         | Copy a prompt without printing it.                                | Shell aliases, scripts            | ✅ ready        |
| `kp <name> --print`        | Print a prompt without touching the clipboard.                    | Pipes, inspection                 | ✅ ready        |
| `kp find-port <port>`      | Inspect processes listening on a port and choose an action.       | Dev-server cleanup                | ✅ ready        |
| `kp port-find <port>`      | Alias for `kp find-port <port>`.                                  | Dev-server cleanup                | ✅ ready        |
| `kp list`                  | Open the two-pane prompt picker.                                  | Interactive terminals             | ✅ ready        |
| `kp list --no-fzf`         | Use the numbered fallback picker.                                 | Minimal terminals                 | ✅ ready        |
| `kp list --plain`          | Print prompt names, one per line.                                 | Scripts, completion experiments   | ✅ ready        |
| `kp list --verbose`        | Print `name`, `label`, and `source`.                              | Prompt audits                     | ✅ ready        |
| `kp new <name>`            | Create a user prompt in your editor.                              | Prompt authoring                  | ✅ ready        |
| `kp edit <name>`           | Edit a user prompt or promote a built-in first.                   | Prompt tuning                     | ✅ ready        |
| `kp rm <name>`             | Remove a user prompt; built-ins stay protected.                   | Prompt cleanup                    | ✅ ready        |
| `kp scaffold`              | Create reusable repo support files.                               | New or lightly configured repos   | ✅ ready        |
| `kp scaffold --dry-run`    | Preview scaffold actions without writing files.                   | Before touching a repo            | ✅ ready        |
| `kp scaffold --dir <path>` | Scaffold a specific directory.                                    | Scripts, test checkouts           | ✅ ready        |
| `kp scaffold --force`      | Overwrite scaffold files except `.gitignore`.                     | Refreshing support files          | ✅ ready        |
| `kp --version`             | Print version and commit metadata.                                | Diagnostics                       | ✅ ready        |
| Release packaging          | Homebrew, Goreleaser, GitHub releases.                            | Release automation                | 🚫 out of scope |
| Automatic paste            | Cmd+V injection into GUI apps.                                    | Focused apps                      | 🚫 out of scope |

## Built-In Prompts

| Prompt   | Label                                 | Status      |
| -------- | ------------------------------------- | ----------- |
| `clarify` | Clarify before implementing          | ✅ embedded |
| `handoff` | Create a temporary Markdown handoff   | ✅ embedded |
| `inline` | Drive Copilot inline suggestions in VS Code | ✅ embedded |
| `iterate` | Iterate toward convergence on subjective work | ✅ embedded |
| `merge`  | Context-aware PR merge and deployment | ✅ embedded |
| `review` | Independent branch/PR review          | ✅ embedded |
| `ship`   | Pre-authorize task delivery           | ✅ embedded |

### Cursor Prompts

`kp cursor` is the submenu for Cursor-specific commands. Each command prints
and copies its prompt, including `--print` and `--copy`.

| Command                 | Label                              |
| ----------------------- | ---------------------------------- |
| `kp cursor env-setup`   | Set up a Cursor cloud environment  |

### Legacy `v0` Prompts

These prompts moved under `kp v0` so their names are free for new root
commands. Each behaves exactly as its former root command did, including
`--print` and `--copy`. Running an old name at the root, such as `kp goal`,
reports where it moved unless you have a user prompt with that name.

`kp v0` always serves the built-in text. If you had edited one of these
prompts, your copy in the prompt library now answers at the root (for example
`kp goal`), and `kp v0 goal` still gives the original.

| Command            | Label                             |
| ------------------ | --------------------------------- |
| `kp v0 agent-handoff` | Agent-to-agent handoff         |
| `kp v0 chat-handoff`  | Chat-to-agent handoff          |
| `kp v0 clarify`       | Clarify before implementing    |
| `kp v0 continue`      | Continue autonomously          |
| `kp v0 goal`          | Construct an executable goal   |
| `kp v0 parentthread`  | Parent thread response         |
| `kp v0 plan`          | Drive plan to implementation-ready |
| `kp v0 pr`            | Pull request workflow          |
| `kp v0 punchlist`     | Punch list control loop        |
| `kp v0 status`        | Thread completion audit        |

Prompt names are bare commands. There is no `kp prompt ...` namespace.

Reserved names cannot be used for prompts: `cursor`, `help`, `init`, `list`,
`new`, `edit`, `rm`, `scaffold`, `prompt`, `task`, `v0`, and `version`. Rename a user
prompt named `init`, `task`, or `v0` before upgrading; reserved files cannot
load.

## Your Prompt Library

User prompts live here:

- `$XDG_CONFIG_HOME/kp/prompts/` when `XDG_CONFIG_HOME` is set
- `~/.config/kp/prompts/` otherwise

Use `--config <dir>` to read and write prompts under `<dir>/prompts` for one
invocation.

Prompt files are Markdown with optional YAML frontmatter:

```markdown
---
label: Clarify before implementing
---

Clarify before implementing. Stay in planning mode.
```

Only `label` is metadata. Frontmatter is not copied, printed, or previewed.
User prompts shadow built-ins with the same name.

## Repo Scaffolding

`kp scaffold` is a pocket-sized version of Kit's repo setup helpers. It writes
agent and review support files without turning the target into a Kit project.

Created when missing:

- `.env`
- `.envrc`
- `.coderabbit.yaml`
- `.github/pull_request_template.md`
- `.github/copilot-instructions.md`
- `AGENTS.md`
- `CLAUDE.md`
- `docs/agents/README.md`
- `docs/agents/WORKFLOWS.md`
- `docs/agents/RLM.md`
- `docs/agents/TOOLING.md`
- `docs/agents/GUARDRAILS.md`
- `docs/references/README.md`
- `docs/references/testing.md`
- `docs/references/tooling.md`
- `docs/references/external-systems.md`

`.gitignore` is append-only: existing lines are preserved, and missing local
environment or scratch patterns are added once. Existing files are skipped
unless `--force` is passed; `--dry-run` prints planned actions without writing
files.

Not created by `kp scaffold`: `.kit.yaml`, `.kit/`, global Kit config,
`docs/specs/`, `docs/notes/`, `docs/PROJECT_PROGRESS_SUMMARY.md`, and
`docs/CONSTITUTION.md`.

## Requirements

| Requirement                                   | Why                                                         |
| --------------------------------------------- | ----------------------------------------------------------- |
| macOS 13+ on `darwin/arm64` or `darwin/amd64` | Clipboard support uses macOS tools.                         |
| Go 1.26+                                      | Builds the local binary.                                    |
| `pbcopy` and `pbpaste`                        | Copy and verify prompt bodies.                              |
| `KP_EDITOR`, `EDITOR`, or `vi`                | Opens prompts for `new` and `edit`.                         |

## Development

```sh
make build
make test
go vet ./...
```

The project favors direct, boring Go: small packages, explicit errors, stable
CLI output, and tests around filesystem and clipboard boundaries.

## Contributing

Issues and pull requests are welcome while the project is young. Good changes
keep `kp` small, local-first, and easy to reason about.

Before opening a PR:

1. Run `make test`.
2. Run `go vet ./...`.
3. Update this README when command behavior changes.
4. Keep new dependencies rare and justified.
5. Check prompt changes against
   [`docs/references/coding-agent-prompts.md`](docs/references/coding-agent-prompts.md):
   keep only what the agent can't work out on its own.

## Exit Codes

| Code | Meaning                                                               |
| ---- | --------------------------------------------------------------------- |
| 0    | Success                                                               |
| 1    | User input or prompt data error                                       |
| 2    | Clipboard, platform, or system-command failure                        |
| 3    | Config, filesystem bootstrap, editor lookup, or no terminal for the picker |
| 130  | User cancellation; interactive pickers wave goodbye with a whimsical farewell |

## License

MIT. See [LICENSE](LICENSE).

## Maintainers

Maintained by [jamesonstone](https://github.com/jamesonstone).
