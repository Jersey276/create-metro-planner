package ui

import (
	"fmt"
	"net/http"
	"reflect"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/conflict"
	"github.com/Jersey276/create-metro-planner/internal/store"
)

// R-58, côté interface : le conflit affiché à l'accueil se tranche depuis la
// page, et disparaît de la liste des conflits en attente.
func TestAPendingConflictIsResolvedFromTheHomeScreen(t *testing.T) {
	dir := t.TempDir()
	s := start(t, Options{Projects: store.Folder{Dir: dir}, Saves: &fakeSaves{}})
	if code := call(t, s, "api/import", map[string]string{"path": "/saves/Midway"}, nil); code != http.StatusOK {
		t.Fatalf("import : code %d", code)
	}
	path, err := store.Folder{Dir: dir}.Path("Midway")
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.SQL().Exec(`INSERT INTO saisi_station_type (station_uuid, forced_type) VALUES ('gone', 'turnback')`); err != nil {
		t.Fatal(err)
	}

	var sum Summary
	call(t, s, "api/summary", nil, &sum)
	if len(sum.Conflicts) != 1 || sum.Conflicts[0].Name != "Vieux Terminus" {
		t.Fatalf("accueil = %+v ; attendu Vieux Terminus", sum.Conflicts)
	}
	base := fmt.Sprintf("api/conflicts/%d/", sum.Conflicts[0].ID)

	var cands []conflict.Candidate
	call(t, s, base+"candidates", nil, &cands)
	if want := []conflict.Candidate{{UUID: "s1", Name: "Hermes"}}; !reflect.DeepEqual(cands, want) {
		t.Errorf("cibles = %+v, attendu %+v", cands, want)
	}
	var tr conflict.Transfer
	if code := call(t, s, base+"preview", map[string]string{"target": "s1"}, &tr); code != http.StatusOK {
		t.Fatalf("aperçu : code %d", code)
	}
	if want := []conflict.Item{{Field: "type", Value: "turnback"}}; !reflect.DeepEqual(tr.Moved, want) || len(tr.Dropped) != 0 {
		t.Errorf("aperçu = %+v, attendu le type reporté", tr)
	}

	refused := []struct {
		path string
		body any
		code int
	}{
		{base + "preview", map[string]string{"target": "ailleurs"}, http.StatusBadRequest},
		{base + "resolve", map[string]string{"resolution": "pending"}, http.StatusBadRequest},
		{"api/conflicts/abc/resolve", map[string]string{"resolution": "kept"}, http.StatusBadRequest},
		{"api/conflicts/999/resolve", map[string]string{"resolution": "kept"}, http.StatusNotFound},
	}
	for _, c := range refused {
		if code := call(t, s, c.path, c.body, nil); code != c.code {
			t.Errorf("%s : code %d, attendu %d", c.path, code, c.code)
		}
	}

	if code := call(t, s, base+"resolve", map[string]string{"resolution": "reassigned", "target": "s1"}, nil); code != http.StatusNoContent {
		t.Fatalf("résolution : code %d, attendu 204", code)
	}
	var moved []string
	rows, err := db.SQL().Query(`SELECT station_uuid FROM saisi_station_type`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var uuid string
		if err := rows.Scan(&uuid); err != nil {
			t.Fatal(err)
		}
		moved = append(moved, uuid)
	}
	_ = rows.Close()
	if !reflect.DeepEqual(moved, []string{"s1"}) {
		t.Errorf("saisie après rattachement sur %v, attendu s1", moved)
	}
	if code := call(t, s, base+"resolve", map[string]string{"resolution": "kept"}, nil); code != http.StatusConflict {
		t.Errorf("seconde résolution : code %d, attendu 409", code)
	}
	call(t, s, "api/summary", nil, &sum)
	if len(sum.Conflicts) != 0 {
		t.Errorf("accueil après résolution = %+v, attendu aucun conflit", sum.Conflicts)
	}
}
