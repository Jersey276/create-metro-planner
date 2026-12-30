package tracks

import (
	"math"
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

// network reads a map once per run and serves the same result to every test.
//
// Treize tests lisaient chacun la même sauvegarde, soit treize décodages d'un
// fichier de 1,4 Mio : à eux seuls, environ 4 secondes des 7 que durait le
// paquet. Aucun test n'écrit dans le réseau qu'il reçoit.
//
// Read lui-même reste appelé directement par les tests qui éprouvent l'accès au
// disque (TestReadNeverModifiesTheSave, TestReadFailsWithoutFile) : ceux-là ne
// doivent surtout pas voir un résultat mémoïsé.
var networks sync.Map // nom de map -> *sync.Once + résultat

type cachedNetwork struct {
	once sync.Once
	net  *model.World
	err  error
}

func network(t *testing.T, name string) *model.World {
	t.Helper()
	dir := saveDir(t, name)
	v, _ := networks.LoadOrStore(name, &cachedNetwork{})
	c := v.(*cachedNetwork)
	c.once.Do(func() { c.net, c.err = Read(dir) })
	if c.err != nil {
		t.Fatalf("Read(%s) : %v", name, c.err)
	}
	return c.net
}

// R-03 : la petite map se lit entièrement. Les volumes sont ceux relevés le
// 16/12/2026 ; les figer fait de ce test le garde-fou de toute régression
// silencieuse de l'extraction — un extracteur qui perdrait un graphe ou une
// catégorie de points le dirait ici.
func TestReadElderland(t *testing.T) {
	n := network(t, "elderland")
	assertCounts(t, n, counts{
		dimensions: 1, graphs: 2, stations: 9, signals: 18, blocks: 61,
		// 1 062 connexions, soit 531 tronçons après dédoublonnage.
		edges: 531,
	})
}

// R-04 : la grande map (1,45 Mo) se lit sans erreur ni saturation mémoire.
func TestReadMidway(t *testing.T) {
	n := network(t, "midway")
	assertCounts(t, n, counts{
		dimensions: 1, graphs: 22, stations: 113, signals: 227, blocks: 3334,
		// 12 346 connexions, soit 6 173 tronçons après dédoublonnage.
		edges: 6173,
	})
}

type counts struct{ dimensions, graphs, stations, edges, signals, blocks int }

func assertCounts(t *testing.T, n *model.World, want counts) {
	t.Helper()
	got := counts{
		dimensions: len(n.Dimensions), graphs: len(n.Graphs), stations: len(n.Stations),
		edges: len(n.Edges), signals: len(n.Signals), blocks: len(n.SignalBlocks),
	}
	if got != want {
		t.Errorf("relevé = %+v, attendu %+v", got, want)
	}
}

// Le dédoublonnage est ce qui sépare « nombre de connexions » de « métrage de
// voie ». Un graphe Create est bidirectionnel : sans lui, le réseau serait
// compté deux fois et toute planification fondée sur la longueur de voie serait
// fausse d'un facteur deux.
//
// Le test ne compare pas à un nombre figé mais vérifie la propriété : aucun
// couple d'extrémités n'apparaît deux fois, dans un sens ou dans l'autre.
func TestEdgesAreNotCountedTwice(t *testing.T) {
	for _, m := range []string{"elderland", "midway"} {
		t.Run(m, func(t *testing.T) {
			n := network(t, m)
			seen := map[edgeKey]model.TrackEdge{}
			for _, e := range n.Edges {
				k := newEdgeKey(e.From, e.To)
				if prev, dup := seen[k]; dup {
					t.Fatalf("tronçon en double : %v→%v et %v→%v",
						prev.From, prev.To, e.From, e.To)
				}
				seen[k] = e
			}
			if len(n.Edges) == 0 {
				t.Fatal("aucun tronçon : le test ne vérifie rien")
			}
		})
	}
}

// Le piège central de F4a : sur Elderland, huit gares sur neuf portent un
// BlockEntityPos à [0 0 0] dans le fichier. Sans repli, huit gares sur neuf
// seraient situées à l'origine du monde — et comme [0 0 0] est une position
// valide, rien ne signalerait l'erreur.
func TestStationPositionFallsBackToEdge(t *testing.T) {
	n := network(t, "elderland")
	if len(n.Stations) == 0 {
		t.Fatal("aucune gare : le test ne vérifie rien")
	}
	for _, s := range n.Stations {
		if isOrigin(s.BlockPos) {
			t.Errorf("gare %q située à l'origine : le repli sur Edge n'a pas joué", s.Name)
		}
	}
}

// Sur Midway toutes les gares ont leur BlockEntityPos : le repli ne doit alors
// RIEN changer. Sans ce test, un repli trop zélé — qui préférerait toujours
// l'Edge — passerait inaperçu, et les 113 gares seraient placées sur la voie au
// lieu de leur bloc.
func TestStationPositionPrefersBlockEntityPos(t *testing.T) {
	dir := saveDir(t, "midway")
	n, err := Read(dir)
	if err != nil {
		t.Fatalf("Read : %v", err)
	}

	root, err := nbt.ReadDatFile(filepath.Join(dir, "data", "create_tracks.dat"))
	if err != nil {
		t.Fatalf("lecture directe : %v", err)
	}
	raw := map[string]model.Position{}
	for _, gv := range nbt.ListOrEmpty(root, keyGraphs) {
		g, ok := gv.(nbt.Compound)
		if !ok {
			continue
		}
		for _, p := range pointsOfKind(g, pointStation) {
			uuid, err := nbt.GetUUID(p, "Id")
			if err != nil {
				continue
			}
			if pos, ok := intArrayPos(p, "BlockEntityDimension", "BlockEntityPos"); ok {
				raw[uuid] = pos
			}
		}
	}

	checked := 0
	for _, s := range n.Stations {
		want, ok := raw[s.UUID]
		if !ok || isOrigin(want) {
			continue
		}
		if s.BlockPos != want {
			t.Errorf("gare %q : position = %v, attendu le BlockEntityPos %v", s.Name, s.BlockPos, want)
		}
		checked++
	}
	if checked != 113 {
		t.Errorf("gares vérifiées = %d, attendu 113 : le test ne couvre pas ce qu'il prétend", checked)
	}
}

// Le groupe de signal se lit dans SignalGroup, et non dans PassiveGroup comme
// l'annonçait l'issue #7. Relevé du 16/12/2026 : sur Midway, SignalGroup est
// présent sur 11 304 connexions et PassiveGroup sur 590, et les deux clés ne
// coexistent JAMAIS. Lire la mauvaise clé perdrait 95 % des rattachements.
func TestSignalGroupPrefersActiveGroup(t *testing.T) {
	dir := saveDir(t, "midway")
	root, err := nbt.ReadDatFile(filepath.Join(dir, "data", "create_tracks.dat"))
	if err != nil {
		t.Fatalf("lecture : %v", err)
	}

	var withActive, withPassive, withBoth int
	for _, gv := range nbt.ListOrEmpty(root, keyGraphs) {
		g, ok := gv.(nbt.Compound)
		if !ok {
			continue
		}
		for _, nv := range nbt.ListOrEmpty(g, "Nodes") {
			node, ok := nv.(nbt.Compound)
			if !ok {
				continue
			}
			for _, cv := range nbt.ListOrEmpty(node, "Connections") {
				conn, ok := cv.(nbt.Compound)
				if !ok {
					continue
				}
				s, err := nbt.GetCompound(conn, "EdgeData", "Signals")
				if err != nil {
					continue
				}
				a, p := nbt.Has(s, "SignalGroup"), nbt.Has(s, "PassiveGroup")
				switch {
				case a && p:
					withBoth++
				case a:
					withActive++
				case p:
					withPassive++
				}
			}
		}
	}
	if withBoth != 0 {
		t.Errorf("%d connexions portent les deux clés : le repli devient ambigu", withBoth)
	}
	if withActive <= withPassive {
		t.Errorf("SignalGroup=%d et PassiveGroup=%d : SignalGroup n'est plus la clé majoritaire",
			withActive, withPassive)
	}

	n, err := Read(dir)
	if err != nil {
		t.Fatalf("Read : %v", err)
	}
	var withGroup int
	for _, e := range n.Edges {
		if e.SignalGroup != "" {
			withGroup++
		}
	}
	// Au moins les quatre cinquièmes des tronçons doivent être rattachés : lire
	// PassiveGroup seul en rattacherait moins d'un vingtième.
	if min := len(n.Edges) * 4 / 5; withGroup < min {
		t.Errorf("tronçons avec groupe = %d sur %d, attendu au moins %d",
			withGroup, len(n.Edges), min)
	}
}

// Les tronçons sont lus avec leurs deux extrémités. Une connexion ne porte que
// l'index du nœud visé : sans la résolution, chaque tronçon n'aurait qu'un bout
// et sa longueur serait la distance à l'origine du monde.
func TestEdgesHaveBothEnds(t *testing.T) {
	n := network(t, "midway")
	// La longueur et non l'égalité des positions : celles-ci sont arrondies au
	// bloc, donc deux nœuds distants d'un demi-bloc sont égaux une fois
	// convertis alors que le tronçon qui les relie mesure bien 0,5. La longueur
	// est calculée avant l'arrondi, c'est donc elle qui dit si l'extrémité a été
	// résolue : non résolue, elle vaudrait la distance à l'origine du monde.
	zero := 0
	for _, e := range n.Edges {
		if e.Length == 0 {
			zero++
		}
	}
	// Compter plutôt que s'arrêter au premier : un seul tronçon nul et la
	// moitié du réseau ne se soignent pas de la même façon.
	if zero != 0 {
		t.Errorf("%d tronçons de longueur nulle sur %d : des extrémités n'ont pas été résolues", zero, len(n.Edges))
	}
}

// Les matériaux sont relevés : c'est d'eux que se déduit l'écartement (L-05), et
// c'est aussi la seule trace de Steam 'n' Rails (F2).
func TestEdgesCarryMaterial(t *testing.T) {
	n := network(t, "midway")
	found := map[string]int{}
	for _, e := range n.Edges {
		found[e.Material]++
	}
	if found[""] != 0 {
		t.Errorf("%d tronçons sans matériau", found[""])
	}
	for _, want := range []string{"create:andesite", "railways:monorail", "railways:tieless", "railways:blackstone_wide"} {
		if found[want] == 0 {
			t.Errorf("matériau %q absent du relevé, alors que la map en porte", want)
		}
	}
}

// Chaque gare, signal et canton est rattaché à son graphe, sauf les cantons qui
// n'en déclarent pas. Un rattachement perdu rendrait la table inexploitable :
// extrait_track_edge.graph_uuid est NOT NULL dans le schéma.
func TestEveryEdgeBelongsToAGraph(t *testing.T) {
	n := network(t, "midway")
	known := map[string]bool{}
	for _, g := range n.Graphs {
		known[g.UUID] = true
	}
	for _, e := range n.Edges {
		if !known[e.GraphUUID] {
			t.Fatalf("tronçon rattaché au graphe inconnu %q", e.GraphUUID)
		}
	}
	for _, s := range n.Stations {
		if !known[s.GraphUUID] {
			t.Fatalf("gare %q rattachée au graphe inconnu %q", s.Name, s.GraphUUID)
		}
	}
	for _, s := range n.Signals {
		if !known[s.GraphUUID] {
			t.Fatalf("signal rattaché au graphe inconnu %q", s.GraphUUID)
		}
	}
}

// Les identifiants sont uniques : ce sont les clés primaires du schéma. Vérifié
// sur les maps le 16/12/2026 (0 doublon sur 113 gares, 227 signaux, 3 334
// cantons), mais c'est au code de le garantir — un UUID mal décodé produirait
// des collisions que seul un INSERT révélerait, trop tard.
func TestIdentifiersAreUnique(t *testing.T) {
	n := network(t, "midway")
	uniq := func(what string, ids []string) {
		t.Helper()
		seen := map[string]bool{}
		for _, id := range ids {
			if id == "" {
				t.Errorf("%s : identifiant vide", what)
				continue
			}
			if seen[id] {
				t.Errorf("%s : identifiant en double %q", what, id)
			}
			seen[id] = true
		}
		if len(seen) == 0 {
			t.Errorf("%s : aucun identifiant, le test ne vérifie rien", what)
		}
	}
	var g, s, sg, b []string
	for _, x := range n.Graphs {
		g = append(g, x.UUID)
	}
	for _, x := range n.Stations {
		s = append(s, x.UUID)
	}
	for _, x := range n.Signals {
		sg = append(sg, x.UUID)
	}
	for _, x := range n.SignalBlocks {
		b = append(b, x.UUID)
	}
	uniq("graphes", g)
	uniq("gares", s)
	uniq("signaux", sg)
	uniq("cantons", b)
}

// La palette de dimensions est indispensable : les positions y réfèrent par
// index. La lire dans l'ordre du fichier est ce qui rend l'index exact — un tri
// ou un parcours de map la casserait silencieusement.
func TestDimensionPaletteKeepsFileOrder(t *testing.T) {
	n := network(t, "midway")
	if len(n.Dimensions) != 1 {
		t.Fatalf("dimensions = %d, attendu 1", len(n.Dimensions))
	}
	if n.Dimensions[0].Idx != 0 || n.Dimensions[0].Name != "minecraft:overworld" {
		t.Errorf("dimension = %+v, attendu {0 minecraft:overworld}", n.Dimensions[0])
	}
}

// R-07 : la règle absolue du projet. Le test global de internal/reader prend
// l'empreinte de la sauvegarde ; celui-ci la reprend autour de cet extracteur
// précis, pour que l'écriture accidentelle soit imputée au bon endroit.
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
	for path, sum := range before {
		if after[path] != sum {
			t.Errorf("FICHIER MODIFIÉ : %s", path)
		}
	}
}

