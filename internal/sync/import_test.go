package sync_test

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/reader"
	"github.com/Jersey276/create-metro-planner/internal/store"
	sync "github.com/Jersey276/create-metro-planner/internal/sync"
)

// rowCount reports how many rows a table holds.
func rowCount(t *testing.T, db *store.DB, table string) int {
	t.Helper()
	var n int
	// Le nom vient du test, jamais d'une entrée.
	if err := db.SQL().QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil {
		t.Fatalf("comptage de %s : %v", table, err)
	}
	return n
}

// Les volumes écrits en base sont ceux que les extracteurs relèvent : ce test
// est le garde-fou de la reconstruction, et non de l'extraction. Une colonne mal
// nommée ou une table oubliée s'y verrait là où un simple « ça ne plante pas »
// laisserait passer une table vide.
func TestImportFillsEveryTable(t *testing.T) {
	cases := []struct {
		save string
		want map[string]int
	}{
		{"elderland", map[string]int{
			"extrait_mod": 28, "extrait_dimension": 1, "extrait_rail_graph": 2,
			"extrait_station": 9, "extrait_track_edge": 531, "extrait_signal": 18,
			"extrait_signal_block": 61, "extrait_train": 3, "extrait_carriage": 8,
			"extrait_measured_time": 3, "extrait_train_service": 1,
			// Navigator n'a aucune ligne sur cette map, d'où zéro groupe ; la seule
			// ligne est déduite de l'horaire, sur lequel roule un seul des trois trains.
			"extrait_station_group": 0, "extrait_line": 1,
			"extrait_line_stop": 3, "extrait_train_line": 1,
		}},
		{"midway", map[string]int{
			"extrait_mod": 28, "extrait_dimension": 1, "extrait_rail_graph": 22,
			"extrait_station": 113, "extrait_station_group": 27,
			// 82 membres, dont cinq désignent chacun deux quais du même nom.
			"extrait_station_group_member": 87, "extrait_track_edge": 6173,
			"extrait_signal": 227, "extrait_signal_block": 3334, "extrait_line": 12,
			// Deux horaires servent chacun deux lignes, d'où 32 rattachements pour 30
			// trains munis d'un horaire.
			"extrait_line_stop": 80, "extrait_train_line": 32,
			"extrait_train": 38, "extrait_carriage": 207,
			"extrait_measured_time": 376, "extrait_train_service": 30,
		}},
	}
	for _, c := range cases {
		t.Run(c.save, func(t *testing.T) {
			db := newProject(t)
			if _, err := sync.Import(db, saveDir(t, c.save), "test"); err != nil {
				t.Fatalf("Import : %v", err)
			}
			for table, want := range c.want {
				if got := rowCount(t, db, table); got != want {
					t.Errorf("%s : %d lignes, attendu %d", table, got, want)
				}
			}
		})
	}
}

// Deux tables restent vides : aucun point nommé dans les deux maps, et pas encore
// de compositions. Le test les nomme pour qu'un futur remplissage soit un choix
// et non un effet de bord.
func TestTablesDeferredToLaterBatchesStayEmpty(t *testing.T) {
	db := newProject(t)
	if _, err := sync.Import(db, saveDir(t, "midway"), "test"); err != nil {
		t.Fatalf("Import : %v", err)
	}
	for _, table := range []string{
		"extrait_track_point", "extrait_composition",
	} {
		if got := rowCount(t, db, table); got != 0 {
			t.Errorf("%s : %d lignes, attendu 0 — si c'est voulu, la décision "+
				"correspondante est à mettre à jour", table, got)
		}
	}
}

// Un réimport régénère les tables extraites sans les accumuler. C'est le cœur de
// R-12 bis : le fichier projet garde le dernier état, pas un historique.
func TestReimportReplacesInsteadOfAccumulating(t *testing.T) {
	db := newProject(t)
	dir := saveDir(t, "elderland")

	first, err := sync.Import(db, dir, "test")
	if err != nil {
		t.Fatalf("premier import : %v", err)
	}
	before := map[string]int{}
	for _, table := range sync.ExtractedTables() {
		before[table] = rowCount(t, db, table)
	}

	second, err := sync.Import(db, dir, "test")
	if err != nil {
		t.Fatalf("second import : %v", err)
	}
	if second.ImportID == first.ImportID {
		t.Errorf("les deux imports portent l'identifiant %d", first.ImportID)
	}
	for _, table := range sync.ExtractedTables() {
		if got := rowCount(t, db, table); got != before[table] {
			t.Errorf("%s : %d lignes après réimport, %d après le premier",
				table, got, before[table])
		}
	}
	// Une seule ligne de métadonnées, quel que soit le nombre d'imports.
	if got := rowCount(t, db, "meta"); got != 1 {
		t.Errorf("meta : %d lignes, attendu 1", got)
	}
	if got := rowCount(t, db, "sync_import"); got != 2 {
		t.Errorf("sync_import : %d lignes, attendu 2", got)
	}
}

