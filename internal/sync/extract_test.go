package sync_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/reader"
	sync "github.com/Jersey276/create-metro-planner/internal/sync"
)

func saveDir(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join("..", "..", "testdata", name)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		t.Skip("extrait testdata/ absent : voir testdata/README.md")
	}
	return dir
}

type counts struct {
	dimensions, graphs, stations, groups, edges int
	signals, blocks, lines, trains              int
	measured, services                          int
}

func countsOf(w *model.World) counts {
	return counts{
		dimensions: len(w.Dimensions), graphs: len(w.Graphs), stations: len(w.Stations),
		groups: len(w.Groups), edges: len(w.Edges), signals: len(w.Signals),
		blocks: len(w.SignalBlocks), lines: len(w.Lines), trains: len(w.Trains),
		measured: len(w.Measured), services: len(w.Services),
	}
}

// Un import rassemble ce que les extracteurs relevaient séparément : les
// volumes sont ceux des recettes R-03, R-04 et R-24, et les figer ici fait de ce
// test le garde-fou de l'orchestration elle-même — un extracteur oublié ou
// appelé deux fois le dirait.
func TestExtractSaveVolumes(t *testing.T) {
	cases := []struct {
		save string
		want counts
	}{
		{"elderland", counts{
			dimensions: 1, graphs: 2, stations: 9, groups: 0, edges: 531,
			// Une ligne, déduite de l'horaire : Navigator n'en déclare aucune.
			signals: 18, blocks: 61, lines: 1, trains: 3,
			// Navigator vaut « déclaré » sur cette map : zéro ligne, et pourtant
			// des mesures. C'est le cas que l'état du mod ne sait pas décrire.
			measured: 3, services: 1,
		}},
		{"midway", counts{
			dimensions: 1, graphs: 22, stations: 113, groups: 27, edges: 6173,
			signals: 227, blocks: 3334, lines: 12, trains: 38,
			measured: 376, services: 30,
		}},
	}
	for _, c := range cases {
		t.Run(c.save, func(t *testing.T) {
			w, err := sync.ExtractSave(saveDir(t, c.save))
			if err != nil {
				t.Fatalf("ExtractSave : %v", err)
			}
			if got := countsOf(w); got != c.want {
				t.Errorf("volumes :\n  obtenu  %+v\n  attendu %+v", got, c.want)
			}
		})
	}
}

// R-24 vaut aussi par l'orchestrateur : s'en remettre à l'état du mod perdrait
// les mesures d'Elderland, dont global_settings est vide et train_data peuplé.
// C'est la raison d'être de FileSet, et ce test est ce qui l'empêche de
// retomber sur RequiredMod.
func TestNavigatorRunsOnADeclaredMod(t *testing.T) {
	w, err := sync.ExtractSave(saveDir(t, "elderland"))
	if err != nil {
		t.Fatalf("ExtractSave : %v", err)
	}

	var state model.ModState
	for _, m := range w.Mods {
		if m.ID == model.ModNavigator {
			state = m.State
		}
	}
	if state != model.ModDeclared {
		t.Fatalf("Navigator vaut %q sur Elderland, attendu %q : le cas que ce test "+
			"éprouve a disparu", state, model.ModDeclared)
	}
	if len(w.Measured) == 0 {
		t.Error("aucun temps mesuré : Navigator a été sauté sur son état de mod")
	}
	if len(w.Services) == 0 {
		t.Error("aucun service : Navigator a été sauté sur son état de mod")
	}
}

// Sans les fichiers d'un mod, son extracteur est sauté — et l'import aboutit.
// Une map sans Navigator est le cas courant, pas une anomalie.
func TestExtractSkipsExtractorsWithoutTheirFiles(t *testing.T) {
	dir := copySave(t, "elderland", reader.TrackFile, "level.dat")

	w, err := sync.ExtractSave(dir)
	if err != nil {
		t.Fatalf("ExtractSave sans les fichiers Navigator : %v", err)
	}
	if len(w.Stations) == 0 {
		t.Error("aucune gare : l'import n'a rien lu")
	}
	if len(w.Measured) != 0 || len(w.Services) != 0 {
		t.Errorf("%d mesures et %d services alors que les fichiers Navigator sont absents",
			len(w.Measured), len(w.Services))
	}
}