// Une sauvegarde sans create_tracks.dat donne une erreur, pas un réseau vide :
// un réseau vide se confondrait avec une map sans voies et l'outil conclurait à
// un réseau inexistant plutôt qu'à un chemin erroné.
func TestReadFailsWithoutFile(t *testing.T) {
	if _, err := Read(t.TempDir()); err == nil {
		t.Fatal("aucune erreur sur une sauvegarde sans create_tracks.dat")
	}
}

// Les noms de gare sont relevés : sans eux, un quai n'est identifiable que par
// son UUID, et tout l'outil — groupes de gares, lignes, tableaux — perd son
// vocabulaire. Les deux maps portent des noms distincts, dont le nom par défaut
// « Track Station » qu'un joueur n'a pas renommé.
func TestStationsCarryNames(t *testing.T) {
	for _, m := range []string{"elderland", "midway"} {
		t.Run(m, func(t *testing.T) {
			n := network(t, m)
			if len(n.Stations) == 0 {
				t.Fatal("aucune gare : le test ne vérifie rien")
			}
			distinct := map[string]bool{}
			for _, s := range n.Stations {
				if s.Name == "" {
					t.Errorf("gare %s sans nom", s.UUID)
				}
				distinct[s.Name] = true
			}
			// Des noms tous identiques trahiraient un champ constant plutôt que
			// lu — le cas que la mutation « nom perdu » produit.
			if len(distinct) < 2 {
				t.Errorf("noms distincts = %d, attendu plusieurs : le champ semble constant", len(distinct))
			}
		})
	}
}

