package navigator

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/nbt"
	"github.com/Jersey276/create-metro-planner/internal/reader"
)

// saveDir returns the frozen extract of a map, or skips.
func saveDir(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join("..", "..", "..", "testdata", name)
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		t.Skip("extrait testdata/ absent : voir testdata/README.md")
	}
	return dir
}

// world reads a map once per run and serves the same result to every test.
//
// Comme dans tracks et trains : le décodage domine le coût d'un test. Aucun test
// n'écrit dans le World qu'il reçoit.
var worlds sync.Map

type cachedWorld struct {
	once sync.Once
	w    *model.World
	err  error
}

func world(t *testing.T, name string) *model.World {
	t.Helper()
	dir := saveDir(t, name)
	v, _ := worlds.LoadOrStore(name, &cachedWorld{})
	c := v.(*cachedWorld)
	c.once.Do(func() { c.w, c.err = Read(dir) })
	if c.err != nil {
		t.Fatalf("Read(%s) : %v", name, c.err)
	}
	return c.w
}

func memberCount(w *model.World) int {
	n := 0
	for _, g := range w.Groups {
		n += len(g.Members)
	}
	return n
}

// Les volumes des deux maps, figés. Les relever ici fait de ce test le
// garde-fou de tout le paquet : un changement de chemin NBT les fait tomber à
// zéro, et un extrait enrichi les fait monter — les deux doivent se voir.
//
// Elderland est le cas témoin des recettes R-05 et R-06 : le mod est déclaré,
// ses deux fichiers existent, et global_settings est entièrement vide. Son
// train_data, lui, ne l'est PAS : c'est ce qui montre que les deux fichiers
// s'évaluent séparément.
func TestReadVolumes(t *testing.T) {
	cases := []struct {
		save                                       string
		groups, members, lines, measured, services int
	}{
		{"elderland", 0, 0, 0, 3, 1},
		{"midway", 27, 82, 12, 376, 30},
	}
	for _, c := range cases {
		t.Run(c.save, func(t *testing.T) {
			w := world(t, c.save)
			if got := len(w.Groups); got != c.groups {
				t.Errorf("groupes = %d, attendu %d", got, c.groups)
			}
			if got := memberCount(w); got != c.members {
				t.Errorf("membres = %d, attendu %d", got, c.members)
			}
			if got := len(w.Lines); got != c.lines {
				t.Errorf("lignes = %d, attendu %d", got, c.lines)
			}
			if got := len(w.Measured); got != c.measured {
				t.Errorf("temps mesurés = %d, attendu %d", got, c.measured)
			}
			if got := len(w.Services); got != c.services {
				t.Errorf("services = %d, attendu %d", got, c.services)
			}
		})
	}
}

// Le journal des départs cite des lignes que TrainLines ne déclare plus : ce
// sont des lignes supprimées en jeu, conservées en historique (décision D-05).
// Les effacer rendrait orphelines les données saisies qui les référencent.
func TestDeletedLinesAreKeptAsHistorical(t *testing.T) {
	w := world(t, "midway")
	active, historical := 0, 0
	for _, l := range w.Lines {
		switch l.Status {
		case model.StatusActive:
			active++
			// Une ligne en service est nommée et colorée par Navigator.
			if l.RawName == "" {
				t.Errorf("ligne active %s sans nom", l.UUID)
			}
			if l.RawColor == "" {
				t.Errorf("ligne active %s (%q) sans couleur", l.UUID, l.RawName)
			}
		case model.StatusHistorical:
			historical++
			// Une ligne supprimée n'a plus ni nom ni couleur : le journal ne
			// garde que son UUID et un horodatage.
			if l.RawName != "" || l.RawColor != "" {
				t.Errorf("ligne historique %s porte nom=%q couleur=%q, attendu vides",
					l.UUID, l.RawName, l.RawColor)
			}
		default:
			t.Errorf("ligne %s : statut %q inattendu", l.UUID, l.Status)
		}
	}
	if active != 10 {
		t.Errorf("lignes actives = %d, attendu 10", active)
	}
	if historical != 2 {
		t.Errorf("lignes historiques = %d, attendu 2", historical)
	}
}

