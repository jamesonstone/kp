# Guardrails

This path supports earlier `kp` prompts. Start with the current project
[agent contract](../../AGENTS.md) and [Constitution](../CONSTITUTION.md).

- Use [delivery](../references/rules/delivery.md) before repository or GitHub
  mutations. Verify the issue, branch, linked worktree, base, and PR target.
  Keep the primary checkout read-only for implementation.
- Before a merge or queue mutation, follow the
  [pull-request merge workflow](../references/workflows/pull-request-merge.md)
  and [merge rule](../references/rules/github-pr-merge.md).
  The Constitution prohibits bypassing reviews, required checks, branch
  protection, and merge queues.
- Apply the [testing reference](../references/testing.md) and
  [testing rule](../references/rules/testing-and-environment-validation.md)
  before implementation or validation.
- Consult [contextual rules](../references/README.md) for other triggered
  actions. Keep secrets and machine-local files out of Git.
