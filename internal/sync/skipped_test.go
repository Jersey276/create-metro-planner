package sync_test

import (
	"os"
	"path/filepath"
	"testing"

	sync "github.com/Jersey276/create-metro-planner/internal/sync"
)

// copyFullSave copies a save so a test can take a file away from it.
func copyFullSave(t *testing.T, name string) string {
	t.Helper()
	src := saveDir(t, name)
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "data"), 0o750); err != nil {
		t.Fatalf("mkdir : %v", err)
	}
	entries, err := os.ReadDir(filepath.Join(src, "data"))
	if err != nil {
		t.Fatalf("lecture de data : %v", err)
	}
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(src, "data", e.Name()))
		if err != nil {
			t.Fatalf("lecture de %s : %v", e.Name(), err)
		}
		if err := os.WriteFile(filepath.Join(dir, "data", e.Name()), b, 0o600); err != nil {
			t.Fatalf("écriture de %s : %v", e.Name(), err)
		}
	}
	if b, err := os.ReadFile(filepath.Join(src, "level.dat")); err == nil {
		if err := os.WriteFile(filepath.Join(dir, "level.dat"), b, 0o600); err != nil {
			t.Fatalf("écriture de level.dat : %v", err)
		}
	}
	return dir
}

// navigatorFiles names the two files whose absence skips the extractor.
var navigatorFiles = []string{
	"createrailwaysnavigator_global_settings.nbt",
	"createrailwaysnavigator_train_data.nbt",
}

// L'arbitrage du 23/12/2026 : un extracteur qui n'a pas tourné laisse ses tables
// en place. Un fichier déplacé ne doit pas effacer du fichier projet des lignes
// qui existent toujours en jeu.
func TestASkippedExtractorKeepsItsTables(t *testing.T) {
	dir := copyFullSave(t, "midway")
	db := newProject(t)
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("import initial : %v", err)
	}

	owned := []string{
		"extrait_line", "extrait_station_group", "extrait_station_group_member",
		"extrait_measured_time", "extrait_train_service",
	}
	before := map[string]int{}
	for _, table := range owned {
		before[table] = rowCount(t, db, table)
	}
	if before["extrait_line"] == 0 {
		t.Fatal("aucune ligne au premier import : le cas n'est pas éprouvable")
	}

	// Le mod est retiré, ou ses fichiers déplacés.
	for _, f := range navigatorFiles {
		if err := os.Remove(filepath.Join(dir, "data", f)); err != nil {
			t.Fatalf("retrait de %s : %v", f, err)
		}
	}

	res, err := sync.Import(db, dir, "test")
	if err != nil {
		t.Fatalf("réimport sans Navigator : %v", err)
	}

	for _, table := range owned {
		if got := rowCount(t, db, table); got != before[table] {
			t.Errorf("%s : %d lignes après le réimport, %d avant — les données d'un extracteur sauté ont été effacées",
				table, got, before[table])
		}
	}
	// Rien ne doit être signalé, ni supprimé ni modifié : les lignes se relisent
	// dans les horaires, mais leur nom, leur couleur et les lignes historiques ne
	// viennent que de Navigator, et doivent être reportés.
	var changes int
	if err := db.SQL().QueryRow(
		`SELECT count(*) FROM sync_change WHERE import_id = ?`,
		res.ImportID).Scan(&changes); err != nil {
		t.Fatalf("comptage : %v", err)
	}
	if changes != 0 {
		t.Errorf("%d changements signalés alors que seul l'extracteur a manqué", changes)
	}
	if got := rowCount(t, db, "sync_conflict"); got != 0 {
		t.Errorf("%d conflits levés par un extracteur sauté", got)
	}
}

