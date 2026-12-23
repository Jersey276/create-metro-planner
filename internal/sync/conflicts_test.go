package sync_test

import (
	"database/sql"
	"testing"

	sync "github.com/Jersey276/create-metro-planner/internal/sync"
)

// Le cœur de la recette R-12 bis : une gare annotée qui disparaît de la map
// devient un conflit à arbitrer, et sa saisie EST CONSERVÉE. L'outil signale, il
// ne tranche pas à la place du joueur.
func TestAnAnnotatedStationGoneFromTheSaveBecomesAConflict(t *testing.T) {
	db := newProject(t)
	dir := saveDir(t, "elderland")
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("import initial : %v", err)
	}
	if _, err := db.SQL().Exec(
		`INSERT INTO saisi_station_type (station_uuid, forced_type) VALUES ('fantome', 'turnback')`,
	); err != nil {
		t.Fatalf("saisie : %v", err)
	}

	res, err := sync.Import(db, dir, "test")
	if err != nil {
		t.Fatalf("réimport : %v", err)
	}

	var kind, reason, resolution string
	if err := db.SQL().QueryRow(
		`SELECT entity_type, reason, resolution FROM sync_conflict
		  WHERE import_id = ? AND entity_uuid = 'fantome'`, res.ImportID,
	).Scan(&kind, &reason, &resolution); err != nil {
		t.Fatalf("lecture du conflit : %v", err)
	}
	if kind != "station" || reason != "station_removed" {
		t.Errorf("conflit (%q, %q), attendu (\"station\", \"station_removed\")", kind, reason)
	}
	if resolution != "pending" {
		t.Errorf("resolution = %q, attendu \"pending\"", resolution)
	}

	var saisie string
	if err := db.SQL().QueryRow(
		`SELECT forced_type FROM saisi_station_type WHERE station_uuid = 'fantome'`,
	).Scan(&saisie); err != nil {
		t.Fatalf("la saisie a disparu avec l'entité : %v", err)
	}
}

// Une entité disparue SANS saisie n'est pas un conflit : il n'y a rien à
// arbitrer, et le rapport de changements suffit à la signaler.
func TestARemovedEntityWithoutEnteredDataIsNoConflict(t *testing.T) {
	db := newProject(t)
	dir := saveDir(t, "elderland")
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("import initial : %v", err)
	}
	if _, err := db.SQL().Exec(
		`INSERT INTO extrait_station (uuid, name, block_x, block_y, block_z, dimension_idx)
		 VALUES ('sans-saisie', 'Sans saisie', 0, 64, 0, 0)`); err != nil {
		t.Fatalf("insertion : %v", err)
	}

	res, err := sync.Import(db, dir, "test")
	if err != nil {
		t.Fatalf("réimport : %v", err)
	}

	if got := rowCount(t, db, "sync_conflict"); got != 0 {
		t.Errorf("%d conflits pour une disparition sans saisie", got)
	}
	// Elle figure bien au rapport, elle : c'est la différence entre informer et
	// demander un arbitrage.
	var n int
	if err := db.SQL().QueryRow(
		`SELECT count(*) FROM sync_change WHERE import_id = ? AND entity_uuid = 'sans-saisie'`,
		res.ImportID).Scan(&n); err != nil {
		t.Fatalf("comptage : %v", err)
	}
	if n != 1 {
		t.Errorf("%d lignes au rapport pour la gare disparue, attendu 1", n)
	}
}

// Une saisie dont l'entité existe toujours ne fait pas conflit, même après
// plusieurs imports : sinon chaque réimport en fabriquerait de faux.
func TestAnEnteredRowOnALivingEntityIsNoConflict(t *testing.T) {
	db := newProject(t)
	dir := saveDir(t, "elderland")
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("import initial : %v", err)
	}
	var uuid string
	if err := db.SQL().QueryRow(`SELECT uuid FROM extrait_station LIMIT 1`).Scan(&uuid); err != nil {
		t.Fatalf("lecture d'une gare : %v", err)
	}
	if _, err := db.SQL().Exec(
		`INSERT INTO saisi_station_type (station_uuid, forced_type) VALUES (?, 'technical')`, uuid,
	); err != nil {
		t.Fatalf("saisie : %v", err)
	}

	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("réimport : %v", err)
	}
	if got := rowCount(t, db, "sync_conflict"); got != 0 {
		t.Errorf("%d conflits sur une gare toujours présente", got)
	}
}

