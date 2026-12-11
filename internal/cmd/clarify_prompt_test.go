package cmd

import (
	"strings"
	"testing"
)

func TestClarifyPromptPrintsAndCopiesApprovedInstructions(t *testing.T) {
	const want = "Before implementation, ask clarifying questions only if unresolved ambiguity could materially affect the outcome; otherwise, proceed immediately.\n"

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
