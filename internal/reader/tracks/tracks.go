package tracks

import (
	"fmt"
	"path/filepath"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/nbt"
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

// Network is everything create_tracks.dat holds about the rail network.
//
// Les trains sont dans le même fichier (clé Trains) mais relèvent de F4b : les
// lire ici mêlerait deux découpages et ferait grossir le même extracteur.
type Network struct {
	Dimensions   []model.Dimension
	Graphs       []model.RailGraph
	Stations     []model.Station
	Edges        []model.TrackEdge
	Signals      []model.Signal
	SignalBlocks []model.SignalBlock
}

// Read extracts the rail network from a save.
//
// La sauvegarde est ouverte en lecture seule, comme tout internal/reader.
func Read(savePath string) (*Network, error) {
	root, err := nbt.ReadDatFile(filepath.Join(savePath, "data", "create_tracks.dat"))
	if err != nil {
		return nil, fmt.Errorf("tracks: %w", err)
	}
	return parse(root)
}

// parse builds the network from the decoded file.
//
// Séparé de Read pour que les tests éprouvent la lecture du NBT sans fabriquer
// un fichier sur disque à chaque cas.
func parse(root nbt.Compound) (*Network, error) {
	n := &Network{Dimensions: parseDimensions(root)}

	graphs := nbt.ListOrEmpty(root, keyGraphs)
	if len(graphs) == 0 {
		// Un fichier sans graphe se décode très bien : c'est l'état d'une map
		// où aucune voie n'a été posée. Ce n'est pas une erreur de lecture, et
		// la détection des mods (F2) le signale déjà comme « déclaré ».
		return n, nil
	}

	for i, gv := range graphs {
		g, ok := gv.(nbt.Compound)
		if !ok {
			return nil, fmt.Errorf("tracks: %s[%d] n'est pas un compound", keyGraphs, i)
		}
		uuid, err := nbt.GetUUID(g, "Id")
		if err != nil {
			return nil, fmt.Errorf("tracks: %s[%d]/Id : %w", keyGraphs, i, err)
		}
		n.Graphs = append(n.Graphs, model.RailGraph{
			UUID: uuid,
			// La couleur est facultative : un graphe sans couleur reste un
			// graphe valide, et refuser l'entrée perdrait toutes ses voies.
			Color: int(nbt.GetIntOr(g, 0, "Color")),
		})
		n.Stations = append(n.Stations, parseStations(g, uuid)...)
		n.Signals = append(n.Signals, parseSignals(g, uuid)...)
		n.Edges = append(n.Edges, parseEdges(g, uuid)...)
	}

	n.SignalBlocks = parseSignalBlocks(root)
	return n, nil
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
		out = append(out, model.Signal{
			UUID:      uuid,
			GraphUUID: graphUUID,
			BlockPos:  edgePos(p),
			// Seul le sens 1 est relevé : model.Signal et extrait_signal n'ont
			// qu'une colonne Kind, alors qu'un signal Create est bidirectionnel
			// (Type1/Type2, State1/State2, Group1/Group2 — un jeu par sens).
			// Relevé le 16/12/2026 sur Midway : 183 ENTRY_SIGNAL et 44
			// CROSS_SIGNAL en sens 1, 184 et 43 en sens 2, les deux sens
			// différant sur certains signaux. Écart E-10, en attente d'arbitrage
			// sur le schéma. Aucun test ne peut distinguer Type1 de Type2 tant
			// que la colonne est unique : c'est le schéma qu'il faut trancher,
			// pas la couverture qu'il faut étendre.
			Kind: nbt.GetStringOr(p, "", "Type1"),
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
			out = append(out, model.TrackEdge{
				GraphUUID:   graphUUID,
				From:        from,
				To:          to,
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