// Toute ligne vient de Navigator ici : l'origine « schedule » est celle des
// lignes déduites des horaires Create, qui relèvent du lot 2 (écart E-04).
func TestAllLinesComeFromNavigator(t *testing.T) {
	for _, save := range []string{"elderland", "midway"} {
		for _, l := range world(t, save).Lines {
			if l.Origin != model.OriginNavigator {
				t.Errorf("%s : ligne %s a l'origine %q, attendu %q",
					save, l.UUID, l.Origin, model.OriginNavigator)
			}
		}
	}
}

// Une ligne Navigator ne porte AUCUNE desserte : ses clés sont Color, Id, Name,
// Owner, LastEditor et LastEditedTimestamp. Remplir Stops ici signalerait qu'on
// a confondu la ligne avec son horaire.
func TestNavigatorLinesCarryNoStops(t *testing.T) {
	w := world(t, "midway")
	for _, l := range w.Lines {
		if len(l.Stops) != 0 {
			t.Errorf("ligne %s (%q) porte %d arrêts, attendu 0", l.UUID, l.RawName, len(l.Stops))
		}
		if l.Category != "" {
			t.Errorf("ligne %s porte la catégorie %q, attendu vide", l.UUID, l.Category)
		}
	}
}

// Les UUID servent de clé primaire : vides ou dupliqués, l'import casse.
func TestUUIDsAreUniqueAndSet(t *testing.T) {
	for _, save := range []string{"elderland", "midway"} {
		t.Run(save, func(t *testing.T) {
			w := world(t, save)
			seen := map[string]bool{}
			for _, g := range w.Groups {
				if g.UUID == "" {
					t.Errorf("groupe %q sans UUID", g.Name)
				}
				if seen[g.UUID] {
					t.Errorf("UUID de groupe en double : %s", g.UUID)
				}
				seen[g.UUID] = true
			}
			seen = map[string]bool{}
			for _, l := range w.Lines {
				if l.UUID == "" {
					t.Errorf("ligne %q sans UUID", l.RawName)
				}
				if seen[l.UUID] {
					t.Errorf("UUID de ligne en double : %s", l.UUID)
				}
				seen[l.UUID] = true
			}
		})
	}
}

// Navigator ne stocke que le NOM d'un quai, jamais son UUID : le rattachement à
// une gare se fait par nom, au lot 2. Perdre ce nom rendrait l'écart
// indétectable, d'où station_name NOT NULL dans le schéma.
func TestGroupMembersAlwaysCarryTheirStationName(t *testing.T) {
	w := world(t, "midway")
	for _, g := range w.Groups {
		if g.Name == "" {
			t.Errorf("groupe %s sans nom", g.UUID)
		}
		if len(g.Members) == 0 {
			t.Errorf("groupe %q (%s) sans aucun quai", g.Name, g.UUID)
		}
		for i, m := range g.Members {
			if m.StationName == "" {
				t.Errorf("groupe %q, quai %d : nom vide", g.Name, i)
			}
			// Navigator ne remonte jamais d'UUID de gare ici.
			if m.StationUUID != "" {
				t.Errorf("groupe %q, quai %q : StationUUID = %q, attendu vide (rattachement au lot 2)",
					g.Name, m.StationName, m.StationUUID)
			}
		}
	}
}

// Les noms de Navigator sont BRUTS, contrairement à ceux des trains de Create,
// qui sont des Components sérialisés entre guillemets. Relevé le 18/12/2026 : 0
// des 10 lignes, 0 des 27 groupes et 0 des 82 quais de Midway en portent. Les
// déguillemeter abîmerait une gare légitimement nommée « Terminus ».
func TestNavigatorNamesAreRaw(t *testing.T) {
	w := world(t, "midway")
	check := func(what, name string) {
		if strings.HasPrefix(name, `"`) || strings.HasSuffix(name, `"`) {
			t.Errorf("%s : nom %q entouré de guillemets", what, name)
		}
	}
	for _, l := range w.Lines {
		check("ligne", l.RawName)
	}
	for _, g := range w.Groups {
		check("groupe", g.Name)
		for _, m := range g.Members {
			check("quai", m.StationName)
		}
	}
}

