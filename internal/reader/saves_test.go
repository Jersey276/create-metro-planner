package reader_test

import (
	"path/filepath"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/reader"
)

// testdata/ tient lieu de dossier saves : deux sauvegardes et un README, qui
// ne doit pas en être une.
func TestFindSavesKeepsOnlyFoldersWithLevelDat(t *testing.T) {
	saveDir(t, "elderland")
	got, err := reader.FindSaves(filepath.Join("..", "..", "testdata"))
	if err != nil {
		t.Fatalf("FindSaves : %v", err)
	}
	var names []string
	for _, s := range got {
		names = append(names, filepath.Base(s))
	}
	if len(names) != 2 || names[0] != "elderland" || names[1] != "midway" {
		t.Errorf("sauvegardes = %v, attendu [elderland midway]", names)
	}
}

func TestFindSavesOnAMissingFolderIsEmpty(t *testing.T) {
	got, err := reader.FindSaves(filepath.Join(t.TempDir(), "absent"))
	if err != nil || len(got) != 0 {
		t.Errorf("FindSaves = %v, %v ; attendu vide, sans erreur", got, err)
	}
}

func TestAFolderWithoutLevelDatIsNotASave(t *testing.T) {
	if reader.IsSave(t.TempDir()) {
		t.Error("un dossier vide est pris pour une sauvegarde")
	}
}
