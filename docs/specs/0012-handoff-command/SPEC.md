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

## Goal

Add `kp handoff` as a built-in prompt that asks the current coding agent to
write a temporary Markdown handoff for an agent without the thread. The prompt
asks for the first concrete action up front, five ordered sections, links to
detailed evidence, and the absolute path to the file.

## Acceptance and validation

- [x] Embed the supplied body verbatim in `prompts/handoff.md`. Check exact
  `--print` bytes in the command test and against the built CLI.
- [x] Reuse standard printing and clipboard behavior. Check print and copy
  modes with a fake clipboard and verify the launcher, list, and help expose
  `handoff`.
- [x] Preserve the two `kp v0` handoff prompts. Run the existing exact-output
  tests for them.
- [x] Document the root command in the README and run the required local
  formatting, test, race, vet, and build checks.

## Implementation and delivery

Use the existing embedded prompt registry and standard execution path. The
coding agent receiving the prompt writes the handoff file. Use one work lane
because the asset, discovery, and output checks are tightly coupled. Deliver
`GH-72` in a ready pull request into `main`.

## Evidence

- Formatting, `go test ./...`, `go test -race ./...`, `go vet ./...`,
  `go build ./...`, `make build`, and `git diff --check` passed on macOS.
- With an empty temporary config, the built CLI emitted the approved
  `handoff --print` body with SHA-256
  `66c61b843a62a90e79f7feb315bad098c821a2559d0f6b4004a2419f5adb238d`.
  Both `v0` handoffs matched their embedded bodies. `list --plain` and
  `--help` showed the new command.
- Tests exercised clipboard verification and picker selection with injected
  fakes. Real clipboard acceptance was `SKIPPED`. Hosted correctness checks
  are unavailable because the repository has no validation workflow.
  Production validation is `NOT_APPLICABLE`.
