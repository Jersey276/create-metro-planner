package tracks

import (
	"fmt"
	"path/filepath"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/nbt"
	"github.com/Jersey276/create-metro-planner/internal/reader"
)

// Les clés de create_tracks.dat, relevées sur les deux maps le 16/12/2026.
// Les noms viennent de Create ; les regrouper ici évite qu'une chaîne nue se
// disperse dans le code et que seul ce paquet connaisse le format (contrat de
// internal/reader).
const (
	keyGraphs    = "RailGraphs"
	keySignalBlk = "SignalBlocks"
	keyDimPal    = "DimensionPalette"

	pointStation = "create:station"
	pointSignal  = "create:signal"
)

// Extractor reads the rail network of a save into the model.
//
// Il implémente reader.Extractor plutôt que de rendre un agrégat à lui : le
// contrat du module veut que chaque extracteur remplisse model.World, et un
// type intermédiaire par extracteur obligerait l'orchestrateur à écrire une
// fonction de recopie par fonctionnalité (F4a, F4b, F5, F6).
//
// Les trains sont dans le même fichier (clé Trains) mais relèvent de F4b : les
// lire ici mêlerait deux découpages et ferait grossir le même extracteur.
type Extractor struct{}

// RequiredMod returns "" : les voies sont du Create nu, toujours disponible.
func (Extractor) RequiredMod() string { return "" }

// Extract fills dst with the rail network. La sauvegarde n'est jamais écrite.
//
// Les tranches sont concaténées et non remplacées : l'orchestrateur appelle
// plusieurs extracteurs sur le même World, et écraser ferait perdre ce qu'un
// autre y a déjà mis.
func (Extractor) Extract(s *reader.Save, dst *model.World) error {
	root, err := nbt.ReadDatFile(filepath.Join(s.Path, "data", "create_tracks.dat"))
	if err != nil {
		return fmt.Errorf("tracks: %w", err)
	}
	return parse(root, dst)
}

// Read extracts the rail network of a save into a fresh World.
//
// Raccourci pour les appelants qui n'ont qu'un extracteur à lancer — les tests,
// surtout. L'orchestrateur, lui, passe par Extractor.
func Read(savePath string) (*model.World, error) {
	var w model.World
	if err := (Extractor{}).Extract(&reader.Save{Path: savePath}, &w); err != nil {
		return nil, err
	}
	return &w, nil
}

// parse fills dst from the decoded file.
//
// Séparé d'Extract pour que les tests éprouvent la lecture du NBT sans
// fabriquer un fichier sur disque à chaque cas.
//
// Le réseau est monté dans un tampon local puis versé dans dst d'un bloc : un
// fichier à moitié lu ne doit rien laisser derrière lui, sinon l'appelant qui
// ignore l'erreur travaille sur un World à moitié rempli sans le savoir.
func parse(root nbt.Compound, dst *model.World) error {
	var w model.World
	w.Dimensions = parseDimensions(root)

	// Une liste vide ne fait pas entrer dans la boucle, et c'est voulu : un
	// fichier sans graphe se décode très bien, c'est l'état d'une map où aucune
	// voie n'a été posée. Ce n'est pas une erreur de lecture, et la détection
	// des mods (F2) le signale déjà comme « déclaré ».
	for i, gv := range nbt.ListOrEmpty(root, keyGraphs) {
		g, ok := gv.(nbt.Compound)
		if !ok {
			return fmt.Errorf("tracks: %s[%d] n'est pas un compound", keyGraphs, i)
		}
		uuid, err := nbt.GetUUID(g, "Id")
		if err != nil {
			return fmt.Errorf("tracks: %s[%d]/Id : %w", keyGraphs, i, err)
		}
		w.Graphs = append(w.Graphs, model.RailGraph{
			UUID: uuid,
			// La couleur est facultative : un graphe sans couleur reste un
			// graphe valide, et refuser l'entrée perdrait toutes ses voies.
			Color: int(nbt.GetIntOr(g, 0, "Color")),
		})
		w.Stations = append(w.Stations, parseStations(g, uuid)...)
		w.Signals = append(w.Signals, parseSignals(g, uuid)...)
		w.Edges = append(w.Edges, parseEdges(g, uuid)...)
	}
	w.SignalBlocks = parseSignalBlocks(root)

	// Concaténer et non affecter : plusieurs extracteurs remplissent le même
	// World, et une affectation écraserait ce qu'un autre y a déjà mis.
	dst.Dimensions = append(dst.Dimensions, w.Dimensions...)
	dst.Graphs = append(dst.Graphs, w.Graphs...)
	dst.Stations = append(dst.Stations, w.Stations...)
	dst.Signals = append(dst.Signals, w.Signals...)
	dst.Edges = append(dst.Edges, w.Edges...)
	dst.SignalBlocks = append(dst.SignalBlocks, w.SignalBlocks...)
	return nil
}

// parseDimensions reads the dimension palette.
//
// Les positions référencent une dimension par son index dans cette palette, pas
// par son nom : sans la palette, les positions ne sont pas interprétables.
func parseDimensions(root nbt.Compound) []model.Dimension {
	entries := nbt.ListOrEmpty(root, keyDimPal)
	dims := make([]model.Dimension, 0, len(entries))
	for i, e := range entries {
		c, ok := e.(nbt.Compound)
		if !ok {
			continue
		}
		name, err := nbt.GetString(c, "Id")
		if err != nil {
			continue
		}
		// Idx est la position dans le fichier, pas le rang dans la tranche :
		// une entrée sautée laisse un trou, et renuméroter décalerait toutes les
		// suivantes. Les positions référencent l'index du fichier, donc un
		// décalage les ferait pointer vers la mauvaise dimension — et la clé
		// étrangère extrait_position.dimension_idx ne retrouverait plus sa ligne.
		dims = append(dims, model.Dimension{Idx: i, Name: name})
	}
	return dims
}

