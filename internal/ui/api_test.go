package ui

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/store"
)

// fakeSaves imports by writing directly what sync would: the interface is
// tested without reading a save, which it may not do anyway.
type fakeSaves struct {
	panics  bool
	fail    error
	started chan struct{} // fermé quand un import commence, si non nul
	release chan struct{} // attendu avant de rendre la main, si non nul
	once    sync.Once
}

func (f *fakeSaves) Root() string { return "/saves" }

func (f *fakeSaves) Find() ([]SaveDir, error) {
	if f.panics {
		panic("lecture impossible")
	}
	return []SaveDir{{Name: "Midway", Path: "/saves/Midway"}}, nil
}

func (f *fakeSaves) Inspect(string) ([]model.Mod, error) {
	return []model.Mod{{ID: model.ModCreate, Version: "6.0.10", State: model.ModActive, Evidence: "3 graphes"}}, nil
}

func (f *fakeSaves) Import(db *store.DB, _ string) (int64, error) {
	if f.started != nil {
		f.once.Do(func() { close(f.started) })
	}
	if f.release != nil {
		<-f.release
	}
	if f.fail != nil {
		return 0, f.fail
	}
	q := db.SQL()
	res, err := q.Exec(`INSERT INTO sync_import (started_at, finished_at, status) VALUES ('2026-12-25T10:00:00Z', '2026-12-25T10:01:00Z', 'ok')`)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	for _, stmt := range []string{
		`INSERT OR REPLACE INTO meta (id, schema_version, tool_version, save_name, save_path, created_at, last_import_at)
		 VALUES (1, 2, 'test', 'Midway', '/saves/Midway', '2026-12-25T10:00:00Z', '2026-12-25T10:01:00Z')`,
		`INSERT OR REPLACE INTO extrait_station (uuid, name) VALUES ('s1', 'Hermes')`,
		`INSERT OR REPLACE INTO extrait_mod (mod_id, version, state, evidence) VALUES ('create', '6.0.10', 'active', '3 graphes')`,
	} {
		if _, err := q.Exec(stmt); err != nil {
			return 0, err
		}
	}
	_, err = q.Exec(`INSERT INTO sync_change (import_id, entity_type, entity_uuid, change_type, field, old_value, new_value) VALUES
		(?, 'station', 's1', 'modified', 'block_x', '1', '2'),
		(?, 'station', 's1', 'modified', 'name', 'Hermès', 'Hermes'),
		(?, 'station', 'gone', 'removed', NULL, 'Vieux Terminus', NULL)`, id, id, id)
	if err != nil {
		return 0, err
	}
	_, err = q.Exec(`INSERT INTO sync_conflict (import_id, entity_type, entity_uuid, reason, resolution)
		VALUES (?, 'station', 'gone', 'station_removed', 'pending')`, id)
	return id, err
}

