package conflict_test

import (
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Jersey276/create-metro-planner/internal/conflict"
	"github.com/Jersey276/create-metro-planner/internal/store"
)

func newProject(t *testing.T) *store.DB {
	t.Helper()
	db, err := store.Create(filepath.Join(t.TempDir(), "projet.cmp"))
	if err != nil {
		t.Fatalf("store.Create : %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("Close : %v", err)
		}
	})
	return db
}

func run(t *testing.T, db *store.DB, queries ...string) {
	t.Helper()
	for _, q := range queries {
		if _, err := db.SQL().Exec(q); err != nil {
			t.Fatalf("%s : %v", q, err)
		}
	}
}

// pendingOn records a pending conflict on uuid, raised by a fresh import.
func pendingOn(t *testing.T, db *store.DB, kind, uuid string) int64 {
	t.Helper()
	res, err := db.SQL().Exec(`INSERT INTO sync_import (started_at, status) VALUES ('2026-12-30T10:00:00Z', 'ok')`)
	if err != nil {
		t.Fatal(err)
	}
	importID, _ := res.LastInsertId()
	res, err = db.SQL().Exec(`INSERT INTO sync_conflict (import_id, entity_type, entity_uuid, reason, resolution)
		VALUES (?, ?, ?, ?, 'pending')`, importID, kind, uuid, kind+"_removed")
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	return id
}

func texts(t *testing.T, db *store.DB, q string, args ...any) []string {
	t.Helper()
	rows, err := db.SQL().Query(q, args...)
	if err != nil {
		t.Fatalf("%s : %v", q, err)
	}
	defer func() { _ = rows.Close() }()
	out := []string{}
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	return out
}

func decision(t *testing.T, db *store.DB, id int64) (resolution, to, at string) {
	t.Helper()
	if err := db.SQL().QueryRow(
		`SELECT resolution, COALESCE(resolved_to, ''), COALESCE(resolved_at, '') FROM sync_conflict WHERE id = ?`, id,
	).Scan(&resolution, &to, &at); err != nil {
		t.Fatal(err)
	}
	return resolution, to, at
}

const stations = `INSERT INTO extrait_station (uuid, name) VALUES ('cible', 'Hermès'), ('autre', 'Zeta')`

func TestKeepingLeavesTheEnteredDataAndRecordsTheDecision(t *testing.T) {
	db := newProject(t)
	run(t, db, `INSERT INTO saisi_station_type (station_uuid, forced_type) VALUES ('gone', 'turnback')`)
	id := pendingOn(t, db, "station", "gone")

	if err := conflict.Resolve(db, id, conflict.Kept, "ignorée"); err != nil {
		t.Fatalf("Resolve : %v", err)
	}
	if got := texts(t, db, `SELECT forced_type FROM saisi_station_type WHERE station_uuid = 'gone'`); len(got) != 1 {
		t.Errorf("saisie gardée = %v, attendu intacte", got)
	}
	res, to, at := decision(t, db, id)
	if res != "kept" || to != "" {
		t.Errorf("décision = (%q, %q), attendu (\"kept\", \"\")", res, to)
	}
	if _, err := time.Parse(time.RFC3339, at); err != nil || !strings.HasSuffix(at, "Z") {
		t.Errorf("resolved_at = %q, attendu RFC 3339 en UTC", at)
	}
}

