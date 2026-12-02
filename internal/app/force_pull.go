package app

import (
	"context"
	"errors"
	"strings"

	"mygittu/internal/git"
)

func (s *Service) forcePull(ctx context.Context, id string) (RemoteResult, error) {
	var outcome RemoteResult
	_, err := s.writeLocked(ctx, id, func() (git.Result, error) {
		head, err := s.Read(ctx, id, "symbolic-ref", "--quiet", "HEAD")
		if err != nil {
			return head, errors.New("force pull requires a checked-out branch")
		}
		ref := strings.TrimSpace(string(head.Stdout))
		upstream, err := s.trackingRemote(ctx, id, ref)
		if err != nil {
			return git.Result{}, err
		}
		if upstream.remote == "" {
			return git.Result{}, errors.New("force pull requires a configured remote upstream")
		}
		for _, marker := range []string{"MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "rebase-merge", "rebase-apply", "sequencer", "BISECT_START"} {
			if s.GitStateExists(ctx, id, marker) {
				return git.Result{}, errors.New("finish the Git operation in progress before force pulling")
			}
		}
		state, err := s.Read(ctx, id, "status", "--porcelain=v1", "--untracked-files=normal", "--ignore-submodules=none")
		if err != nil {
			return state, err
		}
		if len(state.Stdout) > 0 {
			return git.Result{}, errors.New("commit or stash workspace changes before force pulling")
		}
		before, err := s.Read(ctx, id, "rev-parse", "--verify", "HEAD")
		if err != nil {
			return before, err
		}
		fetch, err := s.Read(ctx, id, "fetch", "--no-tags", "--no-prune", "--no-recurse-submodules",
			"--refmap=", "--", upstream.remote, upstream.refspec())
		if err != nil {
			return fetch, err
		}
		target, err := s.Read(ctx, id, "rev-parse", "--verify", upstream.destination+"^{commit}")
		if err != nil {
			return target, err
		}
		current, err := s.Read(ctx, id, "symbolic-ref", "--quiet", "HEAD")
		if err != nil || strings.TrimSpace(string(current.Stdout)) != ref {
			return current, errors.New("the checked-out branch changed during force pull")
		}
		revision, err := s.Read(ctx, id, "rev-parse", "--verify", "HEAD")
		if err != nil {
			return revision, err
		}
		if string(revision.Stdout) != string(before.Stdout) {
			return revision, errors.New("HEAD changed during force pull")
		}
		outcome.UpToDate = string(before.Stdout) == string(target.Stdout)
		if outcome.UpToDate {
			return target, nil
		}
		// Checkout updates the branch only after the worktree transition succeeds.
		// Keep ignored files safe too, and retain the configured upstream.
		return s.Read(ctx, id, "-c", "core.logAllRefUpdates=true", "checkout", "--no-track", "--no-overwrite-ignore", "-B",
			strings.TrimPrefix(ref, "refs/heads/"), strings.TrimSpace(string(target.Stdout)), "--")
	})
	return outcome, err
}

// PullDiverged reports Git's fast-forward refusal from a normal pull.
func PullDiverged(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "not possible to fast-forward") || strings.Contains(message, "无法快进")
}