// Un graphe dont l'identifiant est illisible fait échouer la lecture, et ne
// rattache pas tout le réseau à un graphe d'identifiant vide. Le schéma a
// extrait_track_edge.graph_uuid en NOT NULL : un UUID vide y passerait et
// produirait un graphe fantôme portant des milliers de tronçons.
func TestReadFailsOnGraphWithoutID(t *testing.T) {
	root := nbt.Compound{
		keyGraphs: []any{
			nbt.Compound{"Color": int32(1)}, // pas d'Id
		},
	}
	if err := parse(root, &model.World{}); err == nil {
		t.Fatal("aucune erreur sur un graphe sans identifiant")
	}
}

// Un fichier sans graphe se décode très bien : c'est l'état d'une map où aucune
// voie n'a été posée. Ce n'est pas une erreur de lecture — la détection des mods
// (F2) le signale déjà comme « déclaré » — mais le réseau doit être vide, pas
// nul, pour que l'appelant puisse le parcourir sans précaution.
func TestParseAcceptsEmptyNetwork(t *testing.T) {
	var n model.World
	if err := parse(nbt.Compound{}, &n); err != nil {
		t.Fatalf("parse : %v", err)
	}
	if len(n.Graphs) != 0 || len(n.Edges) != 0 || len(n.Stations) != 0 {
		t.Errorf("réseau non vide : %+v", n)
	}
}