// Les clés de Stops sont des index TEXTUELS non contigus : les trier comme des
// chaînes donnerait 0, 1, 10, 11, 2… Relevé le 18/12/2026, les 30 trains de
// Midway ont tous des trous, l'index maximum étant 18 pour au plus 15 arrêts.
func TestMeasuredStopsAreOrderedByScheduleIndex(t *testing.T) {
	w := world(t, "midway")
	byTrain := map[string][]int{}
	for _, m := range w.Measured {
		byTrain[m.TrainUUID] = append(byTrain[m.TrainUUID], m.ScheduleIndex)
	}
	// Le volume exact est figé par TestReadVolumes : ici, il suffit qu'il y ait
	// de quoi tester le tri.
	if len(byTrain) == 0 {
		t.Fatal("aucun train mesuré : le test ne vérifie rien")
	}

	// Seul un index à DEUX CHIFFRES distingue le tri numérique du lexicographique :
	// en deçà de 10, les deux donnent le même ordre, et le test passerait même
	// sans tri. Midway en a — index jusqu'à 18 — et c'est ce qui rend ce test
	// capable de voir la régression.
	twoDigit := 0
	for uuid, idx := range byTrain {
		if !sort.IntsAreSorted(idx) {
			t.Errorf("train %s : index dans le désordre %v", uuid, idx)
		}
		for _, i := range idx {
			if i >= 10 {
				twoDigit++
			}
		}
	}
	if twoDigit == 0 {
		t.Error("aucun index à deux chiffres : le tri numérique n'est plus distingué du tri textuel")
	}
}

// Navigator écrit −1 pour « jamais chronométré », sur deux champs : Leg/Reference
// d'un arrêt et TotalDuration d'un train. Les deux doivent rendre nil plutôt
// qu'un zéro indiscernable d'une mesure réelle, et jamais une valeur négative.
//
// Le test exige que les deux cas restent exercés par les données : si l'extrait
// n'en portait plus, la sentinelle ne serait plus vérifiée par rien.
func TestUntimedDurationsAreNilNotZero(t *testing.T) {
	for _, save := range []string{"elderland", "midway"} {
		t.Run(save, func(t *testing.T) {
			w := world(t, save)

			untimedLegs := 0
			for _, m := range w.Measured {
				switch {
				case m.LegTicks == nil:
					untimedLegs++
				case *m.LegTicks < 0:
					t.Errorf("train %s index %d : leg = %d", m.TrainUUID, m.ScheduleIndex, *m.LegTicks)
				}
				if m.DwellTicks < 0 {
					t.Errorf("train %s index %d : dwell = %d", m.TrainUUID, m.ScheduleIndex, m.DwellTicks)
				}
				if m.Visits < 0 {
					t.Errorf("train %s index %d : visites = %d", m.TrainUUID, m.ScheduleIndex, m.Visits)
				}
				if m.StationName == "" {
					t.Errorf("train %s index %d : gare sans nom", m.TrainUUID, m.ScheduleIndex)
				}
			}
			if untimedLegs == 0 {
				t.Error("aucun trajet non chronométré : la sentinelle n'est plus exercée")
			}

			untimedTours := 0
			for _, s := range w.Services {
				switch {
				case s.TotalDuration == nil:
					untimedTours++
				case *s.TotalDuration < 0:
					t.Errorf("train %s : durée du tour = %d", s.TrainUUID, *s.TotalDuration)
				}
				if s.DelayOffset < 0 {
					t.Errorf("train %s : retard = %d", s.TrainUUID, s.DelayOffset)
				}
			}
			// La même sentinelle sur TotalDuration était rendue BRUTE avant la
			// revue du 18/12, faute d'être testée : 4 trains sur 31 portaient −1.
			if untimedTours == 0 {
				t.Error("aucun tour non bouclé : la sentinelle de TotalDuration n'est plus exercée")
			}
		})
	}
}

// Un service Navigator porte toujours un train de Create : les 30 UUID de Midway
// et celui d'Elderland se retrouvent tous dans create_tracks.dat. L'inverse est
// faux — Create compte 38 trains, et un train sans horaire suivi est normal.
func TestServicesCarryTheirTrainAndState(t *testing.T) {
	for _, save := range []string{"elderland", "midway"} {
		t.Run(save, func(t *testing.T) {
			for _, s := range world(t, save).Services {
				if s.TrainUUID == "" {
					t.Error("service sans UUID de train")
				}
				if s.State != "IN_SERVICE" {
					t.Errorf("train %s : état %q, attendu IN_SERVICE sur les deux maps", s.TrainUUID, s.State)
				}
			}
		})
	}
}