// Une sauvegarde illisible ne doit rien laisser derrière elle : le fichier
// projet garde son état antérieur plutôt que de perdre la moitié de son réseau.
func TestAFailedImportLeavesTheProjectUntouched(t *testing.T) {
	db := newProject(t)
	if _, err := sync.Import(db, saveDir(t, "elderland"), "test"); err != nil {
		t.Fatalf("import initial : %v", err)
	}
	before := map[string]int{}
	for _, table := range sync.ExtractedTables() {
		before[table] = rowCount(t, db, table)
	}
	firstAt, _, err := sync.LastImport(db)
	if err != nil {
		t.Fatalf("LastImport : %v", err)
	}

	if _, err := sync.Import(db, t.TempDir(), "test"); err == nil {
		t.Fatal("aucune erreur sur une sauvegarde vide")
	}

	for _, table := range sync.ExtractedTables() {
		if got := rowCount(t, db, table); got != before[table] {
			t.Errorf("%s : %d lignes après l'échec, %d avant", table, got, before[table])
		}
	}
	if at, _, err := sync.LastImport(db); err != nil || at != firstAt {
		t.Errorf("last_import_at = %q après l'échec, attendu %q", at, firstAt)
	}
	// L'en-tête de l'import raté a disparu avec sa transaction : il n'a jamais
	// eu lieu du point de vue du fichier projet.
	if got := rowCount(t, db, "sync_import"); got != 1 {
		t.Errorf("sync_import : %d lignes, attendu 1 — un import raté a laissé son en-tête", got)
	}
}

// Les données saisies survivent à un réimport : c'est l'invariant du schéma, et
// la raison d'être de la séparation extrait_/saisi_.
func TestEnteredDataSurvivesAReimport(t *testing.T) {
	db := newProject(t)
	dir := saveDir(t, "elderland")
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("import initial : %v", err)
	}

	// Un réseau et une ligne saisis, rattachés à rien d'extrait.
	if _, err := db.SQL().Exec(
		`INSERT INTO saisi_network (id, name) VALUES (1, 'Métro')`); err != nil {
		t.Fatalf("saisie du réseau : %v", err)
	}
	if _, err := db.SQL().Exec(
		`INSERT INTO saisi_line (line_uuid, network_id, display_name) VALUES (?, 1, 'Ligne 1')`,
		"ligne-saisie"); err != nil {
		t.Fatalf("saisie de la ligne : %v", err)
	}

	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("réimport : %v", err)
	}

	var name string
	if err := db.SQL().QueryRow(
		`SELECT display_name FROM saisi_line WHERE line_uuid = ?`, "ligne-saisie").Scan(&name); err != nil {
		t.Fatalf("la ligne saisie a disparu : %v", err)
	}
	if name != "Ligne 1" {
		t.Errorf("nom saisi = %q, attendu %q", name, "Ligne 1")
	}
}

// meta porte la version du schéma : sans elle, une migration ne saurait pas de
// quelle version elle part (manque M-07).
func TestMetaCarriesTheSchemaVersion(t *testing.T) {
	db := newProject(t)
	if _, err := sync.Import(db, saveDir(t, "elderland"), "outil-9.9"); err != nil {
		t.Fatalf("Import : %v", err)
	}

	var version int
	var saveName, savePath string
	var mcVersion, dataVersion sql.NullString
	if err := db.SQL().QueryRow(
		`SELECT schema_version, save_name, save_path, minecraft_version, data_version
		 FROM meta WHERE id = 1`).
		Scan(&version, &saveName, &savePath, &mcVersion, &dataVersion); err != nil {
		t.Fatalf("lecture de meta : %v", err)
	}
	if version != store.SchemaVersion {
		t.Errorf("schema_version = %d, attendu %d", version, store.SchemaVersion)
	}
	// Le nom du dossier, pas le chemin : c'est ce que le joueur reconnaît, et il
	// ne change pas quand il déplace ses sauvegardes.
	if saveName != "elderland" {
		t.Errorf("save_name = %q, attendu %q", saveName, "elderland")
	}
	if savePath == "" {
		t.Error("save_path vide : le dernier chemin connu est perdu")
	}
	// Aucun extracteur ne les relève encore : nulles plutôt qu'inventées.
	if mcVersion.Valid || dataVersion.Valid {
		t.Errorf("minecraft_version=%v et data_version=%v renseignées alors que "+
			"rien ne les relève", mcVersion, dataVersion)
	}
}

