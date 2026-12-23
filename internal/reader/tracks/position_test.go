package tracks

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/nbt"
)

// fingerprint hashes every file under root, keyed by relative path.
func fingerprint(t *testing.T, root string) map[string]string {
	t.Helper()
	sums := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		sums[filepath.ToSlash(rel)] = hex.EncodeToString(h.Sum(nil))
		return nil
	})
	if err != nil {
		t.Fatalf("empreinte de %s : %v", root, err)
	}
	return sums
}

func pos(x, y, z int) model.Position { return model.Position{X: x, Y: y, Z: z} }

// intArray builds a TAG_Int_Array position the way the save stores it.
func intArray(x, y, z int32) []int32 { return []int32{x, y, z} }

// Une gare réellement posée à l'origine du monde doit y rester. C'est le cas que
// le repli ne doit PAS écraser : [0 0 0] est une position valide en Minecraft,
// et un repli qui la rejetterait systématiquement déplacerait cette gare vers sa
// voie. Les maps de test n'en portent aucune, d'où ce cas construit à la main.
func TestStationAtWorldOriginIsKept(t *testing.T) {
	station := nbt.Compound{
		"BlockEntityPos": intArray(0, 0, 0),
		"Edge": []any{
			nbt.Compound{"Pos": intArray(0, 0, 0), "D": int32(0)},
		},
	}
	if got := stationPos(station); !isOrigin(got) {
		t.Errorf("position = %v, attendu l'origine : une gare à [0 0 0] doit y rester", got)
	}
}

// Le repli ne joue que si l'Edge dit autre chose que l'origine. Sans cette
// condition, on ne saurait pas distinguer « position absente » de « position à
// l'origine » — et c'est exactement le cas d'Elderland.
func TestStationPositionUsesEdgeWhenBlockPosIsZero(t *testing.T) {
	// L'Edge est en demi-blocs, le repli doit donc rendre sa moitié : ce sont
	// les valeurs réelles de « Passage du tunnel » sur Elderland, dont le bloc
	// est à (60, 73, 194) et le nœud de voie à (127, 146, 384).
	station := nbt.Compound{
		"BlockEntityPos": intArray(0, 0, 0),
		"Edge": []any{
			nbt.Compound{"Pos": intArray(127, 146, 384), "D": int32(0)},
		},
	}
	if got := stationPos(station); got != pos(63, 73, 192) {
		t.Errorf("position = %v, attendu le repli sur Edge converti en blocs {63 73 192}", got)
	}
}

// Un BlockEntityPos renseigné prime sur l'Edge : il désigne le bloc de la gare,
// l'Edge seulement la voie sur laquelle elle est accrochée.
func TestStationPositionPrefersBlockPos(t *testing.T) {
	station := nbt.Compound{
		"BlockEntityPos": intArray(-228, 40, 3531),
		"Edge": []any{
			nbt.Compound{"Pos": intArray(-448, 82, 7073), "D": int32(0)},
		},
	}
	if got := stationPos(station); got != pos(-228, 40, 3531) {
		t.Errorf("position = %v, attendu le BlockEntityPos {-228 40 3531}", got)
	}
}

// Ni position ni Edge exploitables : l'origine est rendue, faute de mieux. Ce
// n'est pas satisfaisant, mais c'est honnête — inventer une position serait pire.
func TestStationWithoutAnyPosition(t *testing.T) {
	if got := stationPos(nbt.Compound{}); got != (model.Position{}) {
		t.Errorf("position = %v, attendu la position nulle", got)
	}
}

// La dimension suit la position : une gare du Nether rapportée à l'overworld
// pointerait vers le mauvais fichier de région.
func TestStationPositionCarriesDimension(t *testing.T) {
	station := nbt.Compound{
		"BlockEntityPos":       intArray(10, 20, 30),
		"BlockEntityDimension": int32(1),
	}
	got := stationPos(station)
	if got.DimensionIdx != 1 {
		t.Errorf("dimension = %d, attendu 1", got.DimensionIdx)
	}
}

// Un tableau de position qui n'a pas trois composantes n'est pas une position.
// Le lire quand même donnerait des coordonnées décalées, ou une panique.
func TestIntArrayPosRejectsWrongLength(t *testing.T) {
	for _, raw := range [][]int32{{}, {1}, {1, 2}, {1, 2, 3, 4}} {
		c := nbt.Compound{"Pos": raw}
		if _, ok := intArrayPos(c, "D", "Pos"); ok {
			t.Errorf("un tableau de %d entiers a été accepté comme position", len(raw))
		}
	}
	if _, ok := intArrayPos(nbt.Compound{"Pos": intArray(1, 2, 3)}, "D", "Pos"); !ok {
		t.Error("un tableau de 3 entiers doit être accepté")
	}
}

// La clé de tronçon ignore le sens de lecture : c'est ce qui permet au
// dédoublonnage de reconnaître A→B et B→A comme un seul tronçon.
func TestEdgeKeyIgnoresDirection(t *testing.T) {
	a, b := pos(0, 0, 0), pos(10, 20, 30)
	if newEdgeKey(a, b) != newEdgeKey(b, a) {
		t.Error("A→B et B→A doivent donner la même clé")
	}
	// Deux tronçons différents gardent des clés différentes : une clé qui
	// confondrait tout dédoublonnerait le réseau entier en un seul tronçon.
	if newEdgeKey(a, b) == newEdgeKey(a, pos(10, 20, 31)) {
		t.Error("deux tronçons distincts ne doivent pas partager une clé")
	}
	// La dimension fait partie de l'identité : deux tronçons aux mêmes
	// coordonnées dans deux dimensions sont deux tronçons.
	other := model.Position{X: 10, Y: 20, Z: 30, DimensionIdx: 1}
	if newEdgeKey(a, b) == newEdgeKey(a, other) {
		t.Error("la dimension doit entrer dans la clé")
	}
}