// Une entrée de graphe qui n'est pas un compound fait échouer la lecture plutôt
// que d'être sautée : un fichier dont la structure diffère de ce que l'outil
// attend doit se signaler, pas livrer un réseau amputé qui passerait pour
// complet.
func TestReadFailsOnMalformedGraph(t *testing.T) {
	root := nbt.Compound{keyGraphs: []any{"pas un compound"}}
	if err := parse(root, &model.World{}); err == nil {
		t.Fatal("aucune erreur sur une entrée de graphe mal formée")
	}
}

// Trois champs que l'extraction relève et qu'aucun volume ne protège : le type
// d'un signal, la couleur d'un graphe, le drapeau d'assemblage d'une gare. Un
// champ constant passerait tous les tests de comptage ; seule la confrontation
// à la valeur du fichier le détecte.
func TestSignalsCarryTheirType(t *testing.T) {
	n := network(t, "midway")
	kinds := map[string]int{}
	for _, s := range n.Signals {
		kinds[s.Kind]++
	}
	// Relevé du 16/12/2026 sur le sens 1 : 183 ENTRY_SIGNAL et 44 CROSS_SIGNAL.
	// Les deux types doivent apparaître — un champ vidé ou figé n'en aurait
	// qu'un seul.
	for _, want := range []string{"ENTRY_SIGNAL", "CROSS_SIGNAL"} {
		if kinds[want] == 0 {
			t.Errorf("aucun signal de type %q, alors que la map en porte", want)
		}
	}
	if kinds[""] != 0 {
		t.Errorf("%d signaux sans type", kinds[""])
	}
}

