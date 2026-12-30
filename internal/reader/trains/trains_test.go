package trains

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path/filepath"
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
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		t.Skip("extrait testdata/ absent : voir testdata/README.md")
	}
	return dir
}

// world reads a map once per run and serves the same result to every test.
//
// Comme dans tracks : le fichier fait 1,4 Mio et son décodage domine le coût
// d'un test. Aucun test n'écrit dans le World qu'il reçoit.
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

func carriageCount(w *model.World) int {
	n := 0
	for _, t := range w.Trains {
		n += len(t.Carriages)
	}
	return n
}

// R-04 : les volumes des deux maps, figés. Les relever ici fait de ce test le
// garde-fou de toute régression silencieuse — un extracteur qui perdrait une
// rame ou un wagon le dirait. Relevé le 17/12/2026, conforme à l'issue #8.
func TestReadVolumes(t *testing.T) {
	for _, c := range []struct {
		save              string
		trains, carriages int
	}{
		{"elderland", 3, 8},
		{"midway", 38, 207},
	} {
		t.Run(c.save, func(t *testing.T) {
			w := world(t, c.save)
			if len(w.Trains) != c.trains {
				t.Errorf("trains = %d, attendu %d", len(w.Trains), c.trains)
			}
			if got := carriageCount(w); got != c.carriages {
				t.Errorf("wagons = %d, attendu %d", got, c.carriages)
			}
		})
	}
}

// Chaque train porte un identifiant, et deux trains n'en partagent jamais un :
// c'est la clé primaire d'extrait_train, et un doublon ferait perdre une rame à
// l'insertion sans rien signaler.
func TestTrainUUIDsAreUniqueAndSet(t *testing.T) {
	for _, save := range []string{"elderland", "midway"} {
		w := world(t, save)
		seen := make(map[string]bool, len(w.Trains))
		for _, tr := range w.Trains {
			if tr.UUID == "" {
				t.Errorf("%s : un train sans identifiant", save)
			}
			if seen[tr.UUID] {
				t.Errorf("%s : identifiant en double %s", save, tr.UUID)
			}
			seen[tr.UUID] = true
		}
	}
}

// Les wagons sont numérotés par leur rang dans la liste, sans trou : c'est la
// seconde moitié de la clé primaire d'extrait_carriage, et rien dans le NBT ne
// porte ce rang.
func TestCarriagePositionsAreDense(t *testing.T) {
	for _, save := range []string{"elderland", "midway"} {
		w := world(t, save)
		for _, tr := range w.Trains {
			for i, c := range tr.Carriages {
				if c.Position != i {
					t.Errorf("%s : train %s, wagon de rang %d porte Position=%d", save, tr.UUID, i, c.Position)
				}
			}
		}
	}
}

// Le nom est écrit par Create comme un Component sérialisé, donc entre
// guillemets littéraux : la sauvegarde contient `"A"`. Les rendre tels quels
// afficherait les guillemets dans toute l'interface.
func TestTrainNamesAreUnquoted(t *testing.T) {
	w := world(t, "midway")
	named := 0
	for _, tr := range w.Trains {
		if tr.Name == "" {
			continue
		}
		named++
		if tr.Name[0] == '"' || tr.Name[len(tr.Name)-1] == '"' {
			t.Errorf("nom = %q, les guillemets du Component n'ont pas été retirés", tr.Name)
		}
	}
	if named == 0 {
		t.Fatal("aucun train nommé : le test ne vérifie rien")
	}
}

