package store

import (
	"database/sql"
	"errors"
	"fmt"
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

// setVersion forces the user_version of the project file at path.
func setVersion(t *testing.T, path string, v int) {
	t.Helper()
	db, err := Create(path)
	if err != nil {
		t.Fatalf("Create : %v", err)
	}
	if _, err := db.SQL().Exec(fmt.Sprintf("PRAGMA user_version = %d", v)); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
}

func TestOpenRefusesAnOlderSchema(t *testing.T) {
	path := newFile(t)
	setVersion(t, path, SchemaVersion-1)
	if _, err := Open(path); !errors.Is(err, ErrOutdatedSchema) {
		t.Errorf("schéma %d : err = %v, attendu ErrOutdatedSchema", SchemaVersion-1, err)
	}
}

// Un fichier construit avant que la version soit écrite dans l'en-tête porte
// 0 : sans ce refus, il s'ouvrirait puis chaque import échouerait sur une table absente.
func TestOpenRefusesAProjectWithoutVersion(t *testing.T) {
	path := newFile(t)
	setVersion(t, path, 0)
	if _, err := Open(path); !errors.Is(err, ErrOutdatedSchema) {
		t.Errorf("version 0 : err = %v, attendu ErrOutdatedSchema", err)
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
