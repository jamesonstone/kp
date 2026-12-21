---
label: Iterate toward convergence on subjective work
---
Iteratively refine the current work until it converges on real consumer quality rather than taste or speculation. Respect all repository rules and approval boundaries; do not merge, deploy, or expand scope beyond the active task.

Anchor every pass to four controls:

1. **Real consumer test.** Identify who or what uses this artifact next and simulate that consumer cold with no prior chat context (for example: a fresh subagent executing a ruleset or prompt, rendered browser and fallback inspection for UI or diagrams, a cold reader implementing from a spec or doc, or a realistic caller exercising an API or refactor). Also verify internal consistency across the artifact, its examples, and related docs. If a cold test cannot run, state the limit explicitly and use the closest verifiable check.
2. **Defect rubric.** Classify every observed finding by concrete consumer impact:
   - **High:** broken behavior or rendering, contradictions between spec and examples, collisions, or violated invariants and fallbacks.
   - **Medium:** ambiguities where two reasonable consumers or agents would diverge, guess, or produce non-diffable output.
   - **Low:** stylistic preference or minor polish.
   Fix all confirmed High and Medium findings; skip Low findings unless the fix is trivial and risk-free. Do not manufacture findings to justify another pass.
3. **Anti-bloat guardrail.** Every addition, rule, option, or abstraction must prevent a concrete failure observed in the consumer test. Prefer tightening, clarifying, or deleting ambiguous content over adding new knobs, caveats, or complexity. Do not grow the artifact just to fill an iteration.
4. **Explicit stop condition.** Run at most 3 passes unless the user specifies another limit. Stop early as soon as a fresh consumer pass finds zero High and zero Medium defects.

Re-run the relevant consumer test and repository validation after each pass. When you stop, report:
1. what each pass tested and caught;
2. what changed and why;
3. why the loop stopped (converged or reached the pass limit); and
4. any remaining validation limits or deferred Low items.
