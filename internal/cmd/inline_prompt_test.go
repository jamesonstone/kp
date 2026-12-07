package cmd

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

func TestInlinePromptPrintsAndCopiesApprovedInstructions(t *testing.T) {
	fake := &fakeClipboard{}
	stdout, stderr, err := executeTestCommand(t, "inline", "--print", withClipboard(fake))
	if err != nil {
		t.Fatal(err)
	}

	const wantHash = "6cb9a8d577124064ed4c5179c37194eeca082d301622b1f89e37a9f0f631687c"
	if gotHash := fmt.Sprintf("%x", sha256.Sum256([]byte(stdout))); gotHash != wantHash {
		t.Fatalf("inline prompt hash = %s, want %s", gotHash, wantHash)
	}
	for _, required := range []string{
		"# Intent Header: High-Performance Coding-Agent Prompt",
		"This document is optimized to guide AI inline suggestions while drafting prompts.",
		"## Performance Heuristics (for better inline suggestions)",
		"## Example Seed (Inline Suggestion Primer)",
	} {
		if !strings.Contains(stdout, required) {
			t.Errorf("stdout missing %q", required)
		}
	}
	if strings.Contains(stdout, "---") {
		t.Fatal("stdout includes frontmatter")
	}
	if stderr != "" || fake.copied != "" || fake.verified != "" {
		t.Fatalf("stderr = %q, clipboard copied = %q, verified = %q", stderr, fake.copied, fake.verified)
	}

	copyStdout, _, err := executeTestCommand(t, "inline", "--copy", withClipboard(fake))
	if err != nil {
		t.Fatal(err)
	}
	if copyStdout != "" || fake.copied != stdout || fake.verified != stdout {
		t.Fatalf("stdout = %q, clipboard copied = %q, verified = %q", copyStdout, fake.copied, fake.verified)
	}
}

func TestDesignPromptIsNoLongerBuiltIn(t *testing.T) {
	_, _, err := executeTestCommand(t, "design", "--print")
	if ExitCode(err) != ExitUser {
		t.Fatalf("ExitCode = %d, err = %v", ExitCode(err), err)
	}
}
