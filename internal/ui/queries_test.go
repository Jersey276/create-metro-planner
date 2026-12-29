package ui

import (
	"path/filepath"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/store"
)

// Une ligne retirée garde son nom saisi : c'est celui que le joueur reconnaît,
// et celui qu'elle avait dans le rapport tant qu'elle était sur la map.
func TestARemovedLineKeepsItsEnteredName(t *testing.T) {
	db, err := store.Create(filepath.Join(t.TempDir(), "p.db"))
	if err != nil {
		t.Fatalf("Create : %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	for _, stmt := range []string{
		`INSERT INTO sync_import (id, started_at, status) VALUES (1, '2026-12-25T10:00:00Z', 'ok')`,
		`INSERT INTO saisi_line (line_uuid, display_name) VALUES ('l1', 'Ligne Bleue')`,
		`INSERT INTO sync_change (import_id, entity_type, entity_uuid, change_type, old_value)
		 VALUES (1, 'line', 'l1', 'removed', 'L1')`,
		`INSERT INTO sync_conflict (import_id, entity_type, entity_uuid, reason, resolution)
		 VALUES (1, 'line', 'l1', 'line_removed', 'pending')`,
	} {
		if _, err := db.SQL().Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	r, err := readReport(db.SQL(), 0)
	if err != nil {
		t.Fatalf("readReport : %v", err)
	}
	if len(r.Changes) != 1 || r.Changes[0].Name != "Ligne Bleue" {
		t.Errorf("changements = %+v, attendu Ligne Bleue", r.Changes)
	}
	if len(r.Conflicts) != 1 || r.Conflicts[0].Name != "Ligne Bleue" {
		t.Errorf("conflits = %+v, attendu Ligne Bleue", r.Conflicts)
	}
}