// Le contrat reader.Extractor, comme dans tracks et trains (décision D-20).
func TestExtractorSatisfiesTheContract(t *testing.T) {
	var e reader.Extractor = Extractor{}
	// Contrairement à tracks et trains, celui-ci dépend bien d'un mod : sans
	// Navigator, ses deux fichiers n'existent pas. L'identifiant est écrit en
	// clair ici, et non repris de model.ModNavigator : comparer la constante à
	// elle-même ne dirait rien, alors que la sauvegarde, elle, nomme ce mod
	// d'une seule façon (relevé dans fml/LoadingModList le 16/12/2026).
	const want = "createrailwaysnavigator"
	if got := e.RequiredMod(); got != want {
		t.Errorf("RequiredMod = %q, attendu %q", got, want)
	}

	var w model.World
	if err := e.Extract(&reader.Save{Path: saveDir(t, "midway")}, &w); err != nil {
		t.Fatalf("Extract : %v", err)
	}
	if len(w.Groups) == 0 || len(w.Lines) == 0 || len(w.Measured) == 0 {
		t.Errorf("Extract n'a rien rempli : %d groupes, %d lignes, %d mesures",
			len(w.Groups), len(w.Lines), len(w.Measured))
	}
}

// Plusieurs extracteurs remplissent le même World : affecter au lieu de
// concaténer écraserait ce qu'un autre y a déjà mis.
func TestExtractAppendsInsteadOfReplacing(t *testing.T) {
	dst := model.World{
		Groups:   []model.StationGroup{{UUID: "temoin-groupe"}},
		Lines:    []model.Line{{UUID: "temoin-ligne"}},
		Measured: []model.MeasuredTime{{TrainUUID: "temoin-mesure"}},
		Services: []model.TrainService{{TrainUUID: "temoin-service"}},
	}
	if err := (Extractor{}).Extract(&reader.Save{Path: saveDir(t, "midway")}, &dst); err != nil {
		t.Fatalf("Extract : %v", err)
	}
	if dst.Groups[0].UUID != "temoin-groupe" || dst.Lines[0].UUID != "temoin-ligne" ||
		dst.Measured[0].TrainUUID != "temoin-mesure" || dst.Services[0].TrainUUID != "temoin-service" {
		t.Error("Extract a écrasé le contenu déjà présent")
	}
	// Le témoin PLUS ce que la map porte, sans refiger les volumes de
	// TestReadVolumes avec un décalage de +1 que chaque relecteur recalculerait.
	if len(dst.Groups) < 2 || len(dst.Lines) < 2 {
		t.Errorf("groupes = %d, lignes = %d : Extract n'a rien ajouté au témoin",
			len(dst.Groups), len(dst.Lines))
	}
}

// Un fichier à moitié lu ne doit rien laisser derrière lui : le World n'est
// touché qu'une fois les deux fichiers entièrement analysés.
func TestFailedParseLeavesTheWorldUntouched(t *testing.T) {
	dst := model.World{Groups: []model.StationGroup{{UUID: "temoin"}}}
	// StationTags absent : la lecture des groupes échoue avant tout versement.
	err := parse(nbt.Compound{}, nbt.Compound{}, &dst)
	if err == nil {
		t.Fatal("aucune erreur sur un fichier sans StationTags")
	}
	if len(dst.Groups) != 1 || dst.Groups[0].UUID != "temoin" {
		t.Errorf("le World a été modifié malgré l'échec : %+v", dst.Groups)
	}
}

// R-07 : l'outil ne modifie JAMAIS la map. Le paquet reader porte déjà un test
// global, mais le refaire ici impute la faute au bon extracteur.
func TestReadNeverModifiesTheSave(t *testing.T) {
	dir := saveDir(t, "midway")
	before := fingerprint(t, dir)
	if _, err := Read(dir); err != nil {
		t.Fatalf("Read : %v", err)
	}
	// Comparer fichier par fichier et non par un hachage agrégé : sur une
	// violation de la règle absolue du projet, savoir QUEL fichier a changé est
	// l'information qui compte.
	after := fingerprint(t, dir)
	for path, sum := range before {
		switch got, ok := after[path]; {
		case !ok:
			t.Errorf("%s a disparu pendant la lecture", path)
		case got != sum:
			t.Errorf("%s a changé pendant la lecture", path)
		}
	}
	for path := range after {
		if _, ok := before[path]; !ok {
			t.Errorf("%s est apparu pendant la lecture", path)
		}
	}
}