// Supprimer vide la saisie de l'entité dans CHAQUE table qui la désigne : une
// table oubliée garderait une saisie que plus rien ne signale.
func TestDeletingClearsEveryEnteredTable(t *testing.T) {
	setups := map[string][]string{
		"station": {
			`INSERT INTO saisi_station_group (id, name) VALUES (1, 'Groupe')`,
			`INSERT INTO saisi_network (id, name) VALUES (1, 'Réseau')`,
			`INSERT INTO saisi_station_type (station_uuid, forced_type) VALUES ('gone', 'turnback')`,
			`INSERT INTO saisi_station_group_member (group_id, station_uuid) VALUES (1, 'gone')`,
			`INSERT INTO saisi_network_station (network_id, station_uuid) VALUES (1, 'gone')`,
		},
		"line":  {`INSERT INTO saisi_line (line_uuid, display_name) VALUES ('gone', 'Ligne A')`},
		"train": {`INSERT INTO saisi_carriage_role (train_uuid, position, role) VALUES ('gone', 0, 'locomotive')`},
	}
	for _, e := range conflict.Entered() {
		t.Run(e.Type, func(t *testing.T) {
			db := newProject(t)
			run(t, db, setups[e.Type]...)
			count := func(r conflict.Ref) int {
				var n int
				if err := db.SQL().QueryRow(`SELECT count(*) FROM ` + r.Table + ` WHERE ` + r.Column + ` = 'gone'`).Scan(&n); err != nil {
					t.Fatal(err)
				}
				return n
			}
			for _, r := range e.Refs {
				if count(r) == 0 {
					t.Fatalf("le test ne remplit pas %s : à compléter", r.Table)
				}
			}
			id := pendingOn(t, db, e.Type, "gone")
			if err := conflict.Resolve(db, id, conflict.Deleted, ""); err != nil {
				t.Fatalf("Resolve : %v", err)
			}
			for _, r := range e.Refs {
				if n := count(r); n != 0 {
					t.Errorf("%s garde %d lignes après suppression", r.Table, n)
				}
			}
			if res, _, _ := decision(t, db, id); res != "deleted" {
				t.Errorf("résolution = %q, attendu \"deleted\"", res)
			}
		})
	}
}

func TestReassigningAStationMovesItsEntriesToABareTarget(t *testing.T) {
	db := newProject(t)
	run(t, db, stations,
		`INSERT INTO saisi_station_group (id, name) VALUES (1, 'Kalington'), (2, 'Centre')`,
		`INSERT INTO saisi_network (id, name) VALUES (1, 'Métro')`,
		`INSERT INTO saisi_station_type (station_uuid, forced_type, notes) VALUES ('gone', 'turnback', 'quai court')`,
		`INSERT INTO saisi_station_group_member (group_id, station_uuid, platform_label) VALUES (1, 'gone', 'A'), (2, 'gone', NULL)`,
		`INSERT INTO saisi_network_station (network_id, station_uuid) VALUES (1, 'gone')`)
	id := pendingOn(t, db, "station", "gone")

	if err := conflict.Resolve(db, id, conflict.Reassigned, "cible"); err != nil {
		t.Fatalf("Resolve : %v", err)
	}
	checks := []struct {
		query string
		want  []string
	}{
		{`SELECT forced_type || '/' || notes FROM saisi_station_type WHERE station_uuid = ?`, []string{"turnback/quai court"}},
		{`SELECT group_id || ':' || COALESCE(platform_label, '') FROM saisi_station_group_member WHERE station_uuid = ? ORDER BY group_id`, []string{"1:A", "2:"}},
		{`SELECT network_id FROM saisi_network_station WHERE station_uuid = ?`, []string{"1"}},
	}
	for _, c := range checks {
		if got := texts(t, db, c.query, "cible"); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s\n  cible = %v, attendu %v", c.query, got, c.want)
		}
		if got := texts(t, db, c.query, "gone"); len(got) != 0 {
			t.Errorf("%s\n  l'entité disparue garde %v", c.query, got)
		}
	}
	if res, to, _ := decision(t, db, id); res != "reassigned" || to != "cible" {
		t.Errorf("décision = (%q, %q), attendu (\"reassigned\", \"cible\")", res, to)
	}
}

