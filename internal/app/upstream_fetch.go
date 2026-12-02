package app

import (
	"context"
	"strings"

	git "mygittu/internal/git"
)

// FetchUpstream refreshes only the configured tracking ref of the checked-out branch.
func (s *Service) FetchUpstream(ctx context.Context, id string) (bool, error) {
	fetched := false
	_, err := s.writeLocked(ctx, id, func() (git.Result, error) {
		head, err := s.Read(ctx, id, "symbolic-ref", "--quiet", "HEAD")
		if err != nil {
			return git.Result{}, nil // Detached HEAD has no upstream.
		}
		ref := strings.TrimSpace(string(head.Stdout))
		upstream, err := s.trackingRemote(ctx, id, ref)
		if err != nil || upstream.remote == "" {
			return git.Result{}, err
		}
		result, err := s.Read(ctx, id, "-c", "credential.interactive=false",
			"fetch", "--no-tags", "--no-prune", "--no-recurse-submodules", "--no-auto-maintenance",
			"--no-write-fetch-head", "--refmap=", "--", upstream.remote, upstream.refspec())
		fetched = err == nil
		return result, err
	})
	return fetched, err
}

type trackingRemote struct {
	remote, source, destination string
}

func (r trackingRemote) refspec() string {
	return "+" + r.source + ":" + r.destination
}

func (s *Service) trackingRemote(ctx context.Context, id, ref string) (trackingRemote, error) {
	info, err := s.Read(ctx, id, "for-each-ref",
		"--format=%(upstream:remotename)%00%(upstream:remoteref)%00%(upstream)", ref)
	if err != nil {
		return trackingRemote{}, err
	}
	fields := strings.Split(strings.TrimSpace(string(info.Stdout)), "\x00")
	if len(fields) != 3 || fields[0] == "" || fields[0] == "." ||
		!strings.HasPrefix(fields[1], "refs/heads/") || !strings.HasPrefix(fields[2], "refs/remotes/") {
		return trackingRemote{}, nil
	}
	return trackingRemote{remote: fields[0], source: fields[1], destination: fields[2]}, nil
}
