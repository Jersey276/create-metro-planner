package reader_test

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/reader"
)

func saveDir(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join("..", "..", "testdata", name)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		t.Skip("extrait testdata/ absent : voir testdata/README.md")
	}
	return dir
}

// Le décodage est partagé, pas refait : c'est tout l'intérêt de le porter sur
// Save. Deux appels doivent rendre le MÊME compound, et non deux copies égales —
// seule l'identité prouve qu'un seul décodage a eu lieu.
func TestTracksDecodesOnce(t *testing.T) {
	s := &reader.Save{Path: saveDir(t, "elderland")}

	first, err := s.Tracks()
	if err != nil {
		t.Fatalf("Tracks : %v", err)
	}
	if len(first) == 0 {
		t.Fatal("compound vide : le test ne vérifie rien")
	}

	second, err := s.Tracks()
	if err != nil {
		t.Fatalf("Tracks, deuxième appel : %v", err)
	}
	if len(first) != len(second) {
		t.Fatalf("%d clés puis %d : le compound a changé", len(first), len(second))
	}
	// L'identité de la map se teste en écrivant dans l'une et en lisant l'autre.
	// Le test est le seul à le faire : les extracteurs ne modifient jamais ce
	// compound, et c'est précisément ce que le partage leur demande.
	const probe = "__sonde_du_test__"
	first[probe] = int32(1)
	defer delete(first, probe)
	if _, shared := second[probe]; !shared {
		t.Error("deux décodages distincts : Tracks ne partage pas son résultat")
	}
}

// Une erreur de lecture est mémoïsée elle aussi, sinon chaque extracteur
// retenterait d'ouvrir un fichier qu'on sait absent.
//
// Le fichier est créé ENTRE les deux appels : si la lecture était retentée, le
// second appel réussirait. Comparer les messages ne suffisait pas — ils restent
// identiques quand la tentative est refaite à l'identique.
func TestTracksRemembersFailure(t *testing.T) {
	dir := t.TempDir()
	s := &reader.Save{Path: dir}

	_, first := s.Tracks()
	if first == nil {
		t.Fatal("aucune erreur sur une sauvegarde sans create_tracks.dat")
	}

	if err := os.MkdirAll(filepath.Join(dir, "data"), 0o750); err != nil {
		t.Fatalf("mkdir : %v", err)
	}
	src, err := os.ReadFile(filepath.Join(saveDir(t, "elderland"), "data", reader.TrackFile))
	if err != nil {
		t.Fatalf("lecture du modèle : %v", err)
	}
	if err := os.WriteFile(s.DataFile(reader.TrackFile), src, 0o600); err != nil {
		t.Fatalf("écriture : %v", err)
	}

	root, second := s.Tracks()
	if second == nil {
		t.Fatalf("la lecture est retentée : %d clés rendues après un premier échec", len(root))
	}
}

// Le zéro de Save est utilisable : l'orchestrateur n'a qu'un chemin à fournir.
func TestZeroSaveNeedsOnlyAPath(t *testing.T) {
	s := reader.Save{Path: saveDir(t, "elderland")}
	if _, err := s.Tracks(); err != nil {
		t.Fatalf("Tracks sur un Save monté à la main : %v", err)
	}
	if got := s.DataFile(reader.TrackFile); filepath.Base(got) != reader.TrackFile {
		t.Errorf("DataFile(%q) = %q", reader.TrackFile, got)
	}
}

// Un import lance les extracteurs à la suite sur le même Save : si le partage
// n'était pas sûr en concurrence, c'est ici que cela se verrait.
func TestTracksIsSafeUnderConcurrency(t *testing.T) {
	s := &reader.Save{Path: saveDir(t, "elderland")}
	var wg sync.WaitGroup
	results := make([]int, 8)
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			root, err := s.Tracks()
			if err != nil {
				t.Errorf("Tracks : %v", err)
				return
			}
			results[i] = len(root)
		}()
	}
	wg.Wait()
	for i, n := range results {
		if n != results[0] {
			t.Errorf("appel %d : %d clés, %d pour le premier", i, n, results[0])
		}
	}
}
