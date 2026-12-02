---
label: Create a temporary Markdown handoff
---
Create a temporary Markdown handoff for a coding agent that may have no access to this thread. Open with the current goal and the **first concrete action** the agent should take.

Include the following in order:

1. **Goal and done criteria.** State what the user wants and how to verify completion.
2. **Resume point.** Give the repository, absolute worktree path, branch, current commit, relevant PR or issue links, and any uncommitted changes or work still running.
3. **Completed work and evidence.** Summarize what changed, why key decisions were made, and which checks passed, failed, or remain unverified. Link to the relevant files, CI runs, or logs.
4. **Remaining work.** List the next steps in order, including blockers and open decisions. Flag any state the next agent should recheck before acting.
5. **Permissions and boundaries.** Record what the user authorized, what remains on hold, and which actions require fresh approval.

Keep the main handoff short enough to scan in two minutes. Link to detailed evidence and omit secrets, raw logs, and conversation history that won’t affect the next action. Return the absolute path to the handoff file.