// La couleur d'un graphe est celle du graphe, pas celle d'une ligne (lacune
// L-03) : elle sert à distinguer les graphes à l'œil dans l'interface. Perdue,
// 22 graphes deviennent indiscernables.
func TestGraphsCarryTheirColor(t *testing.T) {
	n := network(t, "midway")
	distinct := map[int]bool{}
	for _, g := range n.Graphs {
		distinct[g.Color] = true
	}
	if len(distinct) < 2 {
		t.Errorf("couleurs distinctes = %d sur %d graphes : le champ semble constant",
			len(distinct), len(n.Graphs))
	}
}

// Le drapeau d'assemblage dit qu'un train est en cours de montage à ce quai.
// C'est un état transitoire du jeu, et le relever permet d'expliquer pourquoi un
// quai paraît occupé sans train. Les deux maps l'ont à faux partout, d'où un cas
// construit : sans lui, un champ figé à faux passerait inaperçu.
func TestStationAssemblingFlagIsRead(t *testing.T) {
	g := nbt.Compound{
		"Id": []int32{1, 2, 3, 4},
		"Points": nbt.Compound{
			pointStation: []any{
				nbt.Compound{
					"Id":         []int32{5, 6, 7, 8},
					"Name":       "en assemblage",
					"Assembling": int8(1),
				},
				nbt.Compound{
					"Id":         []int32{9, 10, 11, 12},
					"Name":       "au repos",
					"Assembling": int8(0),
				},
			},
		},
	}
	stations := parseStations(g, "graphe")
	if len(stations) != 2 {
		t.Fatalf("gares = %d, attendu 2", len(stations))
	}
	byName := map[string]bool{}
	for _, s := range stations {
		byName[s.Name] = s.Assembling
	}
	if !byName["en assemblage"] {
		t.Error("le drapeau d'assemblage n'a pas été relevé")
	}
	if byName["au repos"] {
		t.Error("le drapeau d'assemblage a été relevé à tort")
	}
}

