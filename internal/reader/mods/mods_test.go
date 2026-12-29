package mods

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/model"
)

// stateOf asks the question the way the orchestrator will.
//
// Le paquet mods ne porte pas d'accesseur à lui : la règle des trois états vit
// sur model.World (ModState/IsModActive), et la dupliquer ici créerait deux
// endroits à corriger le jour où elle change. Les tests interrogent donc le même
// chemin que le code de production.
func stateOf(mods []model.Mod, id string) model.ModState {
	return (&model.World{Mods: mods}).ModState(id)
}

// saveDir returns the frozen extract of a map, or skips.
func saveDir(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join("..", "..", "..", "testdata", name)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		t.Skip("extrait testdata/ absent : voir testdata/README.md")
	}
	return dir
}

// R-05 : sur Elderland, Navigator et Electro Energetics sont déclarés sans
// données. C'est le cas qui justifie à lui seul les trois états (E-03) : une
// détection à deux états les dirait présents et l'outil chercherait des lignes
// et une électrification qui n'existent pas.
func TestDetectElderland(t *testing.T) {
	mods, err := Detect(saveDir(t, "elderland"))
	if err != nil {
		t.Fatalf("Detect : %v", err)
	}

	if len(mods) != 28 {
		t.Errorf("mods relevés = %d, attendu 28", len(mods))
	}
	want := map[string]model.ModState{
		model.ModNavigator: model.ModDeclared,
		model.ModElectro:   model.ModDeclared,
		model.ModRailways:  model.ModDeclared,
		model.ModCreate:    model.ModActive,
	}
	for id, state := range want {
		if got := stateOf(mods, id); got != state {
			t.Errorf("%s = %q, attendu %q", id, got, state)
		}
	}
}

// R-06 : sur Midway, les mêmes mods sont actifs. Avec le test ci-dessus, c'est
// la paire qui compte : les deux maps déclarent les MÊMES 28 mods aux mêmes
// versions (vérifié le 16/12/2026), donc seul le contenu peut les distinguer.
// Un test sur une seule map passerait avec une détection qui ne regarde que
// level.dat.
func TestDetectMidway(t *testing.T) {
	mods, err := Detect(saveDir(t, "midway"))
	if err != nil {
		t.Fatalf("Detect : %v", err)
	}

	if len(mods) != 28 {
		t.Errorf("mods relevés = %d, attendu 28", len(mods))
	}
	for _, id := range []string{model.ModCreate, model.ModNavigator, model.ModRailways, model.ModElectro} {
		if got := stateOf(mods, id); got != model.ModActive {
			t.Errorf("%s = %q, attendu %q", id, got, model.ModActive)
		}
	}
}

// Les deux maps déclarent la même liste : c'est le constat qui fonde E-03, et
// le vérifier ici empêche qu'un futur extrait de testdata/ ne le périme en
// silence — auquel cas la paire de tests ci-dessus cesserait de prouver quoi que
// ce soit sans qu'aucun test n'échoue.
func TestBothSavesDeclareTheSameMods(t *testing.T) {
	a, err := Detect(saveDir(t, "elderland"))
	if err != nil {
		t.Fatalf("Detect elderland : %v", err)
	}
	b, err := Detect(saveDir(t, "midway"))
	if err != nil {
		t.Fatalf("Detect midway : %v", err)
	}
	if len(a) != len(b) {
		t.Fatalf("listes de tailles différentes : %d et %d", len(a), len(b))
	}
	for i := range a {
		if a[i].ID != b[i].ID || a[i].Version != b[i].Version {
			t.Errorf("entrée %d : %s@%s contre %s@%s",
				i, a[i].ID, a[i].Version, b[i].ID, b[i].Version)
		}
	}
}

// Navigator se juge sur TrainLines, pas sur la présence du fichier. Elderland
// est précisément le cas où les deux divergent : elle a les deux fichiers
// Navigator, 3 trains et un journal de départs, mais zéro ligne.
func TestNavigatorProbeIgnoresFilePresence(t *testing.T) {
	dir := saveDir(t, "elderland")
	path := filepath.Join(dir, "data", "createrailwaysnavigator_global_settings.nbt")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("le fichier Navigator doit exister pour que ce test ait un sens : %v", err)
	}

	state, evidence := probeNavigator(probed(dir))
	if state != model.ModDeclared {
		t.Errorf("état = %q, attendu %q malgré un fichier présent", state, model.ModDeclared)
	}
	if !strings.Contains(evidence, "TrainLines") {
		t.Errorf("justification = %q, attendu une mention de TrainLines", evidence)
	}
}