func call(t *testing.T, s *httptest.Server, path string, body any, out any) int {
	t.Helper()
	var resp *http.Response
	var err error
	if body == nil {
		resp, err = http.Get(s.URL + "/" + path)
	} else {
		b, _ := json.Marshal(body)
		resp, err = http.Post(s.URL+"/"+path, "application/json", bytes.NewReader(b))
	}
	if err != nil {
		t.Fatalf("%s : %v", path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, _ := io.ReadAll(resp.Body)
	if out != nil && resp.StatusCode == http.StatusOK {
		if err := json.Unmarshal(data, out); err != nil {
			t.Fatalf("%s : réponse illisible %q : %v", path, data, err)
		}
	}
	return resp.StatusCode
}

func TestImportCreatesTheProjectAndReportsChanges(t *testing.T) {
	s := start(t, Options{Saves: &fakeSaves{}})

	var st State
	call(t, s, "api/state", nil, &st)
	if st.Current != "" || len(st.Projects) != 0 {
		t.Fatalf("état initial = %+v, attendu aucun projet", st)
	}
	if code := call(t, s, "api/summary", nil, nil); code != http.StatusNotFound {
		t.Errorf("accueil sans projet : code %d, attendu 404", code)
	}

	var in Inspection
	call(t, s, "api/inspect", map[string]string{"path": "/saves/Midway"}, &in)
	if in.Project != "Midway" || in.Exists || len(in.Mods) != 1 {
		t.Errorf("vérification = %+v, attendu un nouveau projet Midway et un mod", in)
	}

	var rep Report
	if code := call(t, s, "api/import", map[string]string{"path": "/saves/Midway"}, &rep); code != http.StatusOK {
		t.Fatalf("import : code %d", code)
	}
	if len(rep.Changes) != 2 {
		t.Fatalf("changements = %+v, attendu 2 entités", rep.Changes)
	}
	mod, gone := rep.Changes[0], rep.Changes[1]
	if mod.Name != "Hermes" || len(mod.Fields) != 2 {
		t.Errorf("entité modifiée = %+v, attendu Hermes avec ses deux champs regroupés", mod)
	}
	if gone.Change != "removed" || gone.Name != "Vieux Terminus" {
		t.Errorf("entité retirée = %+v, attendu Vieux Terminus", gone)
	}
	if len(rep.Conflicts) != 1 || rep.Conflicts[0].Name != "Vieux Terminus" {
		t.Errorf("conflits = %+v, attendu Vieux Terminus nommé", rep.Conflicts)
	}

	call(t, s, "api/state", nil, &st)
	if st.Current != "Midway" || len(st.Projects) != 1 {
		t.Errorf("état après import = %+v, attendu Midway ouvert", st)
	}
	var sum Summary
	call(t, s, "api/summary", nil, &sum)
	if sum.Counts[0].Label != "Quais" || sum.Counts[0].Value != 1 || sum.Pending != 1 || len(sum.Mods) != 1 {
		t.Errorf("accueil = %+v", sum)
	}
}

// Un projet créé pour un import raté resterait vide dans le menu.
func TestAFailedFirstImportLeavesNoProject(t *testing.T) {
	s := start(t, Options{Saves: &fakeSaves{fail: errors.New("create_tracks.dat illisible")}})

	if code := call(t, s, "api/import", map[string]string{"path": "/saves/Midway"}, nil); code != http.StatusInternalServerError {
		t.Errorf("import raté : code %d, attendu 500", code)
	}
	var st State
	call(t, s, "api/state", nil, &st)
	if len(st.Projects) != 0 || st.Current != "" {
		t.Errorf("état = %+v, attendu aucun projet", st)
	}
}

func TestASecondImportIsRefusedWhileOneRuns(t *testing.T) {
	f := &fakeSaves{started: make(chan struct{}), release: make(chan struct{})}
	s := start(t, Options{Saves: f})

	done := make(chan int)
	go func() { done <- call(t, s, "api/import", map[string]string{"path": "/saves/Midway"}, nil) }()
	<-f.started

	if code := call(t, s, "api/import", map[string]string{"path": "/saves/Midway"}, nil); code != http.StatusConflict {
		t.Errorf("second import : code %d, attendu 409", code)
	}
	if code := call(t, s, "api/project", map[string]string{"name": "Midway"}, nil); code != http.StatusConflict {
		t.Errorf("changement de projet pendant l'import : code %d, attendu 409", code)
	}
	close(f.release)
	if code := <-done; code != http.StatusOK {
		t.Errorf("premier import : code %d", code)
	}
}

func TestOpeningAProjectOutsideTheFolderIsRefused(t *testing.T) {
	s := start(t, Options{Saves: &fakeSaves{}})
	if code := call(t, s, "api/project", map[string]string{"name": "../ailleurs"}, nil); code != http.StatusBadRequest {
		t.Errorf("code %d, attendu 400", code)
	}
}

// Une lecture en cours tient le verrou du projet, mais n'est pas un import :
// elle ne doit faire refuser ni un import ni un changement de projet.
func TestAReadInProgressDoesNotLookLikeAnImport(t *testing.T) {
	a := &app{folder: store.Folder{Dir: t.TempDir()}, saves: &fakeSaves{}}
	if _, err := a.importSave("/saves/Midway"); err != nil {
		t.Fatalf("import initial : %v", err)
	}
	duringRead := func(what string, action func() error) {
		reading, release := make(chan struct{}), make(chan struct{})
		go func() {
			_ = a.withDB(func(*store.DB) error { close(reading); <-release; return nil })
		}()
		<-reading
		done := make(chan error)
		go func() { done <- action() }()
		// Le temps que l'action bute sur le verrou de la lecture : sans cela,
		// la lecture finirait avant et le test ne prouverait rien.
		time.Sleep(50 * time.Millisecond)
		close(release)
		if err := <-done; err != nil {
			t.Errorf("%s pendant une lecture : %v", what, err)
		}
	}
	duringRead("import", func() error { _, err := a.importSave("/saves/Midway"); return err })
	duringRead("changement de projet", func() error { return a.open("Midway") })
	a.close()
}

// La fenêtre appelle l'interface en mémoire, sans le filet de net/http : une
// panique doit devenir une erreur 500, et l'interface continuer à répondre.
func TestAPanicBecomesAnInternalError(t *testing.T) {
	s := start(t, Options{Saves: &fakeSaves{panics: true}})
	if code := call(t, s, "api/saves", nil, nil); code != http.StatusInternalServerError {
		t.Errorf("code %d, attendu 500", code)
	}
	if code := call(t, s, "api/state", nil, nil); code != http.StatusOK {
		t.Errorf("après la panique : code %d, attendu 200", code)
	}
}
