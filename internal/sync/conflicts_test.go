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
	// La gare a existé — le réimport est ce qui la fait disparaître, la
	// sauvegarde ne la contenant pas.
	if _, err := db.SQL().Exec(
		`INSERT INTO extrait_station (uuid, name, block_x, block_y, block_z, dimension_idx)
		 VALUES ('fantome', 'Gare fantôme', 0, 64, 0, 0)`); err != nil {
		t.Fatalf("gare préalable : %v", err)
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
		`INSERT INTO extrait_station (uuid, name, block_x, block_y, block_z, dimension_idx)
		 VALUES ('fantome', 'Gare fantôme', 0, 64, 0, 0)`); err != nil {
		t.Fatalf("gare préalable : %v", err)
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

// Un conflit est posé UNE FOIS et attend l'arbitrage : les imports suivants ne
// le réinscrivent pas. Sans cela la décision du joueur serait noyée sous des
// doublons, un « kept » suivi de trois « pending » ne voulant plus rien dire.
func TestAConflictIsRaisedOnceAndNotRepeated(t *testing.T) {
	db := newProject(t)
	dir := saveDir(t, "elderland")
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("import initial : %v", err)
	}
	if _, err := db.SQL().Exec(
		`INSERT INTO extrait_train (uuid) VALUES ('rame-morte')`); err != nil {
		t.Fatalf("rame préalable : %v", err)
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

	// Le conflit appartient au premier import qui l'a constaté, et à lui seul.
	var reason sql.NullString
	if err := db.SQL().QueryRow(
		`SELECT reason FROM sync_conflict WHERE import_id = ? AND entity_uuid = 'rame-morte'`,
		first.ImportID).Scan(&reason); err != nil {
		t.Fatalf("conflit absent de l'import qui l'a constaté : %v", err)
	}
	if reason.String != "train_removed" {
		t.Errorf("reason = %q, attendu \"train_removed\"", reason.String)
	}
	var later int
	if err := db.SQL().QueryRow(
		`SELECT count(*) FROM sync_conflict WHERE import_id = ?`, second.ImportID).Scan(&later); err != nil {
		t.Fatalf("comptage : %v", err)
	}
	if later != 0 {
		t.Errorf("%d conflits réinscrits par l'import suivant", later)
	}
	if total := rowCount(t, db, "sync_conflict"); total != 1 {
		t.Errorf("%d lignes de conflit en tout, attendu 1", total)
	}
}

// Chaque table de saisie déclenche à elle seule le conflit : si une seule était
// consultée, une annotation portée par une autre disparaîtrait sans arbitrage.
func TestEveryEnteredTableRaisesItsOwnConflict(t *testing.T) {
	dir := saveDir(t, "elderland")
	// L'entité préalable est insérée dans la table extraite : le réimport la
	// balaiera, puisque la sauvegarde ne la contient pas.
	const station = `INSERT INTO extrait_station (uuid, name, block_x, block_y, block_z, dimension_idx)
	                 VALUES ('orpheline', 'Orpheline', 0, 64, 0, 0)`
	const line = `INSERT INTO extrait_line (uuid, origin, status) VALUES ('orpheline', 'navigator', 'active')`
	const train = `INSERT INTO extrait_train (uuid) VALUES ('orpheline')`

	cases := []struct {
		table  string
		exists []string
		setup  []string
		kind   string
	}{
		{table: "saisi_station_type", kind: "station", exists: []string{station}, setup: []string{
			`INSERT INTO saisi_station_type (station_uuid, forced_type) VALUES ('orpheline', 'waypoint')`,
		}},
		{table: "saisi_station_group_member", kind: "station", exists: []string{station}, setup: []string{
			`INSERT INTO saisi_station_group (id, name) VALUES (1, 'Groupe')`,
			`INSERT INTO saisi_station_group_member (group_id, station_uuid) VALUES (1, 'orpheline')`,
		}},
		{table: "saisi_network_station", kind: "station", exists: []string{station}, setup: []string{
			`INSERT INTO saisi_network (id, name) VALUES (1, 'Réseau')`,
			`INSERT INTO saisi_network_station (network_id, station_uuid) VALUES (1, 'orpheline')`,
		}},
		{table: "saisi_line", kind: "line", exists: []string{line}, setup: []string{
			`INSERT INTO saisi_line (line_uuid, display_name) VALUES ('orpheline', 'Ligne A')`,
		}},
		{table: "saisi_carriage_role", kind: "train", exists: []string{train}, setup: []string{
			`INSERT INTO saisi_carriage_role (train_uuid, position, role) VALUES ('orpheline', 0, 'passenger')`,
		}},
		{table: "saisi_train_speed", kind: "train", exists: []string{train}, setup: []string{
			`INSERT INTO saisi_train_speed (train_uuid, max_speed) VALUES ('orpheline', 28)`,
		}},
	}

	for _, c := range cases {
		t.Run(c.table, func(t *testing.T) {
			db := newProject(t)
			if _, err := sync.Import(db, dir, "test"); err != nil {
				t.Fatalf("import initial : %v", err)
			}
			// L'entité doit avoir existé pour pouvoir disparaître : une saisie sur
			// un UUID inconnu de l'état antérieur ne désigne rien que cet import
			// ait retiré, et ne fait donc pas conflit.
			for _, q := range c.exists {
				if _, err := db.SQL().Exec(q); err != nil {
					t.Fatalf("entité préalable : %v", err)
				}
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

// La décision du joueur survit aux imports suivants : c'est la raison d'être du
// non-doublonnage. Un conflit arbitré ne doit pas réapparaître « pending ».
func TestAnArbitratedConflictStaysArbitrated(t *testing.T) {
	db := newProject(t)
	dir := saveDir(t, "elderland")
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("import initial : %v", err)
	}
	if _, err := db.SQL().Exec(
		`INSERT INTO extrait_station (uuid, name, block_x, block_y, block_z, dimension_idx)
		 VALUES ('fantome', 'Gare fantôme', 0, 64, 0, 0)`); err != nil {
		t.Fatalf("gare préalable : %v", err)
	}
	if _, err := db.SQL().Exec(
		`INSERT INTO saisi_station_type (station_uuid, forced_type) VALUES ('fantome', 'turnback')`,
	); err != nil {
		t.Fatalf("saisie : %v", err)
	}
	raised, err := sync.Import(db, dir, "test")
	if err != nil {
		t.Fatalf("import qui lève le conflit : %v", err)
	}
	if _, err := db.SQL().Exec(
		`UPDATE sync_conflict SET resolution = 'kept', resolved_at = '2026-12-23T00:00:00Z'
		  WHERE import_id = ? AND entity_uuid = 'fantome'`, raised.ImportID); err != nil {
		t.Fatalf("arbitrage : %v", err)
	}

	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("import suivant : %v", err)
	}

	var total, pending int
	if err := db.SQL().QueryRow(
		`SELECT count(*), coalesce(sum(resolution = 'pending'), 0) FROM sync_conflict
		  WHERE entity_uuid = 'fantome'`).Scan(&total, &pending); err != nil {
		t.Fatalf("comptage : %v", err)
	}
	if total != 1 {
		t.Errorf("%d lignes de conflit pour la même gare, attendu 1", total)
	}
	if pending != 0 {
		t.Errorf("%d conflits en attente après arbitrage — la décision est noyée", pending)
	}
}

// Une ligne créée à la main n'est dans AUCUNE sauvegarde : elle ne peut pas
// « disparaître », et ne doit donc jamais faire conflit.
func TestAManualLineIsNeverAConflict(t *testing.T) {
	db := newProject(t)
	dir := saveDir(t, "elderland")
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("import initial : %v", err)
	}
	if _, err := db.SQL().Exec(
		`INSERT INTO saisi_line (line_uuid, display_name) VALUES ('ma-ligne', 'Ligne maison')`,
	); err != nil {
		t.Fatalf("saisie : %v", err)
	}

	for i := range 2 {
		if _, err := sync.Import(db, dir, "test"); err != nil {
			t.Fatalf("import %d : %v", i+2, err)
		}
	}

	var n int
	if err := db.SQL().QueryRow(
		`SELECT count(*) FROM sync_conflict WHERE entity_uuid = 'ma-ligne'`).Scan(&n); err != nil {
		t.Fatalf("comptage : %v", err)
	}
	if n != 0 {
		t.Errorf("%d faux conflits sur une ligne créée à la main", n)
	}
}

// Une entité qui disparaît, revient, puis redisparaît ne vaut qu'un conflit.
// C'est le cas que le filtre sur l'état antérieur ne couvre pas : à chaque
// retour elle repasse par cet état, et seul le non-doublonnage tient alors.
func TestAFlappingEntityRaisesASingleConflict(t *testing.T) {
	db := newProject(t)
	dir := saveDir(t, "elderland")
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("import initial : %v", err)
	}

	for tour := 1; tour <= 3; tour++ {
		// La gare reparaît — un joueur la reconstruit — puis le réimport la
		// retire de nouveau, la sauvegarde de test ne la contenant pas.
		if _, err := db.SQL().Exec(
			`INSERT OR IGNORE INTO extrait_station (uuid, name, block_x, block_y, block_z, dimension_idx)
			 VALUES ('fantome', 'Gare fantôme', 0, 64, 0, 0)`); err != nil {
			t.Fatalf("gare du tour %d : %v", tour, err)
		}
		if _, err := db.SQL().Exec(
			`INSERT OR IGNORE INTO saisi_station_type (station_uuid, forced_type)
			 VALUES ('fantome', 'turnback')`); err != nil {
			t.Fatalf("saisie du tour %d : %v", tour, err)
		}
		if _, err := sync.Import(db, dir, "test"); err != nil {
			t.Fatalf("import du tour %d : %v", tour, err)
		}
	}

	var total int
	if err := db.SQL().QueryRow(
		`SELECT count(*) FROM sync_conflict WHERE entity_uuid = 'fantome'`).Scan(&total); err != nil {
		t.Fatalf("comptage : %v", err)
	}
	if total != 1 {
		t.Errorf("%d lignes de conflit après trois disparitions, attendu 1", total)
	}
}
