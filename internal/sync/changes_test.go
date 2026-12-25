package sync_test

import (
	"database/sql"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/store"
	sync "github.com/Jersey276/create-metro-planner/internal/sync"
)

// changeRows reads the report of one import, in a stable order.
func changeRows(t *testing.T, db *store.DB, importID int64) []string {
	t.Helper()
	rows, err := db.SQL().Query(
		`SELECT entity_type, change_type, entity_uuid, coalesce(field, '')
		   FROM sync_change WHERE import_id = ?
		  ORDER BY entity_type, change_type, entity_uuid, field`, importID)
	if err != nil {
		t.Fatalf("lecture du rapport : %v", err)
	}
	defer func() { _ = rows.Close() }()

	var out []string
	for rows.Next() {
		var kind, change, uuid, field string
		if err := rows.Scan(&kind, &change, &uuid, &field); err != nil {
			t.Fatalf("scan : %v", err)
		}
		out = append(out, kind+"/"+change+"/"+uuid+"/"+field)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("parcours : %v", err)
	}
	return out
}

// Le premier import déclare tout en ajout : il n'a rien à quoi se comparer.
func TestTheFirstImportReportsEverythingAsAdded(t *testing.T) {
	db := newProject(t)
	res, err := sync.Import(db, saveDir(t, "elderland"), "test")
	if err != nil {
		t.Fatalf("Import : %v", err)
	}

	report := changeRows(t, db, res.ImportID)
	if len(report) == 0 {
		t.Fatal("rapport vide sur le premier import")
	}
	var others int
	if err := db.SQL().QueryRow(
		`SELECT count(*) FROM sync_change WHERE import_id = ? AND change_type <> 'added'`,
		res.ImportID).Scan(&others); err != nil {
		t.Fatalf("comptage : %v", err)
	}
	if others != 0 {
		t.Errorf("%d changements autres qu'un ajout sur le premier import : %v", others, report)
	}

	var stations int
	if err := db.SQL().QueryRow(
		`SELECT count(*) FROM sync_change WHERE import_id = ? AND entity_type = 'station'`,
		res.ImportID).Scan(&stations); err != nil {
		t.Fatalf("comptage : %v", err)
	}
	if want := rowCount(t, db, "extrait_station"); stations != want {
		t.Errorf("%d gares au rapport, %d en base", stations, want)
	}
}

// Le test décisif de ce rapport : relever l'état en base et lire le monde
// extrait doivent décrire la MÊME chose. Si les deux divergent — une colonne
// oubliée, un format de nombre différent — un réimport inchangé signalerait des
// modifications fantômes, et le rapport deviendrait inexploitable.
func TestAnUnchangedReimportReportsNothing(t *testing.T) {
	db := newProject(t)
	dir := saveDir(t, "elderland")
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("import initial : %v", err)
	}
	res, err := sync.Import(db, dir, "test")
	if err != nil {
		t.Fatalf("réimport : %v", err)
	}

	if report := changeRows(t, db, res.ImportID); len(report) != 0 {
		t.Errorf("%d changements sur un réimport identique : %v", len(report), report)
	}
}

// Une gare renommée est un changement de champ, pas un ajout suivi d'un retrait :
// c'est la distinction qui permet de garder la saisie rattachée.
func TestARenamedStationIsReportedAsModified(t *testing.T) {
	db := newProject(t)
	dir := saveDir(t, "elderland")
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("import initial : %v", err)
	}

	var uuid, name string
	if err := db.SQL().QueryRow(
		`SELECT uuid, name FROM extrait_station ORDER BY uuid LIMIT 1`).Scan(&uuid, &name); err != nil {
		t.Fatalf("lecture d'une gare : %v", err)
	}
	// On renomme en base et non dans la sauvegarde : la map est en lecture seule,
	// et c'est l'ancien état que le rapport compare.
	if _, err := db.SQL().Exec(
		`UPDATE extrait_station SET name = ? WHERE uuid = ?`, name+" (ancien)", uuid); err != nil {
		t.Fatalf("renommage : %v", err)
	}

	res, err := sync.Import(db, dir, "test")
	if err != nil {
		t.Fatalf("réimport : %v", err)
	}

	var field, old, now sql.NullString
	var change string
	if err := db.SQL().QueryRow(
		`SELECT change_type, field, old_value, new_value FROM sync_change
		  WHERE import_id = ? AND entity_uuid = ?`, res.ImportID, uuid,
	).Scan(&change, &field, &old, &now); err != nil {
		t.Fatalf("lecture du changement : %v", err)
	}
	if change != "modified" || field.String != "name" {
		t.Errorf("change_type = %q et field = %q, attendu \"modified\" et \"name\"", change, field.String)
	}
	if old.String != name+" (ancien)" || now.String != name {
		t.Errorf("old_value = %q et new_value = %q, attendu %q et %q",
			old.String, now.String, name+" (ancien)", name)
	}
}