// Les deux sens d'un signal sont relevés. Ce n'est pas une précaution
// théorique : mesuré le 16/12/2026, **85 signaux sur 227** portent un type
// différent de chaque côté sur Midway (5 sur 18 sur Elderland). N'en garder
// qu'un perdrait plus d'un tiers de l'information de type.
func TestSignalsCarryBothDirections(t *testing.T) {
	cases := map[string]struct{ total, differing int }{
		"elderland": {total: 18, differing: 5},
		"midway":    {total: 227, differing: 85},
	}
	for m, want := range cases {
		t.Run(m, func(t *testing.T) {
			n := network(t, m)
			if len(n.Signals) != want.total {
				t.Fatalf("signaux = %d, attendu %d", len(n.Signals), want.total)
			}
			var differing int
			for _, s := range n.Signals {
				if s.KindReverse == "" {
					t.Errorf("signal %s sans type en sens 2", s.UUID)
				}
				if s.Kind != s.KindReverse {
					differing++
				}
			}
			// Le compte exact : un sens 2 recopié du sens 1 — ou lu sous la
			// mauvaise clé — donnerait zéro, et un champ vidé donnerait tout.
			if differing != want.differing {
				t.Errorf("signaux aux deux sens différents = %d, attendu %d",
					differing, want.differing)
			}
		})
	}
}

// Chaque côté d'un signal protège un canton différent : les deux groupes sont
// renseignés et toujours distincts sur les deux maps. Ne relever que Group1
// perdrait la moitié des rattachements aux cantons.
func TestSignalsCarryBothGroups(t *testing.T) {
	for _, m := range []string{"elderland", "midway"} {
		t.Run(m, func(t *testing.T) {
			n := network(t, m)
			if len(n.Signals) == 0 {
				t.Fatal("aucun signal : le test ne vérifie rien")
			}
			for _, s := range n.Signals {
				if s.Group == "" {
					t.Errorf("signal %s sans groupe en sens 1", s.UUID)
				}
				if s.GroupReverse == "" {
					t.Errorf("signal %s sans groupe en sens 2", s.UUID)
				}
				if s.Group == s.GroupReverse {
					t.Errorf("signal %s : les deux sens pointent le même groupe %s",
						s.UUID, s.Group)
				}
			}
		})
	}
}

// Un signal dont un côté est inutilisé reste lisible : son groupe manquant rend
// une chaîne vide, et non une erreur qui ferait échouer la lecture du réseau
// entier. Les maps de test n'en portent aucun, d'où ce cas construit.
func TestSignalWithOneUnusedSide(t *testing.T) {
	g := nbt.Compound{
		"Id": []int32{1, 2, 3, 4},
		"Points": nbt.Compound{
			pointSignal: []any{
				nbt.Compound{
					"Id":     []int32{5, 6, 7, 8},
					"Type1":  "ENTRY_SIGNAL",
					"Group1": []int32{9, 10, 11, 12},
					// Pas de Type2 ni de Group2 : côté inutilisé.
				},
			},
		},
	}
	signals := parseSignals(g, "graphe")
	if len(signals) != 1 {
		t.Fatalf("signaux = %d, attendu 1", len(signals))
	}
	s := signals[0]
	if s.Kind != "ENTRY_SIGNAL" || s.Group == "" {
		t.Errorf("sens 1 = %q/%q, attendu renseigné", s.Kind, s.Group)
	}
	if s.KindReverse != "" || s.GroupReverse != "" {
		t.Errorf("sens 2 = %q/%q, attendu vide", s.KindReverse, s.GroupReverse)
	}
}

