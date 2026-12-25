package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestFolderCreatesThenReopensAProject(t *testing.T) {
	f := Folder{Dir: filepath.Join(t.TempDir(), "metro-planner")}

	list, err := f.List()
	if err != nil || len(list) != 0 {
		t.Fatalf("dossier absent : List = %v, %v ; attendu vide, sans erreur", list, err)
	}

	db, created, err := f.OpenOrCreate("Midway")
	if err != nil || !created {
		t.Fatalf("OpenOrCreate : created = %v, err = %v", created, err)
	}
	_ = db.Close()

	db, created, err = f.OpenOrCreate("Midway")
	if err != nil || created {
		t.Fatalf("réouverture : created = %v, err = %v ; attendu un fichier existant", created, err)
	}
	_ = db.Close()

	// Un fichier étranger au dossier ne doit pas passer pour un projet.
	if err := os.WriteFile(filepath.Join(f.Dir, "notes.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	list, err = f.List()
	if err != nil {
		t.Fatalf("List : %v", err)
	}
	if len(list) != 1 || list[0].Name != "Midway" {
		t.Errorf("List = %+v, attendu le seul projet Midway", list)
	}
}

func TestFolderRefusesANameLeavingTheFolder(t *testing.T) {
	f := Folder{Dir: t.TempDir()}
	for _, name := range []string{"", ".", "..", "../ailleurs", `a\b`, "a/b"} {
		if _, err := f.Path(name); !errors.Is(err, ErrBadProjectName) {
			t.Errorf("Path(%q) : err = %v, attendu ErrBadProjectName", name, err)
		}
	}
}