// Une sauvegarde illisible donne une erreur, pas un monde vide : un monde vide
// se confondrait avec une map sans réseau, et l'outil conclurait à un réseau
// inexistant plutôt qu'à un chemin erroné.
func TestExtractFailsOnAnUnreadableSave(t *testing.T) {
	if _, err := sync.ExtractSave(t.TempDir()); err == nil {
		t.Fatal("aucune erreur sur un dossier vide")
	}
}

// copySave builds a save holding only the named data/ files, plus level.dat.
func copySave(t *testing.T, from string, names ...string) string {
	t.Helper()
	src := saveDir(t, from)
	dst := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dst, "data"), 0o750); err != nil {
		t.Fatalf("mkdir : %v", err)
	}
	for _, name := range names {
		rel := filepath.Join("data", name)
		if name == "level.dat" {
			rel = name
		}
		b, err := os.ReadFile(filepath.Join(src, rel))
		if err != nil {
			t.Fatalf("lecture de %s : %v", rel, err)
		}
		if err := os.WriteFile(filepath.Join(dst, rel), b, 0o600); err != nil {
			t.Fatalf("écriture de %s : %v", rel, err)
		}
	}
	return dst
}

// Seul l'état actif fait tourner un extracteur sans fichier déclaré. « Déclaré »
// veut dire que le mod est là mais ne porte aucune donnée exploitable (D-13) :
// le compter comme actif ferait chercher ce qui n'existe pas.
func TestOnlyActiveModsCount(t *testing.T) {
	cases := []struct {
		state model.ModState
		want  bool
	}{
		{model.ModActive, true},
		{model.ModDeclared, false},
		{model.ModAbsent, false},
	}
	for _, c := range cases {
		ms := []model.Mod{{ID: "un_mod", State: c.state}}
		if got := sync.ActiveMods(ms)["un_mod"]; got != c.want {
			t.Errorf("état %q : actif=%v, attendu %v", c.state, got, c.want)
		}
	}
}

// Une erreur d'extraction arrête l'import. L'avaler rendrait un monde
// partiellement rempli, que rien ne distinguerait d'une map à laquelle il manque
// vraiment des données — et F7 écrirait ce monde tronqué dans le fichier projet.
func TestExtractStopsOnAnExtractorError(t *testing.T) {
	// create_tracks.dat tronqué : les mods se détectent encore (level.dat est
	// intact), mais l'extracteur des voies échoue.
	dir := copySave(t, "elderland", reader.TrackFile, "level.dat")
	path := filepath.Join(dir, "data", reader.TrackFile)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("lecture : %v", err)
	}
	if err := os.WriteFile(path, b[:len(b)/2], 0o600); err != nil {
		t.Fatalf("troncature : %v", err)
	}

	w, err := sync.ExtractSave(dir)
	if err == nil {
		t.Fatalf("aucune erreur sur un fichier tronqué : %d gares rendues", len(w.Stations))
	}
	if w != nil {
		t.Error("un monde est rendu avec l'erreur : l'appelant pourrait l'écrire")
	}
}

// Les extracteurs partagent un seul Save, donc un seul décodage de
// create_tracks.dat (D-38). Rien dans le monde rendu ne le montre : le test
// compte les octets alloués, seule trace observable d'un décodage en trop.
//
// Le seuil est large à dessein — il n'est pas là pour mesurer une performance,
// mais pour qu'un Save par extracteur, qui doublerait l'allocation, échoue.
func TestExtractDecodesTheFileOnce(t *testing.T) {
	dir := saveDir(t, "midway")

	alloc := func() uint64 {
		var m0, m1 runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&m0)
		if _, err := sync.ExtractSave(dir); err != nil {
			t.Fatalf("ExtractSave : %v", err)
		}
		runtime.ReadMemStats(&m1)
		return m1.TotalAlloc - m0.TotalAlloc
	}

	// Un décodage pèse environ 269 Mio sur cette map ; l'import entier en mesure
	// 281. Deux décodages dépasseraient 500.
	const ceiling = 400 << 20
	if got := alloc(); got > ceiling {
		t.Errorf("import de %d Mio, au-delà des %d Mio attendus : "+
			"create_tracks.dat est probablement décodé plus d'une fois",
			got>>20, ceiling>>20)
	}
}