// Une connexion dont l'index de nœud sort de la liste est ignorée : lire au-delà
// paniquerait, et retomber sur le nœud 0 fabriquerait un tronçon qui n'existe
// pas. Les maps de test n'en portent aucune — c'est une garde contre un fichier
// abîmé.
func TestConnTargetRejectsOutOfRangeIndex(t *testing.T) {
	nodes := []any{
		nbt.Compound{"Location": nbt.Compound{"Pos": intArray(1, 2, 3)}},
	}
	for _, idx := range []int32{-1, 1, 99} {
		conn := nbt.Compound{"To": idx}
		if _, ok := connTarget(nodes, conn); ok {
			t.Errorf("l'index %d a été accepté sur une liste de %d nœuds", idx, len(nodes))
		}
	}
	if _, ok := connTarget(nodes, nbt.Compound{"To": int32(0)}); !ok {
		t.Error("l'index 0 doit être accepté")
	}
	// Une connexion sans « To » n'est pas un tronçon : sans la valeur de repli
	// négative, elle désignerait le nœud 0.
	if _, ok := connTarget(nodes, nbt.Compound{}); ok {
		t.Error("une connexion sans To ne doit pas être résolue")
	}
}

// SignalGroup prime, PassiveGroup sert de repli, et l'absence des deux rend une
// chaîne vide plutôt qu'un UUID nul — un UUID nul se rattacherait à un canton
// imaginaire.
func TestSignalGroupFallback(t *testing.T) {
	ids := intArray4(1, 2, 3, 4)
	other := intArray4(5, 6, 7, 8)

	active, _ := nbt.UUIDFromInts(ids)
	passive, _ := nbt.UUIDFromInts(other)

	cases := []struct {
		name    string
		signals nbt.Compound
		want    string
	}{
		{"SignalGroup seul", nbt.Compound{"SignalGroup": ids}, active},
		{"PassiveGroup seul", nbt.Compound{"PassiveGroup": other}, passive},
		{"les deux : SignalGroup prime", nbt.Compound{"SignalGroup": ids, "PassiveGroup": other}, active},
		{"aucun", nbt.Compound{}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			conn := nbt.Compound{"EdgeData": nbt.Compound{"Signals": c.signals}}
			if got := signalGroup(conn); got != c.want {
				t.Errorf("groupe = %q, attendu %q", got, c.want)
			}
		})
	}
	// Sans EdgeData du tout, pas de groupe et pas de panique.
	if got := signalGroup(nbt.Compound{}); got != "" {
		t.Errorf("groupe = %q sans EdgeData, attendu vide", got)
	}
}

func intArray4(a, b, c, d int32) []int32 { return []int32{a, b, c, d} }

// La longueur est la distance entre les deux extrémités, en blocs. Elle sert à
// ordonner les tronçons et à repérer une aberration ; une longueur négative ou
// nulle sur deux points distincts serait l'une de ces aberrations.
//
// Les entrées sont en demi-blocs, telles que Create les stocke : les attentes
// valent donc la moitié de la distance brute. Le dernier cas est celui qui
// compte — une différence d'un seul demi-bloc doit rendre 0,5 et non 0, sans
// quoi les tronçons les plus courts du réseau disparaîtraient.
func TestDistance(t *testing.T) {
	cases := []struct {
		a, b model.Position
		want float64
	}{
		{pos(0, 0, 0), pos(0, 0, 0), 0},
		{pos(0, 0, 0), pos(6, 8, 0), 5},
		{pos(139, 146, 192), pos(139, 146, 128), 32},
		{pos(-8707, 100, -1152), pos(-8707, 100, -1088), 32},
		{pos(0, 0, 0), pos(1, 0, 0), 0.5},
	}
	for _, c := range cases {
		if got := distance(c.a, c.b); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("distance(%v, %v) = %v, attendu %v", c.a, c.b, got, c.want)
		}
	}
	// La distance est symétrique : sinon un tronçon changerait de longueur selon
	// le sens où il a été lu, et le dédoublonnage choisirait arbitrairement.
	a, b := pos(1, 2, 3), pos(40, 50, 60)
	if distance(a, b) != distance(b, a) {
		t.Error("la distance doit être symétrique")
	}
}

// Les clés de Points vides sont lues sans supposer qu'elles sont peuplées : sur
// les deux maps, railways:switch, railways:buffer, railways:coupler et
// create:observer existent dans la structure avec zéro élément.
func TestPointsOfKindOnAbsentOrEmptyKey(t *testing.T) {
	g := nbt.Compound{"Points": nbt.Compound{
		"railways:switch": []any{},
		"create:station":  []any{nbt.Compound{"Name": "x"}},
	}}
	if got := pointsOfKind(g, "railways:switch"); len(got) != 0 {
		t.Errorf("clé vide : %d points, attendu 0", len(got))
	}
	if got := pointsOfKind(g, "railways:buffer"); len(got) != 0 {
		t.Errorf("clé absente : %d points, attendu 0", len(got))
	}
	if got := pointsOfKind(g, "create:station"); len(got) != 1 {
		t.Errorf("clé peuplée : %d points, attendu 1", len(got))
	}
	// Un graphe sans Points du tout ne doit pas paniquer.
	if got := pointsOfKind(nbt.Compound{}, "create:station"); len(got) != 0 {
		t.Errorf("graphe sans Points : %d points, attendu 0", len(got))
	}
}