// Create stocke les positions de nœuds en demi-blocs : son constructeur fait
// « Math.round(x * 2) » sur X et Z et « floor(y) * 2 » sur Y, et getLocation()
// reconvertit en divisant par 2 (TrackNodeLocation.java, mc1.21.1/dev). Sans la
// conversion, toute longueur sortait au double — le réseau de Midway à 185 479
// blocs au lieu de 92 740 — et les lots 5 et 6 calculaient des temps de parcours
// deux fois trop longs.
//
// Le test ancre l'unité sur deux faits indépendants : le total du réseau, et une
// gare dont le BlockEntityPos donne la vérité terrain.
func TestPositionsAreInBlocksNotHalfBlocks(t *testing.T) {
	n := network(t, "midway")

	total := 0.0
	shortest := math.Inf(1)
	for _, e := range n.Edges {
		total += e.Length
		if e.Length < shortest {
			shortest = e.Length
		}
	}
	// Relevé le 17/12/2026. La borne est large : ce qu'on vérifie est l'ordre de
	// grandeur, pas une valeur au bloc près — le double (185 479) la franchit.
	if total < 92_000 || total > 93_500 {
		t.Errorf("longueur du réseau = %.1f blocs, attendu ~92 740 (le double signalerait des demi-blocs non convertis)", total)
	}
	// Une voie de Create ne mesure pas moins d'un demi-bloc ; en demi-blocs non
	// convertis, le plus court sortirait à 1,000.
	if shortest != 0.5 {
		t.Errorf("plus court tronçon = %.3f, attendu 0,5 bloc", shortest)
	}

	// Vérité terrain : BlockEntityPos est un BlockPos Minecraft, déjà en blocs.
	// Il ne doit donc PAS avoir été divisé.
	var found bool
	for _, s := range n.Stations {
		if s.Name != "Union Station F2" {
			continue
		}
		found = true
		if want := (model.Position{X: 735, Y: 30, Z: 2651}); s.BlockPos != want {
			t.Errorf("gare %q = %v, attendu %v : un BlockEntityPos ne se convertit pas", s.Name, s.BlockPos, want)
		}
	}
	if !found {
		t.Fatal("gare « Union Station F2 » introuvable : le relevé du 17/12/2026 ne vaut plus")
	}
}

// Un signal a deux positions : le point sur la voie et le bloc réellement posé.
// Les confondre ferait ouvrir la mauvaise région au lot 6 — mesuré le
// 17/12/2026 sur Midway, l'écart va de 4 à 12 blocs dans les cas courants, et
// 12 des 264 tuiles tombent dans une autre région que le point de voie.
func TestSignalsCarryTheBlockPositionTheyWereBuiltAt(t *testing.T) {
	n := network(t, "midway")

	withTile, differing := 0, 0
	for _, s := range n.Signals {
		if isOrigin(s.TilePos) {
			continue
		}
		withTile++
		if s.TilePos != s.BlockPos {
			differing++
		}
	}
	// Relevé du 17/12/2026 : 219 des 227 signaux portent une tuile située ;
	// les 8 autres n'ont que des tuiles à l'origine.
	if withTile != 219 {
		t.Errorf("signaux avec TilePos = %d, attendu 219", withTile)
	}
	// Si TilePos recopiait BlockPos, le champ ne servirait à rien.
	if differing != withTile {
		t.Errorf("%d signaux sur %d ont TilePos == BlockPos : la tuile n'est pas lue", withTile-differing, withTile)
	}
}

// Elderland écrit ses tuiles de signal à [0 0 0], le même défaut que les
// BlockEntityPos de ses gares (P-01). Les relever telles quelles placerait les
// 18 signaux à l'origine du monde ; la position sur la voie reste disponible.
func TestSignalTileAtOriginIsRejected(t *testing.T) {
	n := network(t, "elderland")
	for _, s := range n.Signals {
		if !isOrigin(s.TilePos) {
			t.Errorf("signal %s : TilePos = %v, attendu l'origine sur Elderland", s.UUID, s.TilePos)
		}
		if isOrigin(s.BlockPos) {
			t.Errorf("signal %s : BlockPos vaut l'origine, la position de voie devait rester", s.UUID)
		}
	}
}