// Une gare détruite est signalée retirée, sans ligne de champ.
func TestARemovedStationIsReported(t *testing.T) {
	db := newProject(t)
	dir := saveDir(t, "elderland")
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("import initial : %v", err)
	}
	// Une gare que la sauvegarde ne contient pas : elle disparaîtra au réimport.
	if _, err := db.SQL().Exec(
		`INSERT INTO extrait_station (uuid, name, block_x, block_y, block_z, dimension_idx)
		 VALUES ('fantome', 'Gare fantôme', 0, 64, 0, 0)`); err != nil {
		t.Fatalf("insertion : %v", err)
	}

	res, err := sync.Import(db, dir, "test")
	if err != nil {
		t.Fatalf("réimport : %v", err)
	}

	var change string
	var field, old sql.NullString
	if err := db.SQL().QueryRow(
		`SELECT change_type, field, old_value FROM sync_change WHERE import_id = ? AND entity_uuid = 'fantome'`,
		res.ImportID).Scan(&change, &field, &old); err != nil {
		t.Fatalf("lecture du changement : %v", err)
	}
	if change != "removed" {
		t.Errorf("change_type = %q, attendu \"removed\"", change)
	}
	if field.Valid {
		t.Errorf("field = %q sur un retrait, attendu NULL", field.String)
	}
	// La gare n'est plus en base : son nom ne survit que dans le rapport.
	if old.String != "Gare fantôme" {
		t.Errorf("old_value = %q, attendu le nom de la gare retirée", old.String)
	}
}

// Deux champs modifiés sur une même entité : le rapport les sépare, et le tri
// par champ les rend reproductibles d'un import à l'autre.
func TestSeveralFieldsOfOneEntityAreReportedSeparately(t *testing.T) {
	db := newProject(t)
	dir := saveDir(t, "elderland")
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("import initial : %v", err)
	}
	var uuid string
	if err := db.SQL().QueryRow(`SELECT uuid FROM extrait_station ORDER BY uuid LIMIT 1`).Scan(&uuid); err != nil {
		t.Fatalf("lecture d'une gare : %v", err)
	}
	if _, err := db.SQL().Exec(
		`UPDATE extrait_station SET name = 'Autre nom', block_x = block_x + 100 WHERE uuid = ?`, uuid,
	); err != nil {
		t.Fatalf("modification : %v", err)
	}

	res, err := sync.Import(db, dir, "test")
	if err != nil {
		t.Fatalf("réimport : %v", err)
	}

	rows, err := db.SQL().Query(
		`SELECT field FROM sync_change WHERE import_id = ? AND entity_uuid = ? ORDER BY id`,
		res.ImportID, uuid)
	if err != nil {
		t.Fatalf("lecture du rapport : %v", err)
	}
	defer func() { _ = rows.Close() }()

	var fields []string
	for rows.Next() {
		var f string
		if err := rows.Scan(&f); err != nil {
			t.Fatalf("scan : %v", err)
		}
		fields = append(fields, f)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("parcours : %v", err)
	}

	// L'ordre d'insertion est celui du tri : block_x avant name.
	want := []string{"block_x", "name"}
	if len(fields) != len(want) {
		t.Fatalf("champs signalés = %v, attendu %v", fields, want)
	}
	for i, f := range want {
		if fields[i] != f {
			t.Errorf("champ %d = %q, attendu %q (le rapport n'est pas trié)", i, fields[i], f)
		}
	}
}