// fingerprint hashes every file of a directory tree, by relative path.
//
// Identique à celle de tracks et de trains, délibérément : D-29 reporte leur
// mutualisation au démarrage de F7, et trois copies strictement identiques se
// déplaceront d'un bloc, là où une variante exigerait de réécrire son appelant.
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
		t.Fatalf("empreinte : %v", err)
	}
	return sums
}

// Navigator stocke la couleur en int32 SIGNÉ, canal alpha compris. Aucune des
// deux maps ne pose d'alpha autre que 0xFF ni de couleur nulle : seul un cas
// forgé exerce ces branches.
func TestHexColor(t *testing.T) {
	cases := []struct {
		name string
		in   int64
		want string
	}{
		// Les valeurs réelles de Midway, relevées le 18/12/2026.
		{"Line A", -65536, "#FF0000"},
		{"Line B", -13995472, "#2A7230"},
		{"D", -10240, "#FFD800"},
		// Une couleur nulle est indiscernable d'un champ absent : rendre
		// « #000000 » inventerait un noir que personne n'a choisi.
		{"absente", 0, ""},
		// L'alpha est écarté, le schéma attendant six caractères. Sans ce
		// masque, un alpha autre que 0xFF produirait « #7F0000FF ».
		{"alpha ignoré", 0x7F0000FF, "#0000FF"},
		{"blanc opaque", -1, "#FFFFFF"},
	}
	for _, c := range cases {
		if got := hexColor(c.in); got != c.want {
			t.Errorf("hexColor(%d) [%s] = %q, attendu %q", c.in, c.name, got, c.want)
		}
	}
}

// Une clé de Stops qui n'est pas un index est une anomalie de structure, pas un
// champ facultatif : la lecture doit échouer plutôt que perdre l'arrêt en
// silence. Aucune des deux maps n'en porte — les 379 clés sont numériques.
func TestNonNumericStopKeyFails(t *testing.T) {
	train := nbt.Compound{
		"Stops": nbt.Compound{
			"0":     nbt.Compound{"Station": "A"},
			"debut": nbt.Compound{"Station": "B"},
		},
	}
	_, err := parseStops(train, "train-forge")
	if err == nil {
		t.Fatal("aucune erreur sur une clé non numérique")
	}
	if !strings.Contains(err.Error(), "debut") {
		t.Errorf("erreur = %q, attendu qu'elle nomme la clé fautive", err)
	}
}

// Un train sans aucun arrêt mesuré est normal : il vient d'être mis en service.
// Ce n'est pas une erreur, et le service doit quand même être relevé.
func TestTrainWithoutStopsIsNotAnError(t *testing.T) {
	stops, err := parseStops(nbt.Compound{}, "train-neuf")
	if err != nil {
		t.Fatalf("parseStops sans Stops : %v", err)
	}
	if len(stops) != 0 {
		t.Errorf("arrêts = %d, attendu 0", len(stops))
	}
}

// Un membre mal formé est sauté, pas fatal : le groupe reste exploitable amputé
// d'un quai. Aucune des deux maps n'en porte.
func TestMalformedMemberIsSkipped(t *testing.T) {
	g := nbt.Compound{
		"TagName": nbt.Compound{"Name": "Gare forgée"},
		"StationData": []any{
			nbt.Compound{"Name": "Quai A", "Platform": "A"},
			"ceci n'est pas un compound",
			nbt.Compound{"Name": "Quai B", "Platform": "B"},
		},
	}
	members, err := parseMembers(g, "groupe-forge")
	if err != nil {
		t.Fatalf("parseMembers : %v", err)
	}
	if len(members) != 2 {
		t.Fatalf("quais = %d, attendu 2 (le troisième étant mal formé)", len(members))
	}
	if members[0].StationName != "Quai A" || members[1].StationName != "Quai B" {
		t.Errorf("quais retenus = %q et %q", members[0].StationName, members[1].StationName)
	}
}

