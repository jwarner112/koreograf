package koreograf

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Each push to main is released with the version that this script prints.
func TestNextVersion(t *testing.T) {
	script, err := filepath.Abs(".github/next-version.sh")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ tags, want string }{
		{"", "v0.0.1-alpha.1"},
		{"v0.0.1-alpha.1 v0.0.1-alpha.2", "v0.0.1-alpha.3"},
		{"v0.0.1-alpha.9 v0.0.1-alpha.10", "v0.0.1-alpha.11"},
		{"v0.0.1 v0.0.1-alpha.3", "v0.0.2"},
		{"v0.0.1 v0.0.2 v0.0.1-alpha.3", "v0.0.3"},
		{"v0.0.9 v0.0.10", "v0.0.11"},
		{"v0.0.9 v0.1.0", "v0.1.1"},
		{"v0.0.2 v0.1.0-beta.1", "v0.1.0-beta.2"},
		{"v0.0.1-alpha.7 v0.0.1-beta.1", "v0.0.1-beta.2"},
		{"v1.0.0-rc", "v1.0.0-rc.1"},
		{"v1.0.0-rc1", "v1.0.0-rc1.1"},
		{"v0.0.1 v2 draft v3.0", "v0.0.2"},
	} {
		dir := t.TempDir()
		run := func(name string, args ...string) string {
			cmd := exec.Command(name, args...)
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%s %v: %v\n%s", name, args, err, out)
			}
			return strings.TrimSpace(string(out))
		}
		run("git", "init", "-q")
		run("git", "-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "x")
		for _, tag := range strings.Fields(c.tags) {
			run("git", "update-ref", "refs/tags/"+tag, "HEAD")
		}
		if got := run("sh", script); got != c.want {
			t.Errorf("after %q comes %s, want %s", c.tags, got, c.want)
		}
	}
}
