---
kit_metadata_version: 1
artifact: "spec"
workflow_version: 3
phase: "deliver"
feature:
  id: "0012"
  slug: "handoff-command"
  dir: "0012-handoff-command"
references:
  - id: "github-issue"
    name: "Add kp handoff prompt command"
    type: "external"
    target: "https://github.com/jamesonstone/kp/issues/72"
    relation: "supports"
    read_policy: "must"
    used_for: "issue and pull-request traceability"
    status: "active"
delivery_intent: "issue_branch_pr_ready"
---

# SPEC

## PURPOSE

Add `kp handoff` as a built-in prompt for writing a temporary Markdown handoff
for a coding agent that may lack the original chat.

## CONTEXT

Root prompts are embedded Markdown documents. The registry serves them through
the CLI, help, launcher, and list. The two longer handoff prompts live under
`kp v0`.

## REQUIREMENTS

- Emit the supplied prompt verbatim. It starts with the current goal and
  first concrete action and asks for five ordered sections, evidence links,
  and the absolute path to the handoff file.
- Reuse standard print and clipboard behavior and expose the new root prompt
  in help, the launcher, and the list.
- Preserve the two existing `kp v0` handoffs and document the new command.

## ACCEPTED PLAN

Embed `prompts/handoff.md`, update command discovery and its tests, document
usage in the README, and validate the built CLI with an empty config. Deliver
`GH-72` through PR #73 into `main`. Reconcile the Kit project files on the
same branch before merge and rebuild the local CLI from the merged code.

## DECISIONS

The coding agent receiving the prompt writes the temporary handoff. Reuse
the existing prompt execution path for output and clipboard handling.
Use the generated Kit contract and keep the project's merge and naming
guidance outside that contract.

## DISCOVERIES

The old tests rejected a root `handoff` command. The new exact-output test
takes its place and retains the separate legacy checks. Kit preserves edited
rules during reconciliation, so the custom merge rule stays in place.

## VALIDATION

- Formatting, `go test ./...`, `go test -race ./...`, `go vet ./...`,
  `go build ./...`, `make build`, and `git diff --check` passed on macOS.
- An empty-config run of the built CLI emitted the approved prompt with SHA-256
  `66c61b843a62a90e79f7feb315bad098c821a2559d0f6b4004a2419f5adb238d`.
  Both `v0` handoffs matched their embedded bodies. `list --plain` and
  `--help` showed the new command.
- Injected clipboard tests covered verification and picker selection.
  Real clipboard validation was `SKIPPED`. Hosted correctness checks are
  unavailable. Production validation is `NOT_APPLICABLE`.

## OUTCOME

`kp handoff` is a root command with the supplied prompt and the standard
`--print` and `--copy` flags. The current Kit contract is applied in PR #73.

## REPOSITORY MEMORY

The README explains command usage. This spec records the prompt contract
and output evidence.