// Les sections de Navigator sont des compounds, donc des maps Go, dont l'ordre
// de parcours est délibérément aléatoire. Sans tri, deux lectures de la même
// sauvegarde rendraient les groupes dans un ordre différent, ce qui ferait
// apparaître des changements fantômes dans le rapport d'import de F7.
func TestReadIsReproducible(t *testing.T) {
	dir := saveDir(t, "midway")
	first, err := Read(dir)
	if err != nil {
		t.Fatalf("Read : %v", err)
	}
	second, err := Read(dir)
	if err != nil {
		t.Fatalf("Read (2) : %v", err)
	}
	// Comparer l'ordre ET la longueur en un seul coup : une boucle indexée sur la
	// première lecture seule planterait au lieu d'échouer proprement si la
	// seconde en rendait moins.
	if a, b := order(first), order(second); a != b {
		t.Errorf("deux lectures de la même sauvegarde ne rendent pas le même ordre :\n  %s\n  %s", a, b)
	}

	// Comparer deux lectures ne suffit PAS : sans tri, l'ordre vient du parcours
	// aléatoire d'une map Go, et deux parcours peuvent coïncider par chance — une
	// mutation du tri n'était détectée qu'une fois sur trois. L'ordre attendu est
	// donc nommé explicitement, ce qui rend le test déterministe.
	assertSorted(t, "groupes", first.Groups, func(g model.StationGroup) string { return g.UUID })
	assertSorted(t, "lignes actives", activeLines(first), func(l model.Line) string { return l.UUID })
	assertSorted(t, "services", first.Services, func(s model.TrainService) string { return s.TrainUUID })
}

// assertSorted reports whether a slice is ordered by the key it is keyed on.
func assertSorted[T any](t *testing.T, what string, items []T, key func(T) string) {
	t.Helper()
	if len(items) < 2 {
		t.Errorf("%s : %d élément(s), trop peu pour que l'ordre soit testé", what, len(items))
		return
	}
	keys := make([]string, 0, len(items))
	for _, it := range items {
		keys = append(keys, key(it))
	}
	if !sort.StringsAreSorted(keys) {
		t.Errorf("%s : ordre non trié %v", what, keys)
	}
}

// activeLines keeps the lines TrainLines declares, which parseLines emits first.
//
// Les historiques sont ajoutées après, dans leur propre ordre trié : la
// concaténation des deux n'est donc pas globalement triée, et ne doit pas l'être.
func activeLines(w *model.World) []model.Line {
	var out []model.Line
	for _, l := range w.Lines {
		if l.Status == model.StatusActive {
			out = append(out, l)
		}
	}
	return out
}

// order renders the identity and order of everything a read produced.
func order(w *model.World) string {
	var b strings.Builder
	for _, g := range w.Groups {
		fmt.Fprintf(&b, "g:%s ", g.UUID)
	}
	for _, l := range w.Lines {
		fmt.Fprintf(&b, "l:%s ", l.UUID)
	}
	for _, m := range w.Measured {
		fmt.Fprintf(&b, "m:%s/%d ", m.TrainUUID, m.ScheduleIndex)
	}
	for _, s := range w.Services {
		fmt.Fprintf(&b, "s:%s ", s.TrainUUID)
	}
	return b.String()
}

// Les deux fichiers sont lus séparément : chacun doit être imputé par son nom
// quand il manque. Un extrait dont seul global_settings existe est un cas
// plausible — un joueur peut copier un fichier et pas l'autre.
func TestEachMissingFileIsNamed(t *testing.T) {
	cases := []struct {
		name string
		keep string // le fichier que l'on copie, l'autre manque
		want string
	}{
		{"global_settings absent", trainDataFile, settingsFile},
		{"train_data absent", settingsFile, trainDataFile},
	}
	src := saveDir(t, "midway")
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.MkdirAll(filepath.Join(dir, "data"), 0o755); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(src, "data", c.keep))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "data", c.keep), data, 0o644); err != nil {
				t.Fatal(err)
			}

			_, err = Read(dir)
			if err == nil {
				t.Fatal("aucune erreur alors qu'un fichier manque")
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("erreur = %q, attendu qu'elle nomme %s", err, c.want)
			}
			if !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("erreur = %v, attendu qu'elle déroule jusqu'à fs.ErrNotExist", err)
			}
		})
	}
}