// La cible garde ce qu'elle porte : ses appartenances s'additionnent à celles de
// l'entité disparue, et un champ à valeur unique n'est rempli que s'il est vide.
func TestReassigningOntoAnAnnotatedStationKeepsTheTargetsOwnEntries(t *testing.T) {
	db := newProject(t)
	run(t, db, stations,
		`INSERT INTO saisi_station_group (id, name) VALUES (1, 'Kalington'), (2, 'Centre')`,
		`INSERT INTO saisi_network (id, name) VALUES (1, 'Métro'), (2, 'Fret')`,
		`INSERT INTO saisi_station_type (station_uuid, forced_type, notes) VALUES ('gone', 'turnback', 'quai court'), ('cible', 'commercial', NULL)`,
		`INSERT INTO saisi_station_group_member (group_id, station_uuid, platform_label) VALUES (1, 'gone', 'A'), (2, 'gone', 'B'), (1, 'cible', NULL)`,
		`INSERT INTO saisi_network_station (network_id, station_uuid) VALUES (1, 'gone'), (2, 'gone'), (1, 'cible')`)
	id := pendingOn(t, db, "station", "gone")

	tr, err := conflict.Preview(db, id, "cible")
	if err != nil {
		t.Fatalf("Preview : %v", err)
	}
	wantMoved := []conflict.Item{
		{Field: "notes", Value: "quai court"},
		{Field: "group", Value: "Centre"},
		{Field: "platform_label", Group: "Centre", Value: "B"},
		{Field: "platform_label", Group: "Kalington", Value: "A"},
		{Field: "network", Value: "Fret"},
	}
	wantDropped := []conflict.Item{{Field: "type", Value: "turnback", Kept: "commercial"}}
	if !reflect.DeepEqual(tr.Moved, wantMoved) {
		t.Errorf("reporté = %+v\nattendu   %+v", tr.Moved, wantMoved)
	}
	if !reflect.DeepEqual(tr.Dropped, wantDropped) {
		t.Errorf("abandonné = %+v, attendu %+v", tr.Dropped, wantDropped)
	}

	if err := conflict.Resolve(db, id, conflict.Reassigned, "cible"); err != nil {
		t.Fatalf("Resolve : %v", err)
	}
	checks := []struct {
		query string
		want  []string
	}{
		{`SELECT forced_type || '/' || COALESCE(notes, '') FROM saisi_station_type WHERE station_uuid = 'cible'`, []string{"commercial/quai court"}},
		{`SELECT group_id || ':' || COALESCE(platform_label, '') FROM saisi_station_group_member WHERE station_uuid = 'cible' ORDER BY group_id`, []string{"1:A", "2:B"}},
		{`SELECT network_id FROM saisi_network_station WHERE station_uuid = 'cible' ORDER BY network_id`, []string{"1", "2"}},
	}
	for _, c := range checks {
		if got := texts(t, db, c.query); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s\n  = %v, attendu %v", c.query, got, c.want)
		}
	}
}

func TestReassigningALineFillsOnlyTheTargetsEmptyFields(t *testing.T) {
	db := newProject(t)
	run(t, db,
		`INSERT INTO extrait_line (uuid, origin, status, raw_name) VALUES ('cible', 'navigator', 'active', 'B'), ('nue', 'schedule', 'active', NULL)`,
		`INSERT INTO saisi_network (id, name) VALUES (1, 'Métro')`,
		`INSERT INTO saisi_line (line_uuid, display_name, color, network_id, notes) VALUES ('gone', 'Ligne A', '#FF0000', 1, 'à prolonger')`,
		`INSERT INTO saisi_line (line_uuid, display_name) VALUES ('cible', 'Ligne B')`)
	id := pendingOn(t, db, "line", "gone")

	tr, err := conflict.Preview(db, id, "cible")
	if err != nil {
		t.Fatalf("Preview : %v", err)
	}
	if want := []conflict.Item{{Field: "name", Value: "Ligne A", Kept: "Ligne B"}}; !reflect.DeepEqual(tr.Dropped, want) {
		t.Errorf("abandonné = %+v, attendu %+v", tr.Dropped, want)
	}
	if len(tr.Moved) != 3 {
		t.Errorf("reporté = %+v, attendu la couleur, le réseau et les notes", tr.Moved)
	}
	if err := conflict.Resolve(db, id, conflict.Reassigned, "cible"); err != nil {
		t.Fatalf("Resolve : %v", err)
	}
	got := texts(t, db, `SELECT display_name || '|' || color || '|' || network_id || '|' || notes FROM saisi_line ORDER BY line_uuid`)
	if want := []string{"Ligne B|#FF0000|1|à prolonger"}; !reflect.DeepEqual(got, want) {
		t.Errorf("saisi_line = %v, attendu %v", got, want)
	}

	// Une cible sans saisie la reçoit entière.
	run(t, db, `INSERT INTO saisi_line (line_uuid, display_name, color) VALUES ('gone2', 'Ligne C', '#00FF00')`)
	id = pendingOn(t, db, "line", "gone2")
	if err := conflict.Resolve(db, id, conflict.Reassigned, "nue"); err != nil {
		t.Fatalf("Resolve : %v", err)
	}
	got = texts(t, db, `SELECT display_name || '|' || color FROM saisi_line WHERE line_uuid = 'nue'`)
	if want := []string{"Ligne C|#00FF00"}; !reflect.DeepEqual(got, want) {
		t.Errorf("cible nue = %v, attendu %v", got, want)
	}
}