// L'extracteur respecte le contrat du module : c'est ce qui permet à
// l'orchestrateur de l'appeler comme les autres, sans recopie intermédiaire.
func TestExtractorSatisfiesTheContract(t *testing.T) {
	var _ reader.Extractor = Extractor{}

	// Les voies sont du Create nu : aucun mod requis, donc toujours appelable.
	if got := (Extractor{}).RequiredMod(); got != "" {
		t.Errorf("RequiredMod = %q, attendu vide : les voies ne dépendent d'aucun mod", got)
	}
}

// Plusieurs extracteurs remplissent le même World : celui-ci doit ajouter aux
// tranches, jamais les remplacer. Une affectation ferait disparaître sans bruit
// ce que F4b, F5 ou F6 y auront déjà mis.
func TestExtractAppendsInsteadOfReplacing(t *testing.T) {
	dir := saveDir(t, "elderland")

	// Un World déjà peuplé par un autre extracteur.
	dst := model.World{
		Graphs:   []model.RailGraph{{UUID: "graphe-d-un-autre-extracteur"}},
		Stations: []model.Station{{UUID: "gare-d-un-autre-extracteur"}},
		Trains:   []model.Train{{UUID: "train-de-F4b"}},
	}
	if err := (Extractor{}).Extract(&reader.Save{Path: dir}, &dst); err != nil {
		t.Fatalf("Extract : %v", err)
	}

	if dst.Graphs[0].UUID != "graphe-d-un-autre-extracteur" {
		t.Error("le graphe préexistant a été écrasé")
	}
	if dst.Stations[0].UUID != "gare-d-un-autre-extracteur" {
		t.Error("la gare préexistante a été écrasée")
	}
	// Un champ qu'il ne touche pas ne doit pas bouger non plus.
	if len(dst.Trains) != 1 {
		t.Errorf("trains = %d, attendu 1 : l'extracteur des voies ne touche pas aux trains", len(dst.Trains))
	}
	// Et il a bien ajouté les siens par-dessus : 2 graphes sur Elderland.
	if len(dst.Graphs) != 1+2 {
		t.Errorf("graphes = %d, attendu 3 (1 préexistant + 2 d'Elderland)", len(dst.Graphs))
	}
}

// Une lecture qui échoue ne doit rien laisser dans le World : l'appelant qui
// ignore l'erreur travaillerait sinon sur un réseau à moitié rempli, sans
// moyen de le savoir.
func TestFailedParseLeavesTheWorldUntouched(t *testing.T) {
	// Deux graphes, le second sans Id : le premier est lu avant l'échec.
	root := nbt.Compound{
		keyGraphs: []any{
			nbt.Compound{"Id": intArray4(1, 2, 3, 4), "Color": int32(1)},
			nbt.Compound{"Color": int32(2)}, // pas d'Id
		},
	}
	var w model.World
	if err := parse(root, &w); err == nil {
		t.Fatal("aucune erreur sur un graphe sans identifiant")
	}
	if len(w.Graphs) != 0 {
		t.Errorf("graphes = %d après échec, attendu 0 : la lecture partielle a fuité", len(w.Graphs))
	}
	if len(w.Dimensions) != 0 {
		t.Errorf("dimensions = %d après échec, attendu 0", len(w.Dimensions))
	}
}

// Chaque gare est située sur un tronçon que le graphe connaît : c'est d'elle que
// part le calcul des longueurs de trajet, et non du bloc de gare, qui peut être
// posé à plusieurs blocs de la voie.
func TestEveryStationSitsOnAKnownEdge(t *testing.T) {
	for _, name := range []string{"elderland", "midway"} {
		n := network(t, name)
		edges := map[[2]model.Position]bool{}
		for _, e := range n.Edges {
			edges[[2]model.Position{e.FromNode, e.ToNode}] = true
			edges[[2]model.Position{e.ToNode, e.FromNode}] = true
		}
		for _, s := range n.Stations {
			if s.Track == nil {
				t.Errorf("%s : gare %q sans tronçon", name, s.Name)
				continue
			}
			if !edges[[2]model.Position{s.Track.From, s.Track.To}] || s.Track.Offset < 0 {
				t.Errorf("%s : gare %q sur un tronçon inconnu %+v", name, s.Name, *s.Track)
			}
		}
	}
}
