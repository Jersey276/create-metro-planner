package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/store"
	"github.com/Jersey276/create-metro-planner/internal/ui"
)

func post(t *testing.T, url string, body any, out any) int {
	t.Helper()
	b, _ := json.Marshal(body)
	resp, err := http.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatalf("POST %s : %v", url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if out != nil && resp.StatusCode == http.StatusOK {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			t.Fatalf("POST %s : %v", url, err)
		}
	}
	return resp.StatusCode
}

// Le chemin complet de l'interface : sauvegarde choisie dans le dossier
// saves, vérifiée, importée, réimportée sans changement, puis ses données
// saisies exportées et réimportées.
func TestImportThroughTheInterface(t *testing.T) {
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
	var in ui.Inspection
	if code := post(t, base+"api/inspect", map[string]string{"path": save}, &in); code != http.StatusOK {
		t.Fatalf("vérification : code %d", code)
	}
	if in.Project != "elderland" || len(in.Mods) == 0 {
		t.Errorf("vérification = %+v, attendu le projet elderland et ses mods", in)
	}
	if code := post(t, base+"api/inspect", map[string]string{"path": root}, nil); code == http.StatusOK {
		t.Error("un dossier sans level.dat passe la vérification")
	}

	var first ui.Report
	if code := post(t, base+"api/import", map[string]string{"path": save}, &first); code != http.StatusOK {
		t.Fatalf("import : code %d", code)
	}
	if !first.First || len(first.Changes) == 0 {
		t.Errorf("premier import : first = %v, %d changements", first.First, len(first.Changes))
	}
	for _, c := range first.Changes {
		if c.Name == "" && c.Type == "station" {
			t.Errorf("quai ajouté sans nom : %+v", c)
		}
	}

	var again ui.Report
	post(t, base+"api/import", map[string]string{"path": save}, &again)
	if again.First || len(again.Changes) != 0 {
		t.Errorf("réimport : first = %v, %d changements, attendu aucun", again.First, len(again.Changes))
	}
	if _, err := os.Stat(filepath.Join(projects.Dir, "elderland.db")); err != nil {
		t.Errorf("fichier projet absent : %v", err)
	}

	if code := post(t, base+"api/export", map[string]string{}, nil); code != http.StatusOK {
		t.Fatalf("export : code %d", code)
	}
	var c ui.ReimportCheck
	post(t, base+"api/reimport/check", map[string]string{}, &c)
	if c.Fatal || len(c.Issues) != 0 {
		t.Fatalf("vérification de l'export : %+v", c.Issues)
	}
	if code := post(t, base+"api/reimport", map[string]string{"digest": c.Digest}, nil); code != http.StatusOK {
		t.Errorf("réimport de l'export : code %d", code)
	}
}
