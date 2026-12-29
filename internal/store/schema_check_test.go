package store

import (
	"database/sql"
	"errors"
	"testing"
)

func TestOpenAcceptsAProjectOfThisSchema(t *testing.T) {
	path := newFile(t)
	db, err := Create(path)
	if err != nil {
		t.Fatalf("Create : %v", err)
	}
	_ = db.Close()
	db, err = Open(path)
	if err != nil {
		t.Fatalf("Open d'un projet jamais importé : %v", err)
	}
	_ = db.Close()
}

// Un fichier du lot 1 s'ouvrait sans erreur, puis chaque import échouait sur
// une table absente : il doit être refusé dès l'ouverture.
func TestOpenRefusesAnOlderSchema(t *testing.T) {
	path := newFile(t)
	db, err := Create(path)
	if err != nil {
		t.Fatalf("Create : %v", err)
	}
	if _, err := db.SQL().Exec(`INSERT INTO meta (id, schema_version, tool_version, save_name, created_at)
		VALUES (1, 1, 'ancien', 'Midway', '2026-12-20T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	if _, err := Open(path); !errors.Is(err, ErrOutdatedSchema) {
		t.Errorf("schéma 1 : err = %v, attendu ErrOutdatedSchema", err)
	}
}

func TestOpenRefusesANeverImportedFileMissingATable(t *testing.T) {
	path := newFile(t)
	db, err := Create(path)
	if err != nil {
		t.Fatalf("Create : %v", err)
	}
	if _, err := db.SQL().Exec(`DROP TABLE extrait_train_line`); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	if _, err := Open(path); !errors.Is(err, ErrOutdatedSchema) {
		t.Errorf("table absente : err = %v, attendu ErrOutdatedSchema", err)
	}
}

func TestOpenRefusesAFileThatIsNotAProject(t *testing.T) {
	path := newFile(t)
	s, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Exec(`CREATE TABLE autre (x INTEGER)`); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	if _, err := Open(path); !errors.Is(err, ErrNotAProject) {
		t.Errorf("err = %v, attendu ErrNotAProject", err)
	}
}
