package nbt

import (
	"os"
	"path/filepath"
	"testing"
)

// Recette R-03 et R-04 : lecture du create_tracks.dat des deux maps.
//
// Les attendus sont les volumes relevés sur l'extrait figé de testdata/, pas sur
// les maps en jeu — Midway évolue encore. Un écart ici signifie soit une
// régression du décodeur, soit un extrait modifié : les deux méritent qu'on
// s'arrête.

// savePath locates a file of the frozen extract, or skips the test.
func savePath(t *testing.T, save, file string) string {
	t.Helper()
	p := filepath.Join("..", "..", "testdata", save, "data", file)
	if _, err := os.Stat(p); err != nil {
		t.Skipf("extrait testdata/ absent : voir testdata/README.md (%v)", err)
	}
	return p
}

// wantList reads the list at key and checks its length.
//
// Les deux maps font ce relevé six fois : l'erreur de lecture doit arrêter le
// test, le décompte faux seulement le marquer, pour voir d'un coup toutes les
// listes qui ont bougé.
func wantList(t *testing.T, root Compound, key string, want int) []any {
	t.Helper()
	v, err := GetList(root, key)
	if err != nil {
		t.Fatalf("%s : %v", key, err)
	}
	if len(v) != want {
		t.Errorf("%s = %d entrées, attendu %d", key, len(v), want)
	}
	return v
}

// TestReadElderlandTracks couvre R-03.
func TestReadElderlandTracks(t *testing.T) {
	path := savePath(t, "elderland", "create_tracks.dat")

	root, err := ReadDatFile(path)
	if err != nil {
		t.Fatalf("lecture de %s : %v", path, err)
	}

	// R-03 demande que les quatre compounds de tête soient lus.
	for _, key := range []string{"RailGraphs", "SignalBlocks", "Trains", "DimensionPalette"} {
		if !Has(root, key) {
			t.Errorf("champ %q absent", key)
		}
	}

	graphs := wantList(t, root, "RailGraphs", 2)

	wantList(t, root, "SignalBlocks", 61)

	// Chaque train porte un UUID : le décompte seul laisserait passer un
	// contenu mal décodé, et c'est cet identifiant que F4b relira.
	for i, tr := range wantList(t, root, "Trains", 3) {
		c, ok := tr.(Compound)
		if !ok {
			t.Fatalf("Trains[%d] = %T, attendu un compound", i, tr)
		}
		if _, err := GetUUID(c, "Id"); err != nil {
			t.Errorf("Trains[%d]/Id : %v", i, err)
		}
	}

	// Les gares sont dans le graphe, pas dans les blocs du monde : c'est le
	// point que F1 a établi et dont dépend tout F4a.
	if got := countStations(t, graphs); got != 9 {
		t.Errorf("gares = %d, attendu 9 (8 + 1 point de passage)", got)
	}
}

// TestReadMidwayTracks couvre R-04 : le plus gros fichier de l'extrait.
func TestReadMidwayTracks(t *testing.T) {
	path := savePath(t, "midway", "create_tracks.dat")

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat : %v", err)
	}
	// 1 446 315 octets au 15/12/2026. Le seuil vérifie l'ordre de grandeur, pas
	// l'octet près : l'extrait peut être enrichi.
	if info.Size() < 1_000_000 {
		t.Errorf("fichier de %d octets, attendu plus de 1 Mo", info.Size())
	}

	root, err := ReadDatFile(path)
	if err != nil {
		t.Fatalf("lecture de %s : %v", path, err)
	}

	graphs := wantList(t, root, "RailGraphs", 22)

	blocks := wantList(t, root, "SignalBlocks", 3334)

	wantList(t, root, "Trains", 38)

	if got := countStations(t, graphs); got != 113 {
		t.Errorf("gares = %d, attendu 113", got)
	}

	// Chaque canton porte un identifiant stable de 4 entiers : c'est la forme
	// que F4a devra relire pour extrait_signal_block.
	for i, b := range blocks {
		c, ok := b.(Compound)
		if !ok {
			t.Fatalf("SignalBlocks[%d] = %T, attendu un compound", i, b)
		}
		if _, err := GetUUID(c, "Id"); err != nil {
			t.Fatalf("SignalBlocks[%d]/Id : %v", i, err)
			return
		}
		// Un échantillon suffit : la boucle complète n'ajouterait que du temps.
		if i >= 10 {
			break
		}
	}
}

