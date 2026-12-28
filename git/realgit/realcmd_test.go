package realgit

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/ejoffe/spr/config"
)

func TestGitUsesPortableNoOpEditor(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git executable unavailable")
	}

	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_EDITOR", "")
	t.Setenv("GIT_SEQUENCE_EDITOR", "")

	c := &gitcmd{config: config.EmptyConfig(), rootdir: t.TempDir()}
	mustGit := func(args string) string {
		t.Helper()
		var output string
		if err := c.Git(args, &output); err != nil {
			t.Fatalf("git %s: %v: %s", args, err, output)
		}
		return output
	}
	mustGit("init")

	// Git recognizes ":" as its built-in no-op editor. It does not require
	// an external executable at any particular absolute path.
	for _, key := range []string{"core.editor", "sequence.editor"} {
		if got := mustGit("config --get " + key); got != ":" {
			t.Errorf("%s = %q; want portable no-op editor %q", key, got, ":")
		}
	}

	// Confirm both the regular commit and interactive rebase succeed.
	mustGit("config user.name Test")
	mustGit("config user.email test@example.invalid")
	mustGit("commit --allow-empty -m initial")
	mustGit("commit --allow-empty -m next")
	before := mustGit("log --format=%s")
	mustGit("rebase -i --root")
	if after := mustGit("log --format=%s"); strings.TrimSpace(after) != before {
		t.Errorf("rebase changed commits: before %q, after %q", before, after)
	}
}
