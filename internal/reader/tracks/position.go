package tracks

import (
	"math"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/nbt"
)

// stationPos gives a platform its block position, falling back on its edge.
//
// BlockEntityPos vaut parfois [0 0 0] alors que la gare est posée ailleurs.
// Mais [0 0 0] est une position valide : la rejeter d'office déplacerait une
// gare réellement posée à l'origine. Le repli n'intervient donc que si la
// position de l'edge dit autre chose.
func stationPos(p nbt.Compound) model.Position {
	pos, ok := intArrayPos(p, "BlockEntityDimension", "BlockEntityPos")
	if ok && !isOrigin(pos) {
		return pos
	}
	// Celle du tronçon et non du bloc : approximative, et suffisante pour
	// savoir quelle région ouvrir.
	if edge := edgePos(p); !isOrigin(edge) {
		return edge
	}
	// Les deux disent l'origine : rendre ce qu'on a lu vaut mieux qu'inventer.
	return pos
}

// edgePos reads the position of the track a point sits on.
//
// La première des deux extrémités suffit à localiser le point à la précision
// d'un tronçon, ce qui est l'usage.
func edgePos(p nbt.Compound) model.Position {
	for _, e := range nbt.ListOrEmpty(p, "Edge") {
		c, ok := e.(nbt.Compound)
		if !ok {
			continue
		}
		if pos, ok := intArrayPos(c, "D", "Pos"); ok {
			return toBlocks(pos)
		}
	}
	return model.Position{}
}

// trackLocation reads the edge a point sits on and its distance from the first end.
//
// Position se compte depuis la première extrémité d'Edge : c'est ce que fait
// TrackEdgePoint.getLocationOn dans Create.
func trackLocation(p nbt.Compound) *model.TrackLocation {
	ends := nbt.ListOrEmpty(p, "Edge")
	if len(ends) != 2 {
		return nil
	}
	var pos [2]model.Position
	for i, e := range ends {
		c, ok := e.(nbt.Compound)
		if !ok {
			return nil
		}
		if pos[i], ok = intArrayPos(c, "D", "Pos"); !ok {
			return nil
		}
	}
	offset, err := nbt.GetFloat(p, "Position")
	if err != nil {
		return nil
	}
	return &model.TrackLocation{From: toBlocks(pos[0]), To: toBlocks(pos[1]), Offset: offset}
}

// nodePos reads a graph node's position, in half-blocks as Create stores it.
//
// Pas de conversion ici : la longueur d'un tronçon se calcule sur les
// demi-blocs puis se divise une fois (voir distance).
func nodePos(node nbt.Compound) (model.Position, bool) {
	loc, err := nbt.GetCompound(node, "Location")
	if err != nil {
		return model.Position{}, false
	}
	return intArrayPos(loc, "D", "Pos")
}

// toBlocks converts half-block coordinates to block coordinates.
//
// S'applique aux positions du graphe (Location et Edge), jamais à
// BlockEntityPos, déjà en blocs : la convertir diviserait par deux une position
// correcte. La division entière perd le demi-bloc, ce qui est assumé pour une
// position de bloc.
func toBlocks(p model.Position) model.Position {
	return model.Position{
		X:            p.X / halfBlocksPerBlock,
		Y:            p.Y / halfBlocksPerBlock,
		Z:            p.Z / halfBlocksPerBlock,
		DimensionIdx: p.DimensionIdx,
	}
}

// intArrayPos reads a TAG_Int_Array position plus its dimension index.
//
// La dimension est dans un champ voisin dont le nom varie selon la structure :
// « D » pour un nœud ou un edge, « BlockEntityDimension » pour une gare.
func intArrayPos(c nbt.Compound, dimKey, posKey string) (model.Position, bool) {
	raw, err := nbt.GetIntArray(c, posKey)
	if err != nil || len(raw) != 3 {
		return model.Position{}, false
	}
	return model.Position{
		X:            int(raw[0]),
		Y:            int(raw[1]),
		Z:            int(raw[2]),
		DimensionIdx: int(nbt.GetIntOr(c, 0, dimKey)),
	}, true
}

// isOrigin reports whether a position is [0 0 0] — voir stationPos.
func isOrigin(p model.Position) bool {
	return p.X == 0 && p.Y == 0 && p.Z == 0
}