// L'électrification se juge sur le CONTENU des champs CEE* et jamais sur leur
// présence : Electro Energetics les écrit dans les trains de Create même sur
// une map qui ne l'utilise pas (F1 §7). Elderland en est la preuve — ses trois
// trains portent CEETrainSoundType et aucun n'est électrique.
func TestElectrificationIgnoresFieldPresence(t *testing.T) {
	elder := world(t, "elderland")
	for _, tr := range elder.Trains {
		if tr.Electric {
			t.Errorf("train %q d'Elderland donné électrique : les champs CEE* existent sans le mod", tr.Name)
		}
		if tr.PickupType != "" {
			t.Errorf("train %q d'Elderland porte un type de captage %q", tr.Name, tr.PickupType)
		}
	}

	// Midway, elle, utilise le mod. Relevé le 17/12/2026 : 29 trains motorisés,
	// dont 28 avec un capteur — tous à patin, le pantographe n'y est pas posé.
	mid := world(t, "midway")
	electric, shoes := 0, 0
	for _, tr := range mid.Trains {
		if tr.Electric {
			electric++
		}
		if tr.PickupType == model.PickupShoe {
			shoes++
		}
		if tr.PickupType != "" && !tr.Electric {
			t.Errorf("train %q a un captage sans être électrique", tr.Name)
		}
	}
	if electric != 29 {
		t.Errorf("trains électriques = %d, attendu 29", electric)
	}
	if shoes != 28 {
		t.Errorf("trains à patin = %d, attendu 28", shoes)
	}
}

