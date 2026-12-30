package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/conflict"
	"github.com/Jersey276/create-metro-planner/internal/store"
	"github.com/Jersey276/create-metro-planner/internal/ui"
)

func get(t *testing.T, url string, out any) int {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatalf("GET %s : %v", url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusOK {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			t.Fatalf("GET %s : %v", url, err)
		}
	}
	return resp.StatusCode
}

// R-12 bis et R-58 de bout en bout : une saisie sur un quai que le réimport
// retire devient un conflit, que la page tranche en la rattachant à un autre
// quai ; l'import suivant ne le réinscrit pas.
func TestResolveAConflictThroughTheInterface(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "testdata"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "elderland")); err != nil {
		t.Skip("extrait testdata/ absent : voir testdata/README.md")
	}
	projects := store.Folder{Dir: filepath.Join(t.TempDir(), "metro-planner")}
	iface, err := ui.New(ui.Options{Projects: projects, Saves: saves{root: root}})
	if err != nil {
		t.Fatalf("ui.New : %v", err)
	}
	s := httptest.NewServer(iface)
	t.Cleanup(func() { s.Close(); iface.Close() })
	base := s.URL + "/"
	save := filepath.Join(root, "elderland")
	if code := post(t, base+"api/import", map[string]string{"path": save}, nil); code != http.StatusOK {
		t.Fatalf("import : code %d", code)
	}

	// Le quai a existé et porte une saisie : c'est le réimport qui le retire.
	path, err := projects.Path("elderland")
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO extrait_station (uuid, name) VALUES ('fantome', 'Gare fantôme')`,
		`INSERT INTO saisi_station_type (station_uuid, forced_type) VALUES ('fantome', 'turnback')`,
	} {
		if _, err := db.SQL().Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	_ = db.Close()

	var rep ui.Report
	post(t, base+"api/import", map[string]string{"path": save}, &rep)
	if len(rep.Conflicts) != 1 || rep.Conflicts[0].UUID != "fantome" {
		t.Fatalf("conflits = %+v, attendu le quai fantôme", rep.Conflicts)
	}
	resolving := fmt.Sprintf("%sapi/conflicts/%d/", base, rep.Conflicts[0].ID)

	var cands []conflict.Candidate
	if code := get(t, resolving+"candidates", &cands); code != http.StatusOK || len(cands) == 0 {
		t.Fatalf("cibles : code %d, %d cibles", code, len(cands))
	}
	target := cands[0].UUID
	var tr conflict.Transfer
	post(t, resolving+"preview", map[string]string{"target": target}, &tr)
	if len(tr.Moved) != 1 || tr.Moved[0].Value != "turnback" || len(tr.Dropped) != 0 {
		t.Errorf("aperçu = %+v, attendu le type reporté", tr)
	}
	if code := post(t, resolving+"resolve", map[string]string{"resolution": "reassigned", "target": "inconnue"}, nil); code != http.StatusBadRequest {
		t.Errorf("cible inconnue : code %d, attendu 400", code)
	}
	if code := post(t, resolving+"resolve", map[string]string{"resolution": "reassigned", "target": target}, nil); code != http.StatusNoContent {
		t.Fatalf("résolution : code %d, attendu 204", code)
	}
	if code := post(t, resolving+"resolve", map[string]string{"resolution": "kept"}, nil); code != http.StatusConflict {
		t.Errorf("seconde résolution : code %d, attendu 409", code)
	}

	post(t, base+"api/import", map[string]string{"path": save}, &rep)
	if len(rep.Conflicts) != 0 {
		t.Errorf("conflits après l'import suivant = %+v, attendu aucun", rep.Conflicts)
	}
	var sum ui.Summary
	get(t, base+"api/summary", &sum)
	if len(sum.Conflicts) != 0 {
		t.Errorf("accueil : %d conflits en attente", len(sum.Conflicts))
	}
}
