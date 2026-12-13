package cmd

import (
	"strings"
	"testing"
)

func TestClarifyPromptPrintsAndCopiesApprovedInstructions(t *testing.T) {
	const want = `Before and during implementation, when something about the task is unclear, first try to resolve it from the request, the project instructions, and the repository.

Ask a clarifying question when both conditions are true:
a. The evidence does not clearly favor one answer.
b. A wrong answer would be costly to correct: wrong behavior or scope, failed acceptance criteria, harm that is hard to reverse, or most of the work redone.

Otherwise, do not ask. Choose the best-supported answer and continue.

An open question stops only the work that depends on its answer. Do not guess that answer. In your final response, state each open question and each assumption that changed the behavior or scope of the result.
`

	fake := &fakeClipboard{}
	stdout, stderr, err := executeTestCommand(t, "clarify", "--print", withClipboard(fake))
	if err != nil {
		t.Fatal(err)
	}
	if stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
	if strings.Contains(stdout, "---") {
		t.Fatal("stdout includes frontmatter")
	}
	if stderr != "" || fake.copied != "" || fake.verified != "" {
		t.Fatalf("stderr = %q, clipboard copied = %q, verified = %q", stderr, fake.copied, fake.verified)
	}

	copyStdout, copyStderr, err := executeTestCommand(t, "clarify", "--copy", withClipboard(fake))
	if err != nil {
		t.Fatal(err)
	}
	if copyStdout != "" || fake.copied != want || fake.verified != want {
		t.Fatalf("stdout = %q, clipboard copied = %q, verified = %q", copyStdout, fake.copied, fake.verified)
	}
	if !strings.Contains(copyStderr, `Prompt "clarify" copied to clipboard.`) {
		t.Fatalf("stderr = %q", copyStderr)
	}

	fake = &fakeClipboard{}
	defaultStdout, defaultStderr, err := executeTestCommand(t, "clarify", withClipboard(fake))
	if err != nil {
		t.Fatal(err)
	}
	if defaultStdout != want || fake.copied != want || fake.verified != want {
		t.Fatalf("stdout = %q, clipboard copied = %q, verified = %q", defaultStdout, fake.copied, fake.verified)
	}
	if !strings.Contains(defaultStderr, `Prompt "clarify" copied to clipboard.`) {
		t.Fatalf("stderr = %q", defaultStderr)
	}
}