// La justification dit où l'on a regardé et ce qu'on y a trouvé. Sans elle,
// l'interface ne peut qu'asséner un état ; c'est la raison d'être de la colonne
// evidence du schéma.
func TestEvidenceNamesSourceAndFinding(t *testing.T) {
	mods, err := Detect(saveDir(t, "midway"))
	if err != nil {
		t.Fatalf("Detect : %v", err)
	}
	for _, m := range mods {
		if m.Evidence == "" {
			t.Errorf("%s : justification vide", m.ID)
		}
	}
	// Les mods sondés nomment leur fichier source ; les autres disent
	// explicitement qu'aucune donnée n'a été cherchée.
	cases := map[string]string{
		model.ModCreate:    "create_tracks.dat",
		model.ModNavigator: "TrainLines",
		model.ModRailways:  "railways:",
		model.ModElectro:   "electroenergetics_infrastructure.dat",
	}
	for id, want := range cases {
		var got string
		for _, m := range mods {
			if m.ID == id {
				got = m.Evidence
			}
		}
		if !strings.Contains(got, want) {
			t.Errorf("%s : justification = %q, attendu une mention de %q", id, got, want)
		}
	}
}

// Un mod hors périmètre reste « déclaré » : l'outil ne sait rien de ses données.
// Le dire évite de laisser croire qu'il a cherché et rien trouvé.
func TestUnprobedModStaysDeclared(t *testing.T) {
	mods, err := Detect(saveDir(t, "midway"))
	if err != nil {
		t.Fatalf("Detect : %v", err)
	}
	// copycats est déclaré par les deux maps et explicitement ignoré (CLAUDE.md).
	var found bool
	for _, m := range mods {
		if m.ID != "copycats" {
			continue
		}
		found = true
		if m.State != model.ModDeclared {
			t.Errorf("copycats = %q, attendu %q", m.State, model.ModDeclared)
		}
		if !strings.Contains(m.Evidence, "aucune donnée recherchée") {
			t.Errorf("justification = %q, attendu qu'elle dise qu'aucune donnée n'a été cherchée", m.Evidence)
		}
	}
	if !found {
		t.Error("copycats absent de la liste alors que la map le déclare")
	}
}

// L'ordre est stable d'une exécution à l'autre : la sortie finit dans un fichier
// projet et dans l'interface, où un ordre variable ferait croire à un changement
// de la map. Un parcours de map Go est volontairement aléatoire, donc seule une
// garantie explicite tient.
func TestDetectIsSortedByID(t *testing.T) {
	mods, err := Detect(saveDir(t, "midway"))
	if err != nil {
		t.Fatalf("Detect : %v", err)
	}
	for i := 1; i < len(mods); i++ {
		if mods[i-1].ID >= mods[i].ID {
			t.Fatalf("ordre rompu en %d : %q puis %q", i, mods[i-1].ID, mods[i].ID)
		}
	}
}

// Les versions sont relevées, pas seulement les identifiants : c'est ce qui
// permettra de signaler une map sauvegardée avec une version de mod que l'outil
// ne sait pas lire.
func TestDetectKeepsVersions(t *testing.T) {
	mods, err := Detect(saveDir(t, "elderland"))
	if err != nil {
		t.Fatalf("Detect : %v", err)
	}
	want := map[string]string{
		model.ModCreate:    "6.0.10",
		model.ModNavigator: "1.21.1-beta-0.10.0-C6",
		"minecraft":        "1.21.1",
		"neoforge":         "21.1.264",
	}
	for _, m := range mods {
		if w, ok := want[m.ID]; ok && m.Version != w {
			t.Errorf("%s : version = %q, attendu %q", m.ID, m.Version, w)
		}
	}
}

