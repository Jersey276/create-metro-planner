package main

import (
	"errors"

	"github.com/Jersey276/create-metro-planner/internal/store"
	"github.com/Jersey276/create-metro-planner/internal/sync"
	"github.com/Jersey276/create-metro-planner/internal/ui"
)

// conflicts gives the interface the resolution of sync, which it may not import itself.
type conflicts struct{}

func (conflicts) Candidates(db *store.DB, id int64) ([]ui.Candidate, error) {
	cs, err := sync.Candidates(db, id)
	if err != nil {
		return nil, toUI(err)
	}
	out := make([]ui.Candidate, 0, len(cs))
	for _, c := range cs {
		out = append(out, ui.Candidate(c))
	}
	return out, nil
}

func (conflicts) Preview(db *store.DB, id int64, target string) (*ui.Transfer, error) {
	t, err := sync.Preview(db, id, target)
	if err != nil {
		return nil, toUI(err)
	}
	return &ui.Transfer{Moved: items(t.Moved), Dropped: items(t.Dropped)}, nil
}

func (conflicts) Resolve(db *store.DB, id int64, resolution, target string) error {
	return toUI(sync.Resolve(db, id, resolution, target))
}

func items(in []sync.Item) []ui.Item {
	out := make([]ui.Item, 0, len(in))
	for _, it := range in {
		out = append(out, ui.Item(it))
	}
	return out
}

// classified keeps sync's message and adds the ui error that sets the answer's status.
type classified struct{ err, kind error }

func (c classified) Error() string   { return c.err.Error() }
func (c classified) Unwrap() []error { return []error{c.err, c.kind} }

func toUI(err error) error {
	for _, m := range []struct{ from, to error }{
		{sync.ErrNoConflict, ui.ErrUnknownConflict},
		{sync.ErrSettled, ui.ErrSettled},
		{sync.ErrBadResolution, ui.ErrBadResolution},
	} {
		if errors.Is(err, m.from) {
			return classified{err, m.to}
		}
	}
	return err
}
