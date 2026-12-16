package mods

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/model"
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
		ModNavigator: model.ModDeclared,
		ModElectro:   model.ModDeclared,
		ModRailways:  model.ModDeclared,
		ModCreate:    model.ModActive,
	}
	for id, state := range want {
		if got := StateOf(mods, id); got != state {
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
	for _, id := range []string{ModCreate, ModNavigator, ModRailways, ModElectro} {
		if got := StateOf(mods, id); got != model.ModActive {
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

	state, evidence := probeNavigator(dir)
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
		ModCreate:    "create_tracks.dat",
		ModNavigator: "TrainLines",
		ModRailways:  "railways:",
		ModElectro:   "electroenergetics_infrastructure.dat",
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
		ModCreate:    "6.0.10",
		ModNavigator: "1.21.1-beta-0.10.0-C6",
		"minecraft":  "1.21.1",
		"neoforge":   "21.1.264",
	}
	for _, m := range mods {
		if w, ok := want[m.ID]; ok && m.Version != w {
			t.Errorf("%s : version = %q, attendu %q", m.ID, m.Version, w)
		}
	}
}

// Un mod non déclaré est absent, et non une erreur : c'est le cas nominal d'une
// map qui ne l'installe pas, et l'orchestrateur doit pouvoir poser la question
// sans distinguer « pas trouvé » de « pas demandé ».
func TestStateOfUnknownModIsAbsent(t *testing.T) {
	mods := []model.Mod{{ID: ModCreate, State: model.ModActive}}
	if got := StateOf(mods, "inexistant"); got != model.ModAbsent {
		t.Errorf("état = %q, attendu %q", got, model.ModAbsent)
	}
	if IsActive(mods, "inexistant") {
		t.Error("un mod absent ne doit pas être actif")
	}
}

// IsActive distingue « actif » de « déclaré » : c'est le seul critère qui
// autorise l'orchestrateur à appeler un extracteur (contrat reader.Extractor).
// Un IsActive qui rendrait vrai sur « déclaré » ferait chercher des données
// inexistantes.
func TestIsActiveRejectsDeclared(t *testing.T) {
	mods := []model.Mod{
		{ID: ModCreate, State: model.ModActive},
		{ID: ModNavigator, State: model.ModDeclared},
		{ID: ModElectro, State: model.ModAbsent},
	}
	if !IsActive(mods, ModCreate) {
		t.Error("un mod actif doit être actif")
	}
	if IsActive(mods, ModNavigator) {
		t.Error("un mod déclaré sans données ne doit pas être actif")
	}
	if IsActive(mods, ModElectro) {
		t.Error("un mod absent ne doit pas être actif")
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
	if declared[ModCreate] == "" {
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
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "data"), 0o755); err != nil {
		t.Fatal(err)
	}

	for name, p := range map[string]probe{
		ModCreate:    probeCreate,
		ModNavigator: probeNavigator,
		ModRailways:  probeRailways,
		ModElectro:   probeElectro,
	} {
		state, evidence := p(dir)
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
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"create_tracks.dat", "createrailwaysnavigator_global_settings.nbt"} {
		if err := os.WriteFile(filepath.Join(dir, "data", f), []byte("pas du NBT"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if state, _ := probeCreate(dir); state != model.ModDeclared {
		t.Errorf("create = %q sur un fichier corrompu, attendu %q", state, model.ModDeclared)
	}
	if state, _ := probeNavigator(dir); state != model.ModDeclared {
		t.Errorf("navigator = %q sur un fichier corrompu, attendu %q", state, model.ModDeclared)
	}
}

// Electro Energetics se juge sur son fichier, mais un fichier vide n'est pas une
// donnée. Le cas est réel : un mod peut créer son fichier au premier chargement
// sans rien y écrire.
func TestElectroProbeRejectsEmptyFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "data", "electroenergetics_infrastructure.dat")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	state, evidence := probeElectro(dir)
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
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Un create_tracks.dat valide mais sans graphe, tel que Create l'écrit sur
	// une map neuve : enveloppe .dat correcte, RailGraphs vide.
	writeEmptyTracks(t, filepath.Join(dir, "data", "create_tracks.dat"))

	state, evidence := probeCreate(dir)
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
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeEmptyTracks(t, filepath.Join(dir, "data", "create_tracks.dat"))

	state, evidence := probeRailways(dir)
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
