package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mygittu/internal/git"
	"mygittu/internal/repository"
)

func TestForcePullRewrittenUpstream(t *testing.T) {
	ctx := context.Background()
	runner, err := git.NewRunner("")
	if err != nil {
		t.Skip(err)
	}
	run := func(dir string, args ...string) string {
		t.Helper()
		result, err := runner.Run(ctx, dir, args...)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(result.Stdout))
	}
	write := func(dir, name, value string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	commit := func(dir, name string) {
		t.Helper()
		run(dir, "add", "--all")
		run(dir, "-c", "user.name=Test", "-c", "user.email=test@example.invalid",
			"-c", "commit.gpgsign=false", "commit", "-m", name)
	}
	upstream, local := t.TempDir(), t.TempDir()
	run(upstream, "init", "-b", "main")
	write(upstream, ".gitignore", "collision.txt\n")
	write(upstream, "tracked.txt", "base\n")
	commit(upstream, "base")
	write(upstream, "tracked.txt", "old upstream\n")
	commit(upstream, "old upstream")
	run(local, "clone", "-o", "upstream", upstream, ".")
	run(local, "branch", "-m", "local-main")
	write(local, "local.txt", "local commit\n")
	commit(local, "local commit")
	original := run(local, "rev-parse", "HEAD")

	run(upstream, "reset", "--hard", "HEAD^")
	write(upstream, "tracked.txt", "rewritten upstream\n")
	write(upstream, "collision.txt", "now tracked\n")
	run(upstream, "add", "-f", "collision.txt")
	commit(upstream, "rewritten upstream")
	target := run(upstream, "rev-parse", "HEAD")

	registry, err := repository.New(runner, filepath.Join(t.TempDir(), "repos.json"))
	if err != nil {
		t.Fatal(err)
	}
	repo, err := registry.Register(ctx, local)
	if err != nil {
		t.Fatal(err)
	}
	service := &Service{Runner: runner, Registry: registry}
	pull := func(action string) (RemoteResult, error) {
		return service.RemoteWithResult(ctx, repo.ID, action)
	}
	if _, err := pull("pull"); err == nil || !PullDiverged(err) {
		t.Fatalf("normal pull error = %v", err)
	}
	write(local, "tracked.txt", "uncommitted\n")
	if _, err := pull("force-pull"); err == nil {
		t.Fatal("force pull accepted a dirty worktree")
	}
	run(local, "restore", "tracked.txt")
	write(local, "collision.txt", "ignored local data\n")
	if _, err := pull("force-pull"); err == nil {
		t.Fatal("force pull accepted an ignored file collision")
	}
	if got := run(local, "rev-parse", "HEAD"); got != original {
		t.Fatalf("HEAD moved after failed force pull: %s", got)
	}
	collision := filepath.Join(local, "collision.txt")
	if data, err := os.ReadFile(collision); err != nil || string(data) != "ignored local data\n" {
		t.Fatalf("ignored file changed: %q, %v", data, err)
	}
	if err := os.Remove(collision); err != nil {
		t.Fatal(err)
	}

	result, err := pull("force-pull")
	if err != nil || result.UpToDate {
		t.Fatalf("force pull = %+v, %v", result, err)
	}
	if got := run(local, "rev-parse", "HEAD"); got != target {
		t.Fatalf("HEAD = %s, want %s", got, target)
	}
	if got := run(local, "rev-parse", "@{upstream}"); got != target {
		t.Fatalf("upstream = %s, want %s", got, target)
	}
	if got := run(local, "rev-parse", "local-main@{1}"); got != original {
		t.Fatalf("previous branch tip = %s, want %s", got, original)
	}
	if result, err := pull("force-pull"); err != nil || !result.UpToDate {
		t.Fatalf("repeated force pull = %+v, %v", result, err)
	}
}