// Chaque section manquante doit être imputée par son nom : une faute de frappe
// sur une clé NBT ne doit pas passer pour une sauvegarde vide. C'est le même
// raisonnement que la sentinelle ErrFieldMissing du paquet nbt (décision D-08).
func TestEachMissingSectionIsNamed(t *testing.T) {
	full := func() (nbt.Compound, nbt.Compound) {
		return nbt.Compound{
			keyStationTags: nbt.Compound{},
			keyTrainLines:  nbt.Compound{},
		}, nbt.Compound{
			keyDepartures: nbt.Compound{},
			keyTrains:     nbt.Compound{},
		}
	}

	cases := []struct {
		drop     string
		fromData bool
	}{
		{keyStationTags, false},
		{keyTrainLines, false},
		{keyDepartures, true},
		{keyTrains, true},
	}
	for _, c := range cases {
		t.Run(c.drop, func(t *testing.T) {
			settings, trainData := full()
			if c.fromData {
				delete(trainData, c.drop)
			} else {
				delete(settings, c.drop)
			}
			var w model.World
			err := parse(settings, trainData, &w)
			if err == nil {
				t.Fatalf("aucune erreur alors que %s manque", c.drop)
			}
			if !strings.Contains(err.Error(), c.drop) {
				t.Errorf("erreur = %q, attendu qu'elle nomme %s", err, c.drop)
			}
			if !errors.Is(err, nbt.ErrFieldMissing) {
				t.Errorf("erreur = %v, attendu la sentinelle ErrFieldMissing", err)
			}
		})
	}
}

// Une section du bon nom mais du mauvais type est une anomalie de structure, à
// distinguer d'un champ absent (décision D-08).
func TestWronglyTypedSectionIsRejected(t *testing.T) {
	settings := nbt.Compound{
		keyStationTags: []any{}, // une liste là où un compound est attendu
		keyTrainLines:  nbt.Compound{},
	}
	var w model.World
	err := parse(settings, nbt.Compound{}, &w)
	if err == nil {
		t.Fatal("aucune erreur sur StationTags de type liste")
	}
	if !errors.Is(err, nbt.ErrWrongType) {
		t.Errorf("erreur = %v, attendu la sentinelle ErrWrongType", err)
	}
}

// Une gare du journal sans aucune ligne est possible et sans gravité : elle est
// sautée, et les gares suivantes sont quand même lues. Les 76 gares de Midway en
// citent toutes au moins une, donc seul un cas forgé exerce cette branche.
func TestStationWithoutLinesIsSkipped(t *testing.T) {
	trainData := nbt.Compound{
		keyDepartures: nbt.Compound{
			"Gare sans ligne": nbt.Compound{"Last": int64(1)},
			"Gare avec ligne": nbt.Compound{
				"Lines": nbt.Compound{"11111111-1111-1111-1111-111111111111": int64(2)},
			},
		},
	}
	cited, err := citedLines(trainData)
	if err != nil {
		t.Fatalf("citedLines : %v", err)
	}
	if len(cited) != 1 || cited[0] != "11111111-1111-1111-1111-111111111111" {
		t.Errorf("lignes citées = %v, attendu la seule ligne de la seconde gare", cited)
	}
}