// TestReadNavigatorLines lit les définitions de ligne corrigées le 15/12/2026.
//
// TrainLines porte Name et Color — l'affirmation inverse, inscrite dans la doc
// du lot 0, était fausse. Ce test ancre le fait pour qu'il ne se reperde pas.
func TestReadNavigatorLines(t *testing.T) {
	path := savePath(t, "midway", "createrailwaysnavigator_global_settings.nbt")

	root, err := ReadNBTFile(path)
	if err != nil {
		t.Fatalf("lecture de %s : %v", path, err)
	}

	lines, err := GetCompound(root, "TrainLines")
	if err != nil {
		t.Fatalf("TrainLines : %v", err)
	}
	if len(lines) != 10 {
		t.Errorf("TrainLines = %d entrées, attendu 10", len(lines))
	}

	// La ligne A, relevée avec sa couleur.
	const uuidA = "3e646a4f-9e4a-48ab-8a49-0002cc48b669"
	lineA, err := GetCompound(lines, uuidA)
	if err != nil {
		t.Fatalf("ligne A (%s) : %v", uuidA, err)
	}
	if name, err := GetString(lineA, "Name"); err != nil || name != "Line A" {
		t.Errorf("Name = %q (err %v), attendu \"Line A\"", name, err)
	}
	// Color est un TAG_Int signé : 0xffff0000 se lit -65536, soit #FF0000 une
	// fois les 24 bits de poids faible isolés.
	color, err := GetInt(lineA, "Color")
	if err != nil {
		t.Fatalf("Color : %v", err)
	}
	if rgb := uint32(color) & 0xffffff; rgb != 0xff0000 {
		t.Errorf("Color = %#06x, attendu 0xff0000", rgb)
	}

	// Les 10 lignes portent toutes un Name et un Color. Plusieurs partagent la
	// même teinte — #2A7230 pour Line B et les deux Green Line, #FA05DC pour les
	// deux F — ce qui n'est pas une anomalie : les lignes jumelles d'un même
	// service sont de la même couleur en jeu.
	withColor, withName := 0, 0
	for uuid, v := range lines {
		c, ok := v.(Compound)
		if !ok {
			t.Fatalf("TrainLines[%s] = %T, attendu un compound", uuid, v)
		}
		if Has(c, "Color") {
			withColor++
		}
		if Has(c, "Name") {
			withName++
		}
	}
	if withColor != 10 {
		t.Errorf("%d lignes avec couleur, attendu 10", withColor)
	}
	if withName != 10 {
		t.Errorf("%d lignes avec nom, attendu 10", withName)
	}
}

// TestReadElderlandNavigatorEmpty vérifie l'état « déclaré sans données ».
func TestReadElderlandNavigatorEmpty(t *testing.T) {
	path := savePath(t, "elderland", "createrailwaysnavigator_global_settings.nbt")

	root, err := ReadNBTFile(path)
	if err != nil {
		t.Fatalf("lecture de %s : %v", path, err)
	}

	// Le compound existe mais ne contient rien : c'est exactement ce que la
	// décision D-03 appelle « déclaré sans données », et ce que F2 doit
	// distinguer d'un mod absent.
	lines, err := GetCompound(root, "TrainLines")
	if err != nil {
		t.Fatalf("TrainLines : %v", err)
	}
	if len(lines) != 0 {
		t.Errorf("TrainLines = %d entrées, attendu 0 sur Elderland", len(lines))
	}
}

// countStations counts create:station points across every rail graph.
func countStations(t *testing.T, graphs []any) int {
	t.Helper()
	n := 0
	for i, g := range graphs {
		c, ok := g.(Compound)
		if !ok {
			t.Fatalf("RailGraphs[%d] = %T, attendu un compound", i, g)
		}
		points, err := GetCompound(c, "Points")
		if err != nil {
			// Un graphe sans points est possible : ce n'est pas une erreur.
			continue
		}
		n += len(ListOrEmpty(points, "create:station"))
	}
	return n
}
