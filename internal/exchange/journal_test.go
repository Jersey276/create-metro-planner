package exchange_test

import (
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/exchange"
)

// Un réimport réussi laisse sa trace, et elle porte la version du format : c'est
// elle qui dira plus tard avec quelle version un fichier a été relu.
func TestASuccessfulImportIsJournalled(t *testing.T) {
	db := newProject(t)
	f := &exchange.File{
		FormatVersion: exchange.FormatVersion,
		Networks:      []exchange.Network{{Name: "Métro"}},
	}
	if err := exchange.Apply(db.SQL(), f, "mon-export.yaml", "test"); err != nil {
		t.Fatalf("Apply : %v", err)
	}

	var direction, status, path string
	var version int
	if err := db.SQL().QueryRow(
		`SELECT direction, status, coalesce(file_path, ''), format_version FROM sync_export`,
	).Scan(&direction, &status, &path, &version); err != nil {
		t.Fatalf("lecture du journal : %v", err)
	}
	if direction != "import" || status != "ok" {
		t.Errorf("journal (%q, %q), attendu (\"import\", \"ok\")", direction, status)
	}
	if path != "mon-export.yaml" {
		t.Errorf("file_path = %q", path)
	}
	if version != exchange.FormatVersion {
		t.Errorf("format_version = %d, attendu %d", version, exchange.FormatVersion)
	}
}

// Un réimport refusé ne laisse AUCUNE trace d'un import réussi : la transaction
// annulée emporte la journalisation avec elle.
func TestARejectedImportLeavesNoSuccessTrace(t *testing.T) {
	db := newProject(t)
	bad := &exchange.File{
		FormatVersion: exchange.FormatVersion,
		Stations:      []exchange.Station{{UUID: "g", Type: "inexistant"}},
	}
	if err := exchange.Apply(db.SQL(), bad, "mauvais.yaml", "test"); err == nil {
		t.Fatal("fichier invalide appliqué")
	}

	if got := rowCount(t, db, "sync_export"); got != 0 {
		t.Errorf("%d traces pour un réimport refusé, attendu 0", got)
	}
}

// Le refus se journalise explicitement, avec l'emplacement de chaque anomalie :
// c'est ce que l'interface affichera au joueur.
func TestARejectionIsJournalledWithItsIssues(t *testing.T) {
	db := newProject(t)
	bad := &exchange.File{
		FormatVersion: exchange.FormatVersion,
		Stations:      []exchange.Station{{UUID: "g", Type: "inexistant"}},
	}
	issues := exchange.Validate(bad)
	if len(issues) == 0 {
		t.Fatal("aucune anomalie relevée sur un type inconnu")
	}

	if err := exchange.LogRejection(db.SQL(), "mauvais.yaml", "test", "type inconnu", issues); err != nil {
		t.Fatalf("LogRejection : %v", err)
	}

	var status, message string
	if err := db.SQL().QueryRow(
		`SELECT status, coalesce(message, '') FROM sync_export`).Scan(&status, &message); err != nil {
		t.Fatalf("lecture du journal : %v", err)
	}
	if status != "failed" {
		t.Errorf("status = %q, attendu \"failed\"", status)
	}
	if message == "" {
		t.Error("le refus est journalisé sans raison")
	}
	if got := rowCount(t, db, "sync_export_issue"); got != len(issues) {
		t.Errorf("%d anomalies journalisées, %d relevées", got, len(issues))
	}
	var location string
	if err := db.SQL().QueryRow(
		`SELECT coalesce(location, '') FROM sync_export_issue LIMIT 1`).Scan(&location); err != nil {
		t.Fatalf("lecture d'une anomalie : %v", err)
	}
	if location == "" {
		t.Error("une anomalie journalisée sans emplacement dans le fichier")
	}
}

// Un export se journalise après écriture du fichier.
func TestAnExportIsJournalled(t *testing.T) {
	db := newProject(t)
	if err := exchange.LogExport(db.SQL(), "export.yaml", "test"); err != nil {
		t.Fatalf("LogExport : %v", err)
	}

	var direction, status string
	if err := db.SQL().QueryRow(
		`SELECT direction, status FROM sync_export`).Scan(&direction, &status); err != nil {
		t.Fatalf("lecture du journal : %v", err)
	}
	if direction != "export" || status != "ok" {
		t.Errorf("journal (%q, %q), attendu (\"export\", \"ok\")", direction, status)
	}
}