// Une rame rallongée est réassemblée par Create sous un nouvel UUID, et la
// cible peut être plus courte : les rôles sont reportés dans la limite de sa
// longueur, sans écraser ceux qu'elle porte déjà.
func TestReassignedRolesStopAtTheTargetTrainsLength(t *testing.T) {
	db := newProject(t)
	run(t, db,
		`INSERT INTO extrait_train (uuid, name, carriage_count) VALUES ('cible', 'Rame 2', 3)`,
		`INSERT INTO saisi_carriage_role (train_uuid, position, role) VALUES
		   ('gone', 0, 'locomotive'), ('gone', 1, 'passenger'), ('gone', 2, 'passenger'), ('gone', 3, 'driving_trailer'),
		   ('cible', 1, 'freight')`)
	id := pendingOn(t, db, "train", "gone")

	tr, err := conflict.Preview(db, id, "cible")
	if err != nil {
		t.Fatalf("Preview : %v", err)
	}
	wantMoved := []conflict.Item{
		{Field: "role", Position: 0, Value: "locomotive"},
		{Field: "role", Position: 2, Value: "passenger"},
	}
	wantDropped := []conflict.Item{
		{Field: "role", Position: 1, Value: "passenger", Kept: "freight"},
		{Field: "role", Position: 3, Value: "driving_trailer"},
	}
	if !reflect.DeepEqual(tr.Moved, wantMoved) || !reflect.DeepEqual(tr.Dropped, wantDropped) {
		t.Errorf("aperçu = %+v\nattendu reporté %+v, abandonné %+v", tr, wantMoved, wantDropped)
	}
	if err := conflict.Resolve(db, id, conflict.Reassigned, "cible"); err != nil {
		t.Fatalf("Resolve : %v", err)
	}
	got := texts(t, db, `SELECT train_uuid || ':' || position || ':' || role FROM saisi_carriage_role ORDER BY train_uuid, position`)
	if want := []string{"cible:0:locomotive", "cible:1:freight", "cible:2:passenger"}; !reflect.DeepEqual(got, want) {
		t.Errorf("rôles = %v, attendu %v", got, want)
	}
}

func TestPreviewWritesNothing(t *testing.T) {
	db := newProject(t)
	run(t, db, stations, `INSERT INTO saisi_station_type (station_uuid, forced_type) VALUES ('gone', 'turnback')`)
	id := pendingOn(t, db, "station", "gone")

	if _, err := conflict.Preview(db, id, "cible"); err != nil {
		t.Fatalf("Preview : %v", err)
	}
	got := texts(t, db, `SELECT station_uuid FROM saisi_station_type`)
	if !reflect.DeepEqual(got, []string{"gone"}) {
		t.Errorf("saisie après aperçu = %v, attendu intacte", got)
	}
	if res, _, _ := decision(t, db, id); res != "pending" {
		t.Errorf("résolution = %q après un aperçu", res)
	}
}

