---
kind: ruleset
slug: work-lane-gating
description: Route legacy work-lane references to the current Kit delivery contract.
status: active
applies_to:
  - git
  - github
  - pull-request
read_policy_default: conditional
---

# Work lane gating

## Purpose

Support earlier prompts that reference this rule by name.

## Applies When

A prompt or repository instruction refers to `work-lane-gating`.

## Rules

Use [delivery](delivery.md) for current issue, branch, worktree, and
pull-request procedures. The project uses a new human-assigned work lane by
default. A request to continue or repair an exact pull request uses that
pull request's existing issue, head branch, and linked worktree.

Before writing, verify the repository, issue, branch, owning linked worktree,
default base, and pull-request target. Keep the primary checkout read-only
for implementation. For merges, follow the [pull-request merge workflow](../workflows/pull-request-merge.md).