// connTarget resolves a connection's target node into a position.
//
// Une connexion porte « To », l'index du nœud visé dans la liste Nodes du même
// graphe, et non sa position.
func connTarget(nodes []any, conn nbt.Compound) (model.Position, bool) {
	idx := nbt.GetIntOr(conn, -1, "To")
	if idx < 0 || idx >= int64(len(nodes)) {
		return model.Position{}, false
	}
	target, ok := nodes[idx].(nbt.Compound)
	if !ok {
		return model.Position{}, false
	}
	return nodePos(target)
}

// signalGroup reads the signal group a track section belongs to.
//
// SignalGroup et PassiveGroup sont exclusives, jamais les deux sur le même
// tronçon, d'où un repli ordonné plutôt qu'une rustine. Gardé par
// TestSignalGroupPrefersActiveGroup.
func signalGroup(conn nbt.Compound) string {
	ed, err := nbt.GetCompound(conn, "EdgeData", "Signals")
	if err != nil {
		return ""
	}
	for _, key := range []string{"SignalGroup", "PassiveGroup"} {
		if uuid := uuidOr(ed, key); uuid != "" {
			return uuid
		}
	}
	return ""
}

// halfBlocksPerBlock is the unit TrackNodeLocation stores its coordinates in.
//
// Create range les positions de nœuds en demi-blocs (TrackNodeLocation.java).
// Sans cette conversion, toute longueur sort au double.
const halfBlocksPerBlock = 2

// distance is the straight-line length of a track section, in blocks.
//
// Approximation : les voies de Create sont courbes, et EdgeData porte les
// vecteurs qui la décrivent. Attend des demi-blocs, tels que nodePos les rend,
// et divise en flottant pour garder le demi-bloc.
func distance(a, b model.Position) float64 {
	dx := float64(a.X - b.X)
	dy := float64(a.Y - b.Y)
	dz := float64(a.Z - b.Z)
	return math.Sqrt(dx*dx+dy*dy+dz*dz) / halfBlocksPerBlock
}

// edgeKey identifies a track section regardless of the direction it was read in.
//
// Un tableau plutôt qu'une chaîne formatée : évite d'allouer une chaîne par
// connexion, la clé servant de pivot à des milliers de comparaisons.
type edgeKey struct{ a, b model.Position }

// newEdgeKey orders both ends so that A→B and B→A give the same key.
func newEdgeKey(from, to model.Position) edgeKey {
	if less(to, from) {
		return edgeKey{a: to, b: from}
	}
	return edgeKey{a: from, b: to}
}

// less gives positions a total order, so that newEdgeKey is deterministic.
// L'ordre est arbitraire : il sert seulement à départager les deux extrémités.
func less(p, q model.Position) bool {
	switch {
	case p.DimensionIdx != q.DimensionIdx:
		return p.DimensionIdx < q.DimensionIdx
	case p.X != q.X:
		return p.X < q.X
	case p.Y != q.Y:
		return p.Y < q.Y
	default:
		return p.Z < q.Z
	}
}

// uuidOr reads a UUID field, or returns "" when it is absent or malformed.
//
// Un groupe de signal absent est le cas normal d'un signal en bout de voie :
// échouer ferait perdre la lecture du réseau entier pour un côté inutilisé.
func uuidOr(c nbt.Compound, key string) string {
	raw, err := nbt.GetIntArray(c, key)
	if err != nil {
		return ""
	}
	uuid, err := nbt.UUIDFromInts(raw)
	if err != nil {
		return ""
	}
	return uuid
}

// tilePos reads the position of the signal block actually placed in the world.
//
// Les blocs physiques sont dans Tiles1 et Tiles2, un par sens. Pos y est déjà
// en blocs et ne se convertit pas. Le premier bloc non nul suffit : les deux
// sens sont voisins, donc dans la même région. Les tuiles à [0 0 0] sont
// écartées comme le fait stationPos.
func tilePos(p nbt.Compound) model.Position {
	for _, key := range []string{"Tiles1", "Tiles2"} {
		for _, tv := range nbt.ListOrEmpty(p, key) {
			tile, ok := tv.(nbt.Compound)
			if !ok {
				continue
			}
			if pos, ok := intArrayPos(tile, "D", "Pos"); ok && !isOrigin(pos) {
				return pos
			}
		}
	}
	return model.Position{}
}
