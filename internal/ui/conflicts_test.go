package ui

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/store"
)

// fakeConflicts stands for sync's resolution : celle-ci est éprouvée dans sync,
// seul le chemin de la page jusqu'à elle l'est ici.
type fakeConflicts struct {
	resolved []string
}

func (f *fakeConflicts) Candidates(*store.DB, int64) ([]Candidate, error) {
	return []Candidate{{UUID: "s1", Name: "Hermes", SameName: true}}, nil
}

func (f *fakeConflicts) Preview(_ *store.DB, _ int64, target string) (*Transfer, error) {
	if target != "s1" {
		return nil, fmt.Errorf("%w : %s absent de la sauvegarde", ErrBadResolution, target)
	}
	return &Transfer{
		Moved:   []Item{{Field: "type", Value: "turnback"}},
		Dropped: []Item{{Field: "role", Position: 3, Value: "passenger"}},
	}, nil
}

func (f *fakeConflicts) Resolve(db *store.DB, id int64, resolution, target string) error {
	var pending bool
	if err := db.SQL().QueryRow(`SELECT resolution = 'pending' FROM sync_conflict WHERE id = ?`, id).Scan(&pending); err != nil {
		return fmt.Errorf("%w : %d", ErrUnknownConflict, id)
	}
	if !pending {
		return ErrSettled
	}
	f.resolved = append(f.resolved, fmt.Sprint(id, resolution, target))
	_, err := db.SQL().Exec(`UPDATE sync_conflict SET resolution = ? WHERE id = ?`, resolution, id)
	return err
}

// R-58, côté interface : le conflit affiché à l'accueil se tranche depuis la
// page, et disparaît de la liste des conflits en attente.
func TestAPendingConflictIsResolvedFromTheHomeScreen(t *testing.T) {
	f := &fakeConflicts{}
	s := start(t, Options{Saves: &fakeSaves{}, Conflicts: f})
	if code := call(t, s, "api/import", map[string]string{"path": "/saves/Midway"}, nil); code != http.StatusOK {
		t.Fatalf("import : code %d", code)
	}

	var sum Summary
	call(t, s, "api/summary", nil, &sum)
	if sum.Pending != 1 || len(sum.Conflicts) != 1 || sum.Conflicts[0].Name != "Vieux Terminus" {
		t.Fatalf("accueil = %d en attente, %+v ; attendu Vieux Terminus", sum.Pending, sum.Conflicts)
	}
	base := fmt.Sprintf("api/conflicts/%d/", sum.Conflicts[0].ID)

	var cands []Candidate
	call(t, s, base+"candidates", nil, &cands)
	if len(cands) != 1 || cands[0].UUID != "s1" || !cands[0].SameName {
		t.Errorf("cibles = %+v", cands)
	}
	var tr Transfer
	if code := call(t, s, base+"preview", map[string]string{"target": "s1"}, &tr); code != http.StatusOK {
		t.Fatalf("aperçu : code %d", code)
	}
	if len(tr.Moved) != 1 || len(tr.Dropped) != 1 || tr.Dropped[0].Position != 3 {
		t.Errorf("aperçu = %+v", tr)
	}

	refused := []struct {
		path string
		body any
		code int
	}{
		{base + "preview", map[string]string{"target": "ailleurs"}, http.StatusBadRequest},
		{"api/conflicts/abc/resolve", map[string]string{"resolution": "kept"}, http.StatusBadRequest},
		{"api/conflicts/999/resolve", map[string]string{"resolution": "kept"}, http.StatusNotFound},
	}
	for _, c := range refused {
		if code := call(t, s, c.path, c.body, nil); code != c.code {
			t.Errorf("%s : code %d, attendu %d", c.path, code, c.code)
		}
	}

	var left []Conflict
	if code := call(t, s, base+"resolve", map[string]string{"resolution": "reassigned", "target": "s1"}, &left); code != http.StatusOK {
		t.Fatalf("résolution : code %d", code)
	}
	if left == nil || len(left) != 0 {
		t.Errorf("conflits restants = %v, attendu une liste vide", left)
	}
	if want := fmt.Sprint(sum.Conflicts[0].ID, "reassigned", "s1"); len(f.resolved) != 1 || f.resolved[0] != want {
		t.Errorf("résolution transmise = %v, attendu %q", f.resolved, want)
	}
	if code := call(t, s, base+"resolve", map[string]string{"resolution": "kept"}, nil); code != http.StatusConflict {
		t.Errorf("seconde résolution : code %d, attendu 409", code)
	}
	call(t, s, "api/summary", nil, &sum)
	if sum.Pending != 0 || len(sum.Conflicts) != 0 {
		t.Errorf("accueil après résolution = %d en attente", sum.Pending)
	}
}
