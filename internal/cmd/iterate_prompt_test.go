package cmd

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jamesonstone/kp/internal/prompt"
)

const approvedIterateSHA256 = "967a8d0adf8a5be98b5821b95a183edddc821750188be90204467c84e8e10cf6"

func TestIteratePromptPrintsAndCopiesApprovedInstructions(t *testing.T) {
	want := approvedIterateBody(t)

	fake := &fakeClipboard{}
	stdout, stderr, err := executeTestCommand(t, "iterate", "--print", withClipboard(fake))
	if err != nil {
		t.Fatal(err)
	}
	if stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
	sum := sha256.Sum256([]byte(stdout))
	if got := hex.EncodeToString(sum[:]); got != approvedIterateSHA256 {
		t.Fatalf("iterate prompt hash = %s, want %s", got, approvedIterateSHA256)
	}
	if strings.Contains(stdout, "---") {
		t.Fatal("stdout includes frontmatter")
	}
	if stderr != "" || fake.copied != "" || fake.verified != "" {
		t.Fatalf("stderr = %q, clipboard copied = %q, verified = %q", stderr, fake.copied, fake.verified)
	}

	copyStdout, copyStderr, err := executeTestCommand(t, "iterate", "--copy", withClipboard(fake))
	if err != nil {
		t.Fatal(err)
	}
	if copyStdout != "" || fake.copied != want || fake.verified != want {
		t.Fatalf("stdout = %q, clipboard copied = %q, verified = %q", copyStdout, fake.copied, fake.verified)
	}
	if !strings.Contains(copyStderr, `Prompt "iterate" copied to clipboard.`) {
		t.Fatalf("stderr = %q", copyStderr)
	}

	fake = &fakeClipboard{}
	defaultStdout, defaultStderr, err := executeTestCommand(t, "iterate", withClipboard(fake))
	if err != nil {
		t.Fatal(err)
	}
	if defaultStdout != want || fake.copied != want || fake.verified != want {
		t.Fatalf("stdout = %q, clipboard copied = %q, verified = %q", defaultStdout, fake.copied, fake.verified)
	}
	if !strings.Contains(defaultStderr, `Prompt "iterate" copied to clipboard.`) {
		t.Fatalf("stderr = %q", defaultStderr)
	}
}

func TestIteratePromptRequiresConvergenceContract(t *testing.T) {
	stdout, _, err := executeTestCommand(t, "iterate", "--print")
	if err != nil {
		t.Fatal(err)
	}

	required := []string{
		"Real consumer test.",
		"Defect rubric.",
		"Anti-bloat guardrail.",
		"Explicit stop condition.",
		"zero High and zero Medium defects",
		"at most 3 passes",
		"Do not manufacture findings to justify another pass.",
	}
	for _, text := range required {
		if !strings.Contains(stdout, text) {
			t.Fatalf("stdout missing %q", text)
		}
	}
}

func TestIteratePromptAllowsUserOverride(t *testing.T) {
	configDir := t.TempDir()
	writeUserPrompt(t, configDir, "iterate", "---\nlabel: Custom iterate\n---\nMy own iterate.\n")

	stdout, _, err := executeTestCommandWithConfig(t, configDir, "iterate", "--print")
	if err != nil {
		t.Fatal(err)
	}
	if stdout != "My own iterate.\n" {
		t.Fatalf("stdout = %q, want user override", stdout)
	}

	listStdout, _, err := executeTestCommandWithConfig(t, configDir, "list", "--verbose")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(listStdout, "iterate\tCustom iterate\tuser\n") {
		t.Fatalf("list --verbose = %q, want user override entry", listStdout)
	}
}

func approvedIterateBody(t *testing.T) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("..", "..", "prompts", "iterate.md"))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := prompt.ParseDocument("iterate", content)
	if err != nil {
		t.Fatal(err)
	}
	return doc.Body
}