// Un champ IMBRIQUÉ du mauvais type doit être signalé, pas avalé. C'est la
// distinction que les sentinelles de D-08 existent pour permettre, et le pendant
// de TestWronglyTypedSectionIsRejected, qui ne couvrait que le premier niveau.
//
// Chacun de ces trois champs était lu par un accesseur de repli ou un `continue`
// nu, qui confondait « absent » — normal, et toléré — avec « d'un autre type »,
// une anomalie de structure. Le coût était silencieux et différent à chaque
// endroit : 27 groupes à zéro quai, toutes les lignes historiques effacées, ou
// les arrêts d'un train perdus.
func TestWronglyTypedNestedFieldIsRejected(t *testing.T) {
	cases := []struct {
		name string
		run  func() error
		want string
	}{
		{
			// Sans la garde : 27 groupes à zéro quai, et aucune erreur.
			name: "StationData liste attendue",
			run: func() error {
				_, err := parseMembers(nbt.Compound{keyStationData: "pas une liste"}, "groupe-forge")
				return err
			},
			want: keyStationData,
		},
		{
			// Sans la garde : toutes les lignes historiques disparaissent, ce qui
			// vide la décision D-05 de son effet.
			name: "Lines compound attendu",
			run: func() error {
				_, err := citedLines(nbt.Compound{
					keyDepartures: nbt.Compound{
						"Gare forgée": nbt.Compound{"Lines": []any{}},
					},
				})
				return err
			},
			want: "Lines",
		},
		{
			// Sans la garde : les arrêts mesurés du train sont perdus en silence.
			name: "Stops compound attendu",
			run: func() error {
				_, err := parseStops(nbt.Compound{"Stops": []any{}}, "train-forge")
				return err
			},
			want: "Stops",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.run()
			if err == nil {
				t.Fatal("aucune erreur sur un champ du mauvais type")
			}
			if !errors.Is(err, nbt.ErrWrongType) {
				t.Errorf("erreur = %v, attendu la sentinelle ErrWrongType", err)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("erreur = %q, attendu qu'elle nomme %s", err, c.want)
			}
		})
	}
}

// L'absence de ces mêmes champs reste tolérée : c'est l'autre moitié de la
// distinction, et la confondre avec la précédente ferait échouer la lecture d'un
// groupe fraîchement créé ou d'un train tout juste mis en service.
func TestAbsentNestedFieldIsTolerated(t *testing.T) {
	members, err := parseMembers(nbt.Compound{}, "groupe-neuf")
	if err != nil {
		t.Errorf("groupe sans StationData : %v", err)
	}
	if len(members) != 0 {
		t.Errorf("quais = %d, attendu 0", len(members))
	}

	stops, err := parseStops(nbt.Compound{}, "train-neuf")
	if err != nil {
		t.Errorf("train sans Stops : %v", err)
	}
	if len(stops) != 0 {
		t.Errorf("arrêts = %d, attendu 0", len(stops))
	}

	// Une gare sans Lines est sautée, les autres sont lues quand même.
	cited, err := citedLines(nbt.Compound{
		keyDepartures: nbt.Compound{
			"Sans ligne": nbt.Compound{"Last": int64(1)},
			"Avec ligne": nbt.Compound{
				"Lines": nbt.Compound{"22222222-2222-2222-2222-222222222222": int64(2)},
			},
		},
	})
	if err != nil {
		t.Errorf("gare sans Lines : %v", err)
	}
	if len(cited) != 1 {
		t.Errorf("lignes citées = %v, attendu la seule de la gare renseignée", cited)
	}
}

// citedLines rend les UUID triés, et c'est ce qui fixe l'ordre des lignes
// historiques dans le World.
//
// Testé sur un compound forgé et non sur la map : Midway n'a que DEUX lignes
// historiques, et deux éléments issus d'un parcours aléatoire sortent dans le
// bon ordre une fois sur deux — une mutation du tri y survivait donc une fois
// sur cinq. Avec cinq UUID, l'ordre ne peut plus être juste par hasard.
func TestCitedLinesAreSorted(t *testing.T) {
	uuids := []string{
		"e0000000-0000-0000-0000-000000000000",
		"a0000000-0000-0000-0000-000000000000",
		"d0000000-0000-0000-0000-000000000000",
		"b0000000-0000-0000-0000-000000000000",
		"c0000000-0000-0000-0000-000000000000",
	}
	// Une ligne par gare, pour que l'ordre de sortie ne doive rien à celui des
	// gares : seul le tri final peut le produire.
	log := nbt.Compound{}
	for i, u := range uuids {
		log[fmt.Sprintf("Gare %d", i)] = nbt.Compound{
			"Lines": nbt.Compound{u: int64(i)},
		}
	}

	got, err := citedLines(nbt.Compound{keyDepartures: log})
	if err != nil {
		t.Fatalf("citedLines : %v", err)
	}
	want := append([]string(nil), uuids...)
	sort.Strings(want)
	if len(got) != len(want) {
		t.Fatalf("lignes citées = %d, attendu %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ordre = %v, attendu %v", got, want)
		}
	}
}