func TestAResolutionIsRefusedWithoutTouchingAnything(t *testing.T) {
	db := newProject(t)
	run(t, db, stations,
		`INSERT INTO extrait_train (uuid, carriage_count) VALUES ('rame', 2)`,
		`INSERT INTO saisi_station_type (station_uuid, forced_type) VALUES ('gone', 'turnback')`)
	id := pendingOn(t, db, "station", "gone")

	cases := []struct {
		name, resolution, target string
		want                     error
	}{
		{"cible absente de la sauvegarde", conflict.Reassigned, "inconnue", conflict.ErrBadResolution},
		{"cible d'un autre type", conflict.Reassigned, "rame", conflict.ErrBadResolution},
		{"sans cible", conflict.Reassigned, "", conflict.ErrBadResolution},
		{"sur elle-même", conflict.Reassigned, "gone", conflict.ErrBadResolution},
		{"décision inconnue", "pending", "", conflict.ErrBadResolution},
	}
	for _, c := range cases {
		if err := conflict.Resolve(db, id, c.resolution, c.target); !errors.Is(err, c.want) {
			t.Errorf("%s : %v, attendu %v", c.name, err, c.want)
		}
	}
	if res, _, _ := decision(t, db, id); res != "pending" {
		t.Errorf("résolution = %q après des refus", res)
	}
	if got := texts(t, db, `SELECT station_uuid FROM saisi_station_type`); !reflect.DeepEqual(got, []string{"gone"}) {
		t.Errorf("saisie = %v après des refus", got)
	}

	if err := conflict.Resolve(db, id+1, conflict.Kept, ""); !errors.Is(err, conflict.ErrNoConflict) {
		t.Errorf("conflit inconnu : %v, attendu ErrNoConflict", err)
	}
	if err := conflict.Resolve(db, id, conflict.Kept, ""); err != nil {
		t.Fatal(err)
	}
	if err := conflict.Resolve(db, id, conflict.Deleted, ""); !errors.Is(err, conflict.ErrSettled) {
		t.Errorf("conflit déjà tranché : %v, attendu ErrSettled", err)
	}
	if _, err := conflict.Preview(db, id, "cible"); !errors.Is(err, conflict.ErrSettled) {
		t.Errorf("aperçu d'un conflit tranché : %v, attendu ErrSettled", err)
	}
}

// Les cibles probables viennent en tête : même nom d'abord, puis apparues au
// même import. L'entité disparue elle-même n'est jamais proposée.
func TestCandidatesPutLikelyTargetsFirst(t *testing.T) {
	db := newProject(t)
	id := pendingOn(t, db, "station", "gone")
	run(t, db,
		`INSERT INTO extrait_station (uuid, name) VALUES
		   ('a', 'Alpha'), ('z', 'Zeta'), ('neuve', 'Bêta'), ('homonyme', 'hermès'), ('gone', 'Hermès')`,
		`INSERT INTO sync_change (import_id, entity_type, entity_uuid, change_type, old_value, new_value) VALUES
		   (1, 'station', 'gone', 'removed', 'Hermès', NULL),
		   (1, 'station', 'neuve', 'added', NULL, 'Bêta')`)

	got, err := conflict.Candidates(db, id)
	if err != nil {
		t.Fatalf("Candidates : %v", err)
	}
	want := []conflict.Candidate{
		{UUID: "homonyme", Name: "hermès", SameName: true, Likely: true},
		{UUID: "neuve", Name: "Bêta", Appeared: true, Likely: true},
		{UUID: "a", Name: "Alpha"},
		{UUID: "z", Name: "Zeta"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("cibles = %+v\nattendu %+v", got, want)
	}
}

// Une ligne disparue garde le nom que le joueur lui avait donné ; une autre
// entité, celui du dernier rapport qui l'a retirée. Un conflit tranché n'est
// plus listé.
func TestPendingNamesTheVanishedEntities(t *testing.T) {
	db := newProject(t)
	run(t, db, `INSERT INTO saisi_line (line_uuid, display_name) VALUES ('ligne', 'Ligne Bleue')`)
	line := pendingOn(t, db, conflict.Line, "ligne")
	station := pendingOn(t, db, conflict.Station, "quai")
	settled := pendingOn(t, db, conflict.Train, "rame")
	run(t, db,
		`INSERT INTO sync_change (import_id, entity_type, entity_uuid, change_type, old_value) VALUES
		   (1, 'line', 'ligne', 'removed', 'L1'),
		   (1, 'station', 'quai', 'removed', 'Ancien nom'),
		   (2, 'station', 'quai', 'removed', 'Vieux Terminus')`)
	if err := conflict.Resolve(db, settled, conflict.Kept, ""); err != nil {
		t.Fatal(err)
	}

	got, err := conflict.Pending(db.SQL())
	if err != nil {
		t.Fatalf("Pending : %v", err)
	}
	want := []conflict.Conflict{
		{ID: line, ImportID: 1, Type: "line", UUID: "ligne", Name: "Ligne Bleue", Reason: "line_removed"},
		{ID: station, ImportID: 2, Type: "station", UUID: "quai", Name: "Vieux Terminus", Reason: "station_removed"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("conflits = %+v\nattendu   %+v", got, want)
	}
}