// La conduite automatique se lit sur FrontBlazeConductor et BackBlazeConductor
// de Entity/Contraption : ces drapeaux n'existent pas au niveau de Carriages[].
func TestAutoDrivenComesFromBlazeConductors(t *testing.T) {
	w := world(t, "midway")
	auto := 0
	for _, tr := range w.Trains {
		if !tr.AutoDriven {
			continue
		}
		auto++
		// Un train conduit doit avoir au moins un wagon aux commandes.
		found := false
		for _, c := range tr.Carriages {
			if c.HasControls {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("train %q dit conduit sans aucun wagon aux commandes", tr.Name)
		}
	}
	if auto != 35 {
		t.Errorf("trains à conduite automatique = %d, attendu 35", auto)
	}
}

// Le graphe est facultatif : un train de Midway n'en déclare aucun, et la
// colonne extrait_train.graph_uuid est nullable avec ON DELETE SET NULL pour
// cette raison. Un extracteur qui échouerait là perdrait les 37 autres.
func TestTrainWithoutGraphIsKept(t *testing.T) {
	w := world(t, "midway")
	without := 0
	for _, tr := range w.Trains {
		if tr.GraphUUID == "" {
			without++
		}
	}
	if without != 1 {
		t.Errorf("trains sans graphe = %d, attendu 1", without)
	}
}

// Un train d'un seul wagon n'a aucun écart — il n'y a rien entre quoi mesurer —
// mais il a bien une longueur, celle de son empattement. Midway en a quatre.
// Exiger un espacement non nul partout ferait échouer la lecture sur eux.
func TestSingleCarriageTrainHasNoGapButHasLength(t *testing.T) {
	w := world(t, "midway")
	alone := 0
	for _, tr := range w.Trains {
		if len(tr.Carriages) != 1 {
			continue
		}
		alone++
		if tr.CarriageSpacing != 0 {
			t.Errorf("train %q d'un wagon : espacement = %.2f, attendu 0", tr.Name, tr.CarriageSpacing)
		}
		if tr.Length != tr.Carriages[0].Wheelbase {
			t.Errorf("train %q d'un wagon : longueur = %.0f, attendu son empattement %.0f",
				tr.Name, tr.Length, tr.Carriages[0].Wheelbase)
		}
	}
	if alone != 4 {
		t.Errorf("trains d'un seul wagon = %d, attendu 4", alone)
	}
}

// Tout train de plus d'un wagon a, lui, un espacement et une longueur non nuls.
func TestMultiCarriageTrainsHaveSpacingAndLength(t *testing.T) {
	for _, save := range []string{"elderland", "midway"} {
		w := world(t, save)
		for _, tr := range w.Trains {
			if len(tr.Carriages) < 2 {
				continue
			}
			if tr.CarriageSpacing == 0 {
				t.Errorf("%s : train %q a un espacement nul pour %d wagons", save, tr.Name, len(tr.Carriages))
			}
			if tr.Length == 0 {
				t.Errorf("%s : train %q a une longueur nulle", save, tr.Name)
			}
		}
	}
}

// L'extracteur respecte le contrat du module : c'est ce qui permet à
// l'orchestrateur de l'appeler comme les autres, sans recopie (D-20).
func TestExtractorSatisfiesTheContract(t *testing.T) {
	var _ reader.Extractor = Extractor{}

	// Les trains sont du Create nu. L'électrification dépend d'Electro
	// Energetics, mais exiger ce mod perdrait les trains d'une map sans lui.
	if got := (Extractor{}).RequiredMod(); got != "" {
		t.Errorf("RequiredMod = %q, attendu vide", got)
	}
}

// Plusieurs extracteurs remplissent le même World : celui-ci doit ajouter aux
// tranches, jamais les remplacer.
func TestExtractAppendsInsteadOfReplacing(t *testing.T) {
	dst := model.World{
		Trains: []model.Train{{UUID: "train-d-un-autre-extracteur"}},
		Graphs: []model.RailGraph{{UUID: "graphe-de-F4a"}},
	}
	if err := (Extractor{}).Extract(&reader.Save{Path: saveDir(t, "elderland")}, &dst); err != nil {
		t.Fatalf("Extract : %v", err)
	}
	if dst.Trains[0].UUID != "train-d-un-autre-extracteur" {
		t.Error("le train préexistant a été écrasé")
	}
	if len(dst.Trains) != 1+3 {
		t.Errorf("trains = %d, attendu 4 (1 préexistant + 3 d'Elderland)", len(dst.Trains))
	}
	// Un champ qu'il ne touche pas ne doit pas bouger.
	if len(dst.Graphs) != 1 {
		t.Errorf("graphes = %d, attendu 1 : l'extracteur des trains ne touche pas aux voies", len(dst.Graphs))
	}
}

// Une lecture qui échoue ne laisse rien dans le World : l'appelant qui ignore
// l'erreur travaillerait sinon sur une liste de trains amputée sans le savoir.
func TestFailedParseLeavesTheWorldUntouched(t *testing.T) {
	root := nbt.Compound{
		keyTrains: []any{
			nbt.Compound{"Id": []int32{1, 2, 3, 4}, "Name": "premier"},
			nbt.Compound{"Name": "sans identifiant"},
		},
	}
	var w model.World
	if err := parse(root, &w); err == nil {
		t.Fatal("aucune erreur sur un train sans identifiant")
	}
	if len(w.Trains) != 0 {
		t.Errorf("trains = %d après échec, attendu 0 : la lecture partielle a fuité", len(w.Trains))
	}
}

// Un fichier sans train se décode très bien : c'est l'état d'une map où aucune
// rame n'a été assemblée. Ce n'est pas une erreur de lecture.
func TestParseAcceptsNoTrains(t *testing.T) {
	var w model.World
	if err := parse(nbt.Compound{}, &w); err != nil {
		t.Fatalf("parse : %v", err)
	}
	if len(w.Trains) != 0 {
		t.Errorf("trains = %d, attendu 0", len(w.Trains))
	}
}

// Une entrée de train qui n'est pas un compound fait échouer la lecture plutôt
// que d'être sautée : un fichier dont la structure diffère de ce que l'outil
// attend doit se signaler, pas livrer une liste amputée qui passerait pour
// complète.
func TestParseFailsOnMalformedTrain(t *testing.T) {
	root := nbt.Compound{keyTrains: []any{"pas un compound"}}
	if err := parse(root, &model.World{}); err == nil {
		t.Fatal("aucune erreur sur une entrée de train mal formée")
	}
}

// R-07 : la règle absolue du projet. internal/reader a déjà un test global ;
// celui-ci la reprend autour de cet extracteur précis, pour que l'écriture
// accidentelle soit imputée au bon endroit.
func TestReadNeverModifiesTheSave(t *testing.T) {
	dir := saveDir(t, "elderland")
	before := fingerprint(t, dir)
	if _, err := Read(dir); err != nil {
		t.Fatalf("Read : %v", err)
	}
	after := fingerprint(t, dir)

	if len(before) == 0 {
		t.Fatal("aucun fichier empreinté : le test ne vérifie rien")
	}
	if len(before) != len(after) {
		t.Fatalf("fichiers = %d après lecture, %d avant", len(after), len(before))
	}
	for path, sum := range before {
		if after[path] != sum {
			t.Errorf("%s a changé pendant la lecture", path)
		}
	}
}

// fingerprint hashes every file of a directory tree.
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

// Les commandes se lisent sur FrontControls et BackControls de la contraption,
// aux deux extrémités : la plupart des rames de Midway ont leur poste avant sur
// le premier wagon et leur poste arrière sur le dernier.
func TestControlsAreReadFromBothEnds(t *testing.T) {
	w := world(t, "midway")
	withControls := 0
	for _, tr := range w.Trains {
		for _, c := range tr.Carriages {
			if c.HasControls {
				withControls++
			}
		}
	}
	// 40 à l'avant, 38 à l'arrière, 6 aux deux.
	if withControls != 72 {
		t.Errorf("wagons aux commandes = %d, attendu 72", withControls)
	}
}

// Un conducteur présent n'est pas un poste de conduite : les drapeaux de
// Carriages[] ne donnent ni les commandes ni la conduite automatique.
func TestCarriageConductorFlagsAreNotControls(t *testing.T) {
	train := nbt.Compound{keyCarriages: []any{
		nbt.Compound{"FrontConductor": int8(1), "BackConductor": int8(1)},
		nbt.Compound{keyEntity: nbt.Compound{keyContraption: nbt.Compound{"BackControls": int8(1)}}},
	}}
	cars, auto := parseCarriages(train)
	if cars[0].HasControls || auto {
		t.Errorf("conducteur seul : commandes = %v, conduite automatique = %v, attendu false et false",
			cars[0].HasControls, auto)
	}
	if !cars[1].HasControls {
		t.Error("BackControls de la contraption n'est pas lu")
	}
}

// L'espacement est l'écart ENTRE les wagons, lu dans le TAG_Int_Array
// CarriageSpacing, et non l'empattement d'un wagon.
//
// Le champ avait d'abord été cru vide : il était lu avec un accesseur de
// TAG_List, qui rend son défaut sans rien signaler sur un TAG_Int_Array.
// L'espacement stocké valait alors la moyenne des empattements — 9,33 là où la
// vérité est 3 — et la longueur des trains perdait tous les attelages.
func TestSpacingIsTheGapBetweenCarriages(t *testing.T) {
	for _, save := range []string{"elderland", "midway"} {
		w := world(t, save)
		for _, tr := range w.Trains {
			if len(tr.Carriages) < 2 {
				continue
			}
			// Les écarts relevés valent 3 à 5 sur les deux maps, les
			// empattements 5 à 17 : confondre les deux se voit tout de suite.
			if tr.CarriageSpacing < 2 || tr.CarriageSpacing > 6 {
				t.Errorf("%s : train %q a un espacement de %.2f, hors de la plage relevée 3 à 5",
					save, tr.Name, tr.CarriageSpacing)
			}
			// Et il ne doit surtout pas valoir la moyenne des empattements.
			var wheelbase float64
			for _, c := range tr.Carriages {
				wheelbase += c.Wheelbase
			}
			if mean := wheelbase / float64(len(tr.Carriages)); tr.CarriageSpacing == mean {
				t.Errorf("%s : train %q — espacement = %.2f, soit la moyenne des empattements",
					save, tr.Name, tr.CarriageSpacing)
			}
		}
	}
}

// La longueur d'un train est la somme des empattements ET des écarts entre
// wagons. Oublier les écarts sort 56 blocs pour un train de 6 wagons de Midway
// qui en mesure 71 — une sous-estimation de 21 %, directement répercutée sur
// les temps de parcours des lots 5 et 6.
func TestTrainLengthIncludesTheGaps(t *testing.T) {
	w := world(t, "midway")
	checked := 0
	for _, tr := range w.Trains {
		if len(tr.Carriages) < 2 {
			continue
		}
		var wheelbase float64
		for _, c := range tr.Carriages {
			wheelbase += c.Wheelbase
		}
		if tr.Length <= wheelbase {
			t.Errorf("train %q : longueur = %.0f pour %.0f d'empattements — les écarts manquent",
				tr.Name, tr.Length, wheelbase)
		}
		checked++
	}
	if checked == 0 {
		t.Fatal("aucun train de plus d'un wagon : le test ne vérifie rien")
	}
}

// CarriageSpacing porte N−1 écarts pour N wagons : c'est ce qui fait de lui
// l'écart entre wagons et non une mesure par wagon. L'invariant tient sur les
// 41 trains des deux maps, vérifié le 17/12/2026.
func TestGapCountIsOneLessThanCarriages(t *testing.T) {
	for _, save := range []string{"elderland", "midway"} {
		root, err := nbt.ReadDatFile(filepath.Join(saveDir(t, save), "data", "create_tracks.dat"))
		if err != nil {
			t.Fatalf("lecture : %v", err)
		}
		checked := 0
		for _, tv := range nbt.ListOrEmpty(root, keyTrains) {
			tr, ok := tv.(nbt.Compound)
			if !ok {
				continue
			}
			cars := len(nbt.ListOrEmpty(tr, keyCarriages))
			if cars == 0 {
				continue
			}
			if got := len(carriageGaps(tr)); got != cars-1 {
				t.Errorf("%s : %d wagons mais %d écarts, attendu %d", save, cars, got, cars-1)
			}
			checked++
		}
		if checked == 0 {
			t.Fatalf("%s : aucun train lu, le test ne vérifie rien", save)
		}
	}
}

// Le pantographe et le TypeID inconnu ne sont posés sur aucune des deux maps :
// seul un compound forgé les exerce. Ces deux branches portent des règles que la
// planification doit tenir — la caténaire est la contrainte la plus forte sur
// l'infrastructure, et un capteur non reconnu reste un capteur.
func TestPickupTypeRules(t *testing.T) {
	carriage := func(typeIDs ...string) nbt.Compound {
		pantographs := make([]any, 0, len(typeIDs))
		for _, id := range typeIDs {
			pantographs = append(pantographs, nbt.Compound{"TypeID": id})
		}
		return nbt.Compound{"CEEPantographs": pantographs}
	}
	train := func(carriages ...nbt.Compound) nbt.Compound {
		list := make([]any, 0, len(carriages))
		for _, c := range carriages {
			list = append(list, c)
		}
		return nbt.Compound{"Carriages": list}
	}

	const shoe = "electroenergetics:rail_contact_shoe"
	const pantograph = "electroenergetics:pantograph"

	cases := []struct {
		name  string
		train nbt.Compound
		want  model.PickupType
		any   bool
	}{
		{"aucun capteur", train(carriage()), "", false},
		{"patin seul", train(carriage(shoe)), model.PickupShoe, true},
		{"pantographe seul", train(carriage(pantograph)), model.PickupPantograph, true},
		// Le pantographe l'emporte quel que soit l'ordre des wagons : sans cette
		// règle, le résultat dépendrait de la place du wagon dans la rame.
		{"patin puis pantographe", train(carriage(shoe), carriage(pantograph)), model.PickupPantograph, true},
		{"pantographe puis patin", train(carriage(pantograph), carriage(shoe)), model.PickupPantograph, true},
		// Un type que le mod ajouterait plus tard : pas de type de captage, mais
		// le train capte bien du courant et reste électrifié.
		{"type inconnu", train(carriage("electroenergetics:futur")), "", true},
		{"inconnu puis patin", train(carriage("electroenergetics:futur", shoe)), model.PickupShoe, true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, any := pickupType(c.train)
			if got != c.want {
				t.Errorf("pickupType = %q, attendu %q", got, c.want)
			}
			if any != c.any {
				t.Errorf("présence de capteur = %v, attendu %v", any, c.any)
			}
			// Un capteur suffit à l'électrification, sans aucun moteur.
			if electrification(nil, any) != c.any {
				t.Errorf("electrification(sans moteur, %v) = %v", any, !c.any)
			}
		})
	}
}