// Un fichier projet jamais importé se distingue d'un import à zéro ligne : les
// confondre ferait passer un projet neuf pour une map sans réseau.
func TestLastImportOnAFreshProject(t *testing.T) {
	db := newProject(t)
	if _, _, err := sync.LastImport(db); !errors.Is(err, sync.ErrNoProject) {
		t.Fatalf("erreur %v, attendu ErrNoProject", err)
	}
}

// Les clés étrangères sont actives pendant la reconstruction : si elles ne
// l'étaient pas, une gare pourrait référencer un graphe absent et le fichier
// projet porterait une incohérence qu'aucune requête ne signalerait.
func TestForeignKeysHoldDuringRebuild(t *testing.T) {
	db := newProject(t)
	if _, err := sync.Import(db, saveDir(t, "midway"), "test"); err != nil {
		t.Fatalf("Import : %v", err)
	}
	rows, err := db.SQL().Query(`PRAGMA foreign_key_check`)
	if err != nil {
		t.Fatalf("foreign_key_check : %v", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var table, parent sql.NullString
		var rowid, fkid sql.NullInt64
		if err := rows.Scan(&table, &rowid, &parent, &fkid); err != nil {
			t.Fatalf("scan : %v", err)
		}
		t.Errorf("clé étrangère violée : %s ligne %d -> %s", table.String, rowid.Int64, parent.String)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("parcours : %v", err)
	}
}

// Un import sur une sauvegarde sans Navigator aboutit : c'est le cas courant.
func TestImportWithoutNavigator(t *testing.T) {
	src := saveDir(t, "elderland")
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "data"), 0o750); err != nil {
		t.Fatalf("mkdir : %v", err)
	}
	for _, rel := range []string{filepath.Join("data", reader.TrackFile), "level.dat"} {
		b, err := os.ReadFile(filepath.Join(src, rel))
		if err != nil {
			t.Fatalf("lecture de %s : %v", rel, err)
		}
		if err := os.WriteFile(filepath.Join(dir, rel), b, 0o600); err != nil {
			t.Fatalf("écriture de %s : %v", rel, err)
		}
	}

	db := newProject(t)
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("Import : %v", err)
	}
	if got := rowCount(t, db, "extrait_station"); got == 0 {
		t.Error("aucune gare importée")
	}
	if got := rowCount(t, db, "extrait_measured_time"); got != 0 {
		t.Errorf("%d temps mesurés sans les fichiers Navigator", got)
	}
}

// Un import réussi est clôturé : sans cela sa ligne resterait « running », et le
// statut ne distinguerait plus un import abouti d'un programme mort en route.
func TestASuccessfulImportIsClosed(t *testing.T) {
	db := newProject(t)
	res, err := sync.Import(db, saveDir(t, "elderland"), "test")
	if err != nil {
		t.Fatalf("Import : %v", err)
	}

	var status string
	var finished sql.NullString
	if err := db.SQL().QueryRow(
		`SELECT status, finished_at FROM sync_import WHERE id = ?`, res.ImportID,
	).Scan(&status, &finished); err != nil {
		t.Fatalf("lecture de l'en-tête : %v", err)
	}
	if status != "ok" {
		t.Errorf("status = %q, attendu \"ok\"", status)
	}
	if !finished.Valid {
		t.Error("finished_at est NULL sur un import abouti")
	}
}

// Le nombre de voitures vient de la rame relevée et non d'un défaut : un zéro
// partout passerait les comptages de lignes sans que rien ne le signale.
func TestCarriageCountMatchesTheCarriageRows(t *testing.T) {
	db := newProject(t)
	if _, err := sync.Import(db, saveDir(t, "elderland"), "test"); err != nil {
		t.Fatalf("Import : %v", err)
	}

	var declared, actual int
	if err := db.SQL().QueryRow(`SELECT sum(carriage_count) FROM extrait_train`).Scan(&declared); err != nil {
		t.Fatalf("somme des carriage_count : %v", err)
	}
	if err := db.SQL().QueryRow(`SELECT count(*) FROM extrait_carriage`).Scan(&actual); err != nil {
		t.Fatalf("comptage des voitures : %v", err)
	}
	if declared == 0 {
		t.Fatal("carriage_count vaut zéro sur toutes les rames")
	}
	if declared != actual {
		t.Errorf("carriage_count totalise %d, pour %d voitures écrites", declared, actual)
	}
}