// level.dat n'a pas l'enveloppe des .dat de data/ : sa racine porte « Data » et
// « fml », pas « data ». Lire la sauvegarde avec le mauvais lecteur échouerait,
// et ce test est ce qui empêche la confusion de revenir.
func TestDetectReadsLevelDatWithoutEnvelope(t *testing.T) {
	declared, err := declaredMods(saveDir(t, "elderland"))
	if err != nil {
		t.Fatalf("declaredMods : %v", err)
	}
	if len(declared) != 28 {
		t.Errorf("mods déclarés = %d, attendu 28", len(declared))
	}
	if declared[model.ModCreate] == "" {
		t.Error("create absent ou sans version")
	}
}

// Une sauvegarde sans level.dat donne une erreur, pas une liste vide : une liste
// vide se confondrait avec « aucun mod » et l'outil conclurait à une map de
// Minecraft nu plutôt qu'à un chemin erroné.
func TestDetectFailsWithoutLevelDat(t *testing.T) {
	if _, err := Detect(t.TempDir()); err == nil {
		t.Fatal("aucune erreur sur une sauvegarde sans level.dat")
	}
}

// Un mod sondé dont la source est illisible reste « déclaré », et la
// justification dit pourquoi. Un échec dur ici bloquerait tout l'import pour un
// mod secondaire ; un passage silencieux à « actif » ferait lire des données
// absentes.
func TestProbeFallsBackToDeclaredOnUnreadableSource(t *testing.T) {
	dir := tempSave(t)

	// Itérer probes et non une table recopiée : une cinquième sonde ajoutée
	// demain est couverte d'office, là où une liste en double l'oublierait en
	// silence.
	for name, p := range probes {
		state, evidence := p(probed(dir))
		if state != model.ModDeclared {
			t.Errorf("%s : état = %q, attendu %q sur une source absente", name, state, model.ModDeclared)
		}
		if evidence == "" {
			t.Errorf("%s : justification vide", name)
		}
	}
}

