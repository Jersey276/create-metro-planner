package ui

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Jersey276/create-metro-planner/internal/store"
)

// startImported opens an interface on a fresh folder and imports the fake save.
func startImported(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	dir := t.TempDir()
	s := start(t, Options{Projects: store.Folder{Dir: dir}, Saves: &fakeSaves{}, Version: "test"})
	if code := call(t, s, "api/import", map[string]string{"path": "/saves/Midway"}, nil); code != http.StatusOK {
		t.Fatalf("import : code %d", code)
	}
	return s, filepath.Join(dir, "Midway.yaml")
}

// R-12 quater : un export réimporté sans retouche ne change rien, et les deux
// opérations sont journalisées.
func TestExportThenReimportUnchanged(t *testing.T) {
	s, path := startImported(t)

	var st ExchangeState
	call(t, s, "api/exchange", nil, &st)
	if st.Exists || st.Path != path {
		t.Fatalf("avant export = %+v, attendu %s absent", st, path)
	}
	if code := call(t, s, "api/reimport/check", map[string]string{}, nil); code != http.StatusNotFound {
		t.Errorf("vérification sans fichier : code %d, attendu 404", code)
	}

	if code := call(t, s, "api/export", map[string]string{}, &st); code != http.StatusOK {
		t.Fatalf("export : code %d", code)
	}
	if !st.Exists || st.Edited || len(st.History) != 1 || st.History[0].Direction != "export" {
		t.Errorf("après export = %+v, attendu le fichier, non modifié, et un export au journal", st)
	}

	var c ReimportCheck
	call(t, s, "api/reimport/check", map[string]string{}, &c)
	if c.Fatal || len(c.Issues) != 0 || c.Digest == "" {
		t.Fatalf("vérification = %+v, attendu un fichier sans anomalie", c)
	}
	for i := range c.File {
		if c.File[i] != c.Current[i] {
			t.Errorf("%s : fichier %d, base %d", c.File[i].Label, c.File[i].Value, c.Current[i].Value)
		}
	}
	if code := call(t, s, "api/reimport", map[string]string{"digest": c.Digest}, &st); code != http.StatusOK {
		t.Fatalf("réimport : code %d", code)
	}
	if len(st.History) != 2 || st.History[0].Direction != "import" || st.History[0].Status != "ok" {
		t.Errorf("journal = %+v, attendu le réimport en tête", st.History)
	}
}

// R-12 quinquies, R-28 : un fichier cassé est refusé, ses anomalies placées, et
// le refus journalisé ; un fichier changé après sa vérification n'est pas appliqué.
func TestABrokenFileIsRefusedAndPlaced(t *testing.T) {
	s, path := startImported(t)
	call(t, s, "api/export", map[string]string{}, nil)

	broken := "version_format: 1\nreseaux:\n  - nom: Métro\n    couleur: rouge\n"
	if err := os.WriteFile(path, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	// Le journal date à la seconde : une retouche humaine vient plus tard que l'export.
	later := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}
	var st ExchangeState
	call(t, s, "api/exchange", nil, &st)
	if !st.Edited {
		t.Error("un fichier retouché après l'export n'est pas signalé")
	}

	var c ReimportCheck
	call(t, s, "api/reimport/check", map[string]string{}, &c)
	if !c.Fatal || len(c.Issues) != 1 || c.Issues[0].Line != 4 || c.File[0].Value != 1 {
		t.Fatalf("vérification = %+v, attendu une erreur en ligne 4 et un réseau lu", c)
	}
	if code := call(t, s, "api/reimport", map[string]string{"digest": c.Digest}, nil); code != http.StatusUnprocessableEntity {
		t.Errorf("réimport d'un fichier fautif : code %d, attendu 422", code)
	}
	call(t, s, "api/exchange", nil, &st)
	if st.History[0].Status != "failed" || st.History[0].Issues != 1 {
		t.Errorf("journal = %+v, attendu le refus et son anomalie", st.History[0])
	}

	fixed := strings.Replace(broken, "rouge", `"#AA0000"`, 1)
	if err := os.WriteFile(path, []byte(fixed), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := call(t, s, "api/reimport", map[string]string{"digest": c.Digest}, nil); code != http.StatusConflict {
		t.Errorf("réimport d'un fichier changé depuis sa vérification : code %d, attendu 409", code)
	}
}

// Un export par-dessus un fichier retouché attend l'accord du joueur, même si
// la carte affichée ne savait pas encore le fichier retouché.
func TestExportAsksBeforeOverwritingAnEditedFile(t *testing.T) {
	s, path := startImported(t)
	call(t, s, "api/export", map[string]string{}, nil)

	edited := "# retouché à la main\nversion_format: 1\n"
	if err := os.WriteFile(path, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}
	if code := call(t, s, "api/export", map[string]string{}, nil); code != http.StatusPreconditionFailed {
		t.Errorf("export sur un fichier retouché : code %d, attendu 412", code)
	}
	if data, _ := os.ReadFile(path); string(data) != edited {
		t.Error("le fichier retouché a été écrasé sans accord")
	}
	if code := call(t, s, "api/export", map[string]bool{"overwrite": true}, nil); code != http.StatusOK {
		t.Errorf("export confirmé : code %d", code)
	}
	if data, _ := os.ReadFile(path); string(data) == edited {
		t.Error("l'export confirmé n'a pas écrit le fichier")
	}
}