// parseStations reads the platforms of one graph.
func parseStations(g nbt.Compound, graphUUID string) []model.Station {
	points := pointsOfKind(g, pointStation)
	out := make([]model.Station, 0, len(points))
	for _, p := range points {
		uuid, err := nbt.GetUUID(p, "Id")
		if err != nil {
			// Une gare sans identifiant n'est rattachable à rien : ni à un
			// groupe, ni à une ligne, ni à un relevé antérieur. L'écarter vaut
			// mieux que de lui forger une clé qui changerait à chaque import.
			continue
		}
		out = append(out, model.Station{
			UUID:       uuid,
			Name:       nbt.GetStringOr(p, "", "Name"),
			GraphUUID:  graphUUID,
			BlockPos:   stationPos(p),
			Assembling: nbt.GetBoolOr(p, false, "Assembling"),
		})
	}
	return out
}

// parseSignals reads the signals of one graph.
func parseSignals(g nbt.Compound, graphUUID string) []model.Signal {
	points := pointsOfKind(g, pointSignal)
	out := make([]model.Signal, 0, len(points))
	for _, p := range points {
		uuid, err := nbt.GetUUID(p, "Id")
		if err != nil {
			continue
		}
		// Les deux sens de circulation sont relevés : un signal Create est
		// bidirectionnel, et n'en garder qu'un perdrait la moitié de la
		// signalisation (écart E-10, tranché le 16/12/2026).
		out = append(out, model.Signal{
			UUID:         uuid,
			GraphUUID:    graphUUID,
			BlockPos:     edgePos(p),
			TilePos:      tilePos(p),
			Kind:         nbt.GetStringOr(p, "", "Type1"),
			Group:        uuidOr(p, "Group1"),
			KindReverse:  nbt.GetStringOr(p, "", "Type2"),
			GroupReverse: uuidOr(p, "Group2"),
		})
	}
	return out
}

// parseEdges reads every track section of one graph, once each.
//
// Les tronçons sont portés par les connexions des nœuds, pas par une liste
// dédiée : chaque nœud liste ses voisins, et chaque connexion porte l'EdgeData
// (matériau, groupe de signal, positions).
//
// # Dédoublonnage
//
// Un graphe Create est bidirectionnel : le tronçon A↔B apparaît dans les
// connexions de A ET dans celles de B. Mesuré le 16/12/2026 : les 12 346
// connexions de Midway forment 6 173 paires aller-retour et zéro connexion
// simple ; idem sur Elderland (1 062 → 531). Les garder toutes doublerait le
// métrage de voie du réseau, c'est-à-dire fausserait d'un facteur deux tout ce
// que l'outil est censé planifier.
//
// Le sens n'est pas perdu pour autant : un tronçon reste parcourable dans les
// deux sens, ce que From et To ne prétendent pas trancher.
func parseEdges(g nbt.Compound, graphUUID string) []model.TrackEdge {
	nodes := nbt.ListOrEmpty(g, "Nodes")
	var out []model.TrackEdge
	seen := make(map[edgeKey]bool)
	for _, nv := range nodes {
		node, ok := nv.(nbt.Compound)
		if !ok {
			continue
		}
		from, ok := nodePos(node)
		if !ok {
			continue
		}
		for _, cv := range nbt.ListOrEmpty(node, "Connections") {
			conn, ok := cv.(nbt.Compound)
			if !ok {
				continue
			}
			to, ok := connTarget(nodes, conn)
			if !ok {
				continue
			}
			key := newEdgeKey(from, to)
			if seen[key] {
				continue
			}
			seen[key] = true
			// La longueur se calcule sur les demi-blocs bruts et les positions
			// sont stockées en blocs : diviser avant le calcul perdrait un
			// demi-bloc par extrémité.
			out = append(out, model.TrackEdge{
				GraphUUID:   graphUUID,
				From:        toBlocks(from),
				To:          toBlocks(to),
				Material:    nbt.GetStringOr(conn, "", "EdgeData", "Material"),
				Length:      distance(from, to),
				SignalGroup: signalGroup(conn),
			})
		}
	}
	return out
}

// parseSignalBlocks reads the signal blocks (cantons).
//
// Ils vivent à la racine du fichier, hors des graphes : un canton ne déclare pas
// le graphe auquel il appartient (vérifié le 16/12/2026 — ses seules clés sont
// Id, Color, Fallback et Connected). Le rattachement passera par les groupes de
// signal des tronçons.
func parseSignalBlocks(root nbt.Compound) []model.SignalBlock {
	entries := nbt.ListOrEmpty(root, keySignalBlk)
	out := make([]model.SignalBlock, 0, len(entries))
	for _, e := range entries {
		c, ok := e.(nbt.Compound)
		if !ok {
			continue
		}
		uuid, err := nbt.GetUUID(c, "Id")
		if err != nil {
			continue
		}
		out = append(out, model.SignalBlock{UUID: uuid})
	}
	return out
}

// pointsOfKind returns the Points entries of one kind.
//
// Les clés absentes et les clés présentes mais vides sont traitées pareil : sur
// les deux maps, railways:switch, railways:buffer, railways:coupler,
// create:observer et le penalty_anchor de Navigator existent dans la structure
// avec zéro élément. Les lire sans supposer qu'elles sont peuplées est la règle.
func pointsOfKind(g nbt.Compound, kind string) []nbt.Compound {
	raw := nbt.ListOrEmpty(g, "Points", kind)
	out := make([]nbt.Compound, 0, len(raw))
	for _, v := range raw {
		if c, ok := v.(nbt.Compound); ok {
			out = append(out, c)
		}
	}
	return out
}