// Un fichier présent mais corrompu n'est pas une preuve de données : le classer
// « actif » ferait lire un fichier illisible par l'extracteur suivant.
func TestProbeRejectsCorruptSource(t *testing.T) {
	dir := tempSave(t)
	// Toutes les sources que les sondes savent lire, corrompues d'un coup, pour
	// que la boucle sur probes vaille pour les quatre.
	for _, f := range []string{
		"create_tracks.dat",
		"createrailwaysnavigator_global_settings.nbt",
		"electroenergetics_infrastructure.dat",
	} {
		if err := os.WriteFile(filepath.Join(dir, "data", f), []byte("pas du NBT"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for name, p := range probes {
		state, _ := p(probed(dir))
		// Electro est la seule sonde qui ne décode pas sa source : elle juge sur
		// la taille du fichier, donc un contenu non vide la dit active. C'est
		// assumé — l'extracteur signalera l'illisibilité — mais il faut que le
		// test l'affirme plutôt que de passer la sonde sous silence, sinon un
		// changement de critère ne réveillerait personne.
		want := model.ModDeclared
		if name == model.ModElectro {
			want = model.ModActive
		}
		if state != want {
			t.Errorf("%s = %q sur un fichier corrompu, attendu %q", name, state, want)
		}
	}
}

// Electro Energetics se juge sur son fichier, mais un fichier vide n'est pas une
// donnée. Le cas est réel : un mod peut créer son fichier au premier chargement
// sans rien y écrire.
func TestElectroProbeRejectsEmptyFile(t *testing.T) {
	dir := tempSave(t)
	path := filepath.Join(dir, "data", "electroenergetics_infrastructure.dat")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	state, evidence := probeElectro(probed(dir))
	if state != model.ModDeclared {
		t.Errorf("état = %q sur un fichier vide, attendu %q", state, model.ModDeclared)
	}
	if !strings.Contains(evidence, "vide") {
		t.Errorf("justification = %q, attendu qu'elle dise le fichier vide", evidence)
	}
}

// Une map où Create est installé mais sans aucune voie posée : l'outil doit le
// dire plutôt que de lancer une extraction qui ne trouvera rien. Create est
// traité comme les autres mods justement pour que ce cas s'affiche comme un
// état, et non comme un import vide inexpliqué.
func TestCreateProbeRejectsEmptyNetwork(t *testing.T) {
	dir := tempSave(t)
	// Un create_tracks.dat valide mais sans graphe, tel que Create l'écrit sur
	// une map neuve : enveloppe .dat correcte, RailGraphs vide.
	writeEmptyTracks(t, filepath.Join(dir, "data", "create_tracks.dat"))

	state, evidence := probeCreate(probed(dir))
	if state != model.ModDeclared {
		t.Errorf("état = %q sans aucun graphe, attendu %q", state, model.ModDeclared)
	}
	if !strings.Contains(evidence, "aucun graphe") {
		t.Errorf("justification = %q, attendu qu'elle dise l'absence de graphe", evidence)
	}
}

// Steam 'n' Rails sur le même fichier sans graphe : pas de matériau, donc pas
// de données. Sans ce cas, une sonde qui ignorerait le résultat du parcours
// passerait inaperçue.
func TestRailwaysProbeRejectsEmptyNetwork(t *testing.T) {
	dir := tempSave(t)
	writeEmptyTracks(t, filepath.Join(dir, "data", "create_tracks.dat"))

	state, evidence := probeRailways(probed(dir))
	if state != model.ModDeclared {
		t.Errorf("état = %q sans aucun matériau, attendu %q", state, model.ModDeclared)
	}
	if !strings.Contains(evidence, "railways:") {
		t.Errorf("justification = %q, attendu une mention du domaine cherché", evidence)
	}
}

// Un level.dat lisible dont la liste de mods est vide n'est pas une map sans
// mod : NeoForge y inscrit toujours au moins minecraft et neoforge. Rendre une
// liste vide sans erreur ferait désactiver toutes les fonctions en silence.
func TestDetectRejectsEmptyModList(t *testing.T) {
	dir := t.TempDir()
	writeLevelDat(t, filepath.Join(dir, "level.dat"), nil)

	if _, err := Detect(dir); err == nil {
		t.Fatal("aucune erreur sur une liste de mods vide")
	}
}

// Une entrée sans ModId est ignorée plutôt que relevée sous un identifiant
// vide : une clé vide dans extrait_mod ne désignerait aucun mod et polluerait
// la table. Le cas vient d'une sauvegarde abîmée, pas des maps de test — d'où
// un level.dat fabriqué.
func TestDetectSkipsEntriesWithoutModID(t *testing.T) {
	dir := t.TempDir()
	writeLevelDat(t, filepath.Join(dir, "level.dat"), []modEntry{
		{id: "create", version: "6.0.10"},
		{id: "", version: "1.0"},
	})

	mods, err := Detect(dir)
	if err != nil {
		t.Fatalf("Detect : %v", err)
	}
	for _, m := range mods {
		if m.ID == "" {
			t.Error("une entrée sans ModId a été relevée sous un identifiant vide")
		}
	}
	if len(mods) != 1 {
		t.Errorf("mods relevés = %d, attendu 1 (l'entrée sans ModId écartée)", len(mods))
	}
}

// Une source absente doit le dire, et rien d'autre. Le paquet nbt enveloppe ses
// erreurs avec %w, donc os.IsNotExist n'y voit rien : avec lui, l'absence
// remontait comme « illisible : … » en traînant le chemin absolu de la machine
// et un texte d'erreur dans la langue du système, tous deux destinés à la
// colonne evidence puis à l'écran.
func TestAbsentSourceIsNotReportedAsUnreadable(t *testing.T) {
	dir := tempSave(t)
	for name, p := range probes {
		_, evidence := p(probed(dir))
		if strings.Contains(evidence, "illisible") {
			t.Errorf("%s : justification = %q, une source absente n'est pas illisible", name, evidence)
		}
		if !strings.Contains(evidence, "aucun") {
			t.Errorf("%s : justification = %q, attendu qu'elle dise l'absence", name, evidence)
		}
		// Un chemin absolu dans la justification trahit une erreur système
		// recopiée telle quelle : le répertoire temporaire du test ne doit pas
		// s'y retrouver.
		if strings.Contains(evidence, dir) {
			t.Errorf("%s : justification = %q, elle expose un chemin absolu", name, evidence)
		}
	}
}

// Le graphe Create est bidirectionnel : chaque tronçon est inscrit sur ses deux
// nœuds d'extrémité. Compter les rencontres annoncerait le double des voies
// réellement posées — 126 tieless là où Midway en a 63.
func TestRailwaysMaterialsAreNotCountedTwice(t *testing.T) {
	_, evidence := probeRailways(probed(saveDir(t, "midway")))
	for _, want := range []string{
		"railways:tieless (63)",
		"railways:blackstone_wide (10)",
		"railways:monorail (5)",
	} {
		if !strings.Contains(evidence, want) {
			t.Errorf("justification = %q, attendu qu'elle contienne %q", evidence, want)
		}
	}
	// Les comptes doublés, pour que le test échoue si la division saute.
	for _, unwanted := range []string{"(126)", "(20)", "(10)y"} {
		if strings.Contains(evidence, unwanted) {
			t.Errorf("justification = %q, elle contient le compte doublé %q", evidence, unwanted)
		}
	}
}

// Une liste de mods dont toutes les entrées sont abîmées donne une map vide : le
// même silence qu'une liste vide, et la même conclusion fausse — « map de
// Minecraft nu », donc toutes les fonctions désactivées sans un mot. La garde
// doit donc porter sur ce qui a été retenu, pas sur ce qui a été lu.
func TestDetectRefusesAModListWhereNoEntryIsUsable(t *testing.T) {
	dir := tempSave(t)
	// Des entrées présentes mais toutes sans ModId : len(entries) != 0 et
	// pourtant rien d'exploitable.
	writeLevelDat(t, filepath.Join(dir, "level.dat"), []modEntry{
		{id: "", version: "1.0"},
		{id: "", version: "2.0"},
	})
	if _, err := Detect(dir); err == nil {
		t.Fatal("Detect a réussi sur une liste de mods dont aucune entrée n'est exploitable")
	}
}

// Create et Steam 'n' Rails jugent tous deux sur create_tracks.dat : le fichier
// ne doit être décodé qu'une fois. Le partage est désormais celui de reader.Save,
// commun à la détection et à l'extraction. Le test compare les arbres rendus
// plutôt que de chronométrer, pour ne pas dépendre de la machine.
func TestTracksFileIsDecodedOnce(t *testing.T) {
	s := probed(saveDir(t, "midway"))

	first, err := s.Tracks()
	if err != nil {
		t.Fatalf("Tracks : %v", err)
	}
	second, err := s.Tracks()
	if err != nil {
		t.Fatalf("Tracks (2e appel) : %v", err)
	}
	// Deux décodages rendraient deux arbres distincts ; la mémoïsation rend le
	// même. Comparer les adresses des maps est exactement la question posée —
	// une égalité de contenu passerait aussi avec deux décodages.
	if reflect.ValueOf(first).Pointer() != reflect.ValueOf(second).Pointer() {
		t.Error("create_tracks.dat a été décodé deux fois : la mémoïsation de save.tracks ne joue plus")
	}

	// Et par la même porte que la production : les deux sondes qui s'en servent
	// doivent rester d'accord sur l'état qu'elles en tirent.
	if state, _ := probeCreate(s); state != model.ModActive {
		t.Errorf("create = %q après partage, attendu %q", state, model.ModActive)
	}
	if state, _ := probeRailways(s); state != model.ModActive {
		t.Errorf("railways = %q après partage, attendu %q", state, model.ModActive)
	}
}

// La vérification d'avant import ne décode pas data/ : sur Midway, où Create
// est actif, elle le dit seulement déclaré, en annonçant la recherche à l'import.
func TestDeclaredDoesNotProbe(t *testing.T) {
	mods, err := Declared(saveDir(t, "midway"))
	if err != nil {
		t.Fatalf("Declared : %v", err)
	}
	if len(mods) != 28 {
		t.Errorf("mods relevés = %d, attendu 28", len(mods))
	}
	for _, m := range mods {
		if m.State != model.ModDeclared {
			t.Errorf("%s = %q, attendu declared", m.ID, m.State)
		}
		if m.ID == model.ModCreate && !strings.Contains(m.Evidence, "à l'import") {
			t.Errorf("preuve de create = %q, attendu l'annonce de la recherche à l'import", m.Evidence)
		}
	}
}