// Un monde construit à la main éprouve un cas qu'aucune des deux maps ne porte :
// un arrêt dont la gare est introuvable, que le schéma veut conserver plutôt que
// perdre.
func TestLineStopsAreWritten(t *testing.T) {
	db := newProject(t)
	dwell := int64(60)
	w := &model.World{
		Lines: []model.Line{{
			UUID:   "ligne-1",
			Origin: model.OriginNavigator,
			Status: model.StatusActive,
			Stops: []model.LineStop{
				{Seq: 0, Destination: "Gare du Nord", DwellTicks: &dwell, ScheduleIndex: 0},
				{Seq: 1, Destination: "Terminus", IsWaypoint: true, ScheduleIndex: 3},
			},
		}},
	}

	tx, err := db.SQL().Begin()
	if err != nil {
		t.Fatalf("Begin : %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := sync.RebuildExtracted(tx, w); err != nil {
		t.Fatalf("RebuildExtracted : %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit : %v", err)
	}

	var seq, index, waypoint int
	var station sql.NullString
	var wayDwell sql.NullInt64
	if err := db.SQL().QueryRow(
		`SELECT seq, schedule_index, is_waypoint, station_uuid, dwell_ticks
		   FROM extrait_line_stop WHERE line_uuid = ? ORDER BY seq DESC LIMIT 1`, "ligne-1",
	).Scan(&seq, &index, &waypoint, &station, &wayDwell); err != nil {
		t.Fatalf("lecture de l'arrêt : %v", err)
	}
	if seq != 1 || index != 3 {
		t.Errorf("seq = %d et schedule_index = %d, attendu 1 et 3", seq, index)
	}
	if waypoint != 1 {
		t.Error("is_waypoint n'est pas repris du modèle")
	}
	if station.Valid {
		t.Errorf("station_uuid = %q, attendu NULL pour une gare introuvable", station.String)
	}
	if wayDwell.Valid {
		t.Errorf("dwell_ticks = %d sur un point de passage, attendu NULL", wayDwell.Int64)
	}
	if got := rowCount(t, db, "extrait_line_stop"); got != 2 {
		t.Errorf("%d arrêts écrits, attendu 2", got)
	}
}

// Le nom saisi reste rattaché quand la ligne est renommée dans la map : le
// rattachement passe par l'UUID et non par le nom, et vue_line fait primer la
// saisie. C'est ce qui permet de renommer une ligne en jeu sans perdre son nom
// d'affichage.
func TestAnEnteredNameSurvivesARenameInTheSave(t *testing.T) {
	db := newProject(t)
	dir := saveDir(t, "midway")
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("import initial : %v", err)
	}
	var uuid, raw string
	if err := db.SQL().QueryRow(
		`SELECT uuid, raw_name FROM extrait_line WHERE raw_name IS NOT NULL ORDER BY uuid LIMIT 1`,
	).Scan(&uuid, &raw); err != nil {
		t.Fatalf("lecture d'une ligne : %v", err)
	}
	if _, err := db.SQL().Exec(
		`INSERT INTO saisi_line (line_uuid, display_name) VALUES (?, 'Mon nom')`, uuid,
	); err != nil {
		t.Fatalf("saisie : %v", err)
	}
	// La map est en lecture seule : on simule le renommage côté jeu en altérant
	// le nom relevé, que le réimport corrigera.
	if _, err := db.SQL().Exec(
		`UPDATE extrait_line SET raw_name = 'Ancien nom' WHERE uuid = ?`, uuid); err != nil {
		t.Fatalf("renommage : %v", err)
	}

	res, err := sync.Import(db, dir, "test")
	if err != nil {
		t.Fatalf("réimport : %v", err)
	}

	var shown string
	if err := db.SQL().QueryRow(
		`SELECT name FROM vue_line WHERE uuid = ?`, uuid).Scan(&shown); err != nil {
		t.Fatalf("lecture de vue_line : %v", err)
	}
	if shown != "Mon nom" {
		t.Errorf("vue_line.name = %q, attendu \"Mon nom\" — la saisie ne prime plus", shown)
	}
	// La ligne n'est ni ajoutée ni retirée : elle est modifiée, et c'est ce qui
	// garde le rattachement.
	var change string
	if err := db.SQL().QueryRow(
		`SELECT change_type FROM sync_change WHERE import_id = ? AND entity_uuid = ?`,
		res.ImportID, uuid).Scan(&change); err != nil {
		t.Fatalf("lecture du changement : %v", err)
	}
	if change != "modified" {
		t.Errorf("change_type = %q, attendu \"modified\"", change)
	}
	if got := rowCount(t, db, "sync_conflict"); got != 0 {
		t.Errorf("%d conflits sur une ligne simplement renommée", got)
	}
}