// Une même gare annotée dans plusieurs tables ne vaut qu'un conflit : l'arbitrage
// porte sur l'entité, pas sur chaque saisie qui la mentionne.
func TestOneConflictPerEntityNotPerEnteredTable(t *testing.T) {
	db := newProject(t)
	dir := saveDir(t, "elderland")
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("import initial : %v", err)
	}
	if _, err := db.SQL().Exec(
		`INSERT INTO saisi_network (id, name) VALUES (1, 'Réseau')`); err != nil {
		t.Fatalf("réseau : %v", err)
	}
	for _, q := range []string{
		`INSERT INTO saisi_station_type (station_uuid, forced_type) VALUES ('fantome', 'waypoint')`,
		`INSERT INTO saisi_network_station (network_id, station_uuid) VALUES (1, 'fantome')`,
	} {
		if _, err := db.SQL().Exec(q); err != nil {
			t.Fatalf("saisie : %v", err)
		}
	}

	res, err := sync.Import(db, dir, "test")
	if err != nil {
		t.Fatalf("réimport : %v", err)
	}

	var n int
	if err := db.SQL().QueryRow(
		`SELECT count(*) FROM sync_conflict WHERE import_id = ? AND entity_uuid = 'fantome'`,
		res.ImportID).Scan(&n); err != nil {
		t.Fatalf("comptage : %v", err)
	}
	if n != 1 {
		t.Errorf("%d conflits pour une gare annotée dans deux tables, attendu 1", n)
	}
}

// Les conflits sont rattachés à leur import : un import propre n'hérite pas de
// ceux du précédent, et l'historique reste lisible.
func TestConflictsAreScopedToTheirImport(t *testing.T) {
	db := newProject(t)
	dir := saveDir(t, "elderland")
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("import initial : %v", err)
	}
	if _, err := db.SQL().Exec(
		`INSERT INTO saisi_carriage_role (train_uuid, position, role) VALUES ('rame-morte', 0, 'locomotive')`,
	); err != nil {
		t.Fatalf("saisie : %v", err)
	}

	first, err := sync.Import(db, dir, "test")
	if err != nil {
		t.Fatalf("deuxième import : %v", err)
	}
	second, err := sync.Import(db, dir, "test")
	if err != nil {
		t.Fatalf("troisième import : %v", err)
	}

	// La rame reste introuvable : chaque import en signale le conflit sous son
	// propre identifiant.
	for _, id := range []int64{first.ImportID, second.ImportID} {
		var reason sql.NullString
		if err := db.SQL().QueryRow(
			`SELECT reason FROM sync_conflict WHERE import_id = ? AND entity_uuid = 'rame-morte'`, id,
		).Scan(&reason); err != nil {
			t.Fatalf("conflit absent de l'import %d : %v", id, err)
		}
		if reason.String != "train_removed" {
			t.Errorf("reason = %q, attendu \"train_removed\"", reason.String)
		}
	}
}

// Chaque table de saisie déclenche à elle seule le conflit : si une seule était
// consultée, une annotation portée par une autre disparaîtrait sans arbitrage.
func TestEveryEnteredTableRaisesItsOwnConflict(t *testing.T) {
	dir := saveDir(t, "elderland")
	cases := []struct {
		table string
		setup []string
		kind  string
	}{
		{table: "saisi_station_type", kind: "station", setup: []string{
			`INSERT INTO saisi_station_type (station_uuid, forced_type) VALUES ('orpheline', 'waypoint')`,
		}},
		{table: "saisi_station_group_member", kind: "station", setup: []string{
			`INSERT INTO saisi_station_group (id, name) VALUES (1, 'Groupe')`,
			`INSERT INTO saisi_station_group_member (group_id, station_uuid) VALUES (1, 'orpheline')`,
		}},
		{table: "saisi_network_station", kind: "station", setup: []string{
			`INSERT INTO saisi_network (id, name) VALUES (1, 'Réseau')`,
			`INSERT INTO saisi_network_station (network_id, station_uuid) VALUES (1, 'orpheline')`,
		}},
		{table: "saisi_line", kind: "line", setup: []string{
			`INSERT INTO saisi_line (line_uuid, display_name) VALUES ('orpheline', 'Ligne A')`,
		}},
		{table: "saisi_carriage_role", kind: "train", setup: []string{
			`INSERT INTO saisi_carriage_role (train_uuid, position, role) VALUES ('orpheline', 0, 'passenger')`,
		}},
	}

	for _, c := range cases {
		t.Run(c.table, func(t *testing.T) {
			db := newProject(t)
			if _, err := sync.Import(db, dir, "test"); err != nil {
				t.Fatalf("import initial : %v", err)
			}
			for _, q := range c.setup {
				if _, err := db.SQL().Exec(q); err != nil {
					t.Fatalf("saisie : %v", err)
				}
			}

			res, err := sync.Import(db, dir, "test")
			if err != nil {
				t.Fatalf("réimport : %v", err)
			}

			var kind string
			if err := db.SQL().QueryRow(
				`SELECT entity_type FROM sync_conflict WHERE import_id = ? AND entity_uuid = 'orpheline'`,
				res.ImportID).Scan(&kind); err != nil {
				t.Fatalf("aucun conflit pour une saisie dans %s : %v", c.table, err)
			}
			if kind != c.kind {
				t.Errorf("entity_type = %q, attendu %q", kind, c.kind)
			}
		})
	}
}