// Les tables que l'extracteur sauté ne possède PAS restent reconstruites : la
// préservation est ciblée, elle ne gèle pas tout l'import.
func TestASkippedExtractorDoesNotFreezeTheOtherTables(t *testing.T) {
	dir := copyFullSave(t, "midway")
	db := newProject(t)
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("import initial : %v", err)
	}
	// Une gare que la sauvegarde ne contient pas : elle doit disparaître, sa
	// table appartenant à l'extracteur de voies, qui tourne toujours.
	if _, err := db.SQL().Exec(
		`INSERT INTO extrait_station (uuid, name, block_x, block_y, block_z, dimension_idx)
		 VALUES ('fantome', 'Gare fantôme', 0, 64, 0, 0)`); err != nil {
		t.Fatalf("insertion : %v", err)
	}
	for _, f := range navigatorFiles {
		if err := os.Remove(filepath.Join(dir, "data", f)); err != nil {
			t.Fatalf("retrait de %s : %v", f, err)
		}
	}

	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("réimport : %v", err)
	}

	var n int
	if err := db.SQL().QueryRow(
		`SELECT count(*) FROM extrait_station WHERE uuid = 'fantome'`).Scan(&n); err != nil {
		t.Fatalf("comptage : %v", err)
	}
	if n != 0 {
		t.Error("la gare fantôme a survécu : la préservation gèle des tables qu'elle ne devrait pas")
	}
}

// Sans extracteur sauté, rien n'est préservé : le cas courant reste un réimport
// complet, et la préservation ne doit pas s'y glisser.
func TestNothingIsPreservedWhenEveryExtractorRuns(t *testing.T) {
	dir := copyFullSave(t, "midway")
	db := newProject(t)
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("import initial : %v", err)
	}
	if _, err := db.SQL().Exec(
		`INSERT INTO extrait_line (uuid, origin, status) VALUES ('fantome', 'navigator', 'active')`,
	); err != nil {
		t.Fatalf("insertion : %v", err)
	}

	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("réimport : %v", err)
	}

	var n int
	if err := db.SQL().QueryRow(
		`SELECT count(*) FROM extrait_line WHERE uuid = 'fantome'`).Scan(&n); err != nil {
		t.Fatalf("comptage : %v", err)
	}
	if n != 0 {
		t.Error("une ligne absente de la sauvegarde a survécu à un import complet")
	}
}

// Un temps mesuré dont le train a disparu de la sauvegarde ne revient pas, même
// si Navigator est sauté : ce train-là a bien été retiré, par un extracteur qui,
// lui, a tourné. Sans ce filtre la restauration violerait la clé étrangère.
func TestPreservedRowsDoNotOutliveTheirTrain(t *testing.T) {
	dir := copyFullSave(t, "midway")
	db := newProject(t)
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("import initial : %v", err)
	}

	// Une rame absente de la sauvegarde, portant un temps mesuré et un service :
	// l'extracteur de trains la retirera, ses mesures doivent suivre.
	if _, err := db.SQL().Exec(
		`INSERT INTO extrait_train (uuid) VALUES ('rame-morte')`); err != nil {
		t.Fatalf("rame : %v", err)
	}
	if _, err := db.SQL().Exec(
		`INSERT INTO extrait_measured_time (train_uuid, schedule_index, station_name)
		 VALUES ('rame-morte', 0, 'Gare A')`); err != nil {
		t.Fatalf("temps mesuré : %v", err)
	}
	if _, err := db.SQL().Exec(
		`INSERT INTO extrait_train_service (train_uuid, total_duration) VALUES ('rame-morte', 1200)`,
	); err != nil {
		t.Fatalf("service : %v", err)
	}
	vivants := rowCount(t, db, "extrait_measured_time")

	for _, f := range navigatorFiles {
		if err := os.Remove(filepath.Join(dir, "data", f)); err != nil {
			t.Fatalf("retrait de %s : %v", f, err)
		}
	}

	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("réimport sans Navigator : %v", err)
	}

	var orphelins int
	if err := db.SQL().QueryRow(
		`SELECT count(*) FROM extrait_measured_time WHERE train_uuid = 'rame-morte'`).Scan(&orphelins); err != nil {
		t.Fatalf("comptage : %v", err)
	}
	if orphelins != 0 {
		t.Errorf("%d temps mesurés restaurés sur une rame disparue", orphelins)
	}
	var service int
	if err := db.SQL().QueryRow(
		`SELECT count(*) FROM extrait_train_service WHERE train_uuid = 'rame-morte'`).Scan(&service); err != nil {
		t.Fatalf("comptage : %v", err)
	}
	if service != 0 {
		t.Errorf("%d services restaurés sur une rame disparue", service)
	}
	// Les mesures des rames toujours là, elles, sont bien revenues.
	if got := rowCount(t, db, "extrait_measured_time"); got != vivants-1 {
		t.Errorf("%d temps mesurés après le réimport, attendu %d", got, vivants-1)
	}
}
