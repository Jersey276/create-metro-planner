package tracks

import (
	"math"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/nbt"
)

// stationPos gives a platform its block position, falling back on its edge.
//
// Piège relevé au lot 0 : sur Elderland, une seule gare sur neuf porte un
// BlockEntityPos renseigné ; les huit autres ont [0 0 0]. Sur Midway les 113 en
// ont un. Cause non établie — hypothèse du chunk non chargé à la sauvegarde.
//
// [0 0 0] est une position parfaitement valide en Minecraft, donc le repli ne
// peut pas se contenter de la rejeter : une gare réellement posée à l'origine
// serait déplacée vers son edge. Le repli n'intervient donc que si la position
// de l'edge, elle, dit autre chose — auquel cas [0 0 0] était un défaut
// d'écriture et non une vraie position.
func stationPos(p nbt.Compound) model.Position {
	pos, ok := intArrayPos(p, "BlockEntityDimension", "BlockEntityPos")
	if ok && !isOrigin(pos) {
		return pos
	}
	// Repli sur la voie à laquelle la gare est accrochée. Ce n'est pas la
	// position du bloc, mais celle du tronçon : approximative, et suffisante
	// pour savoir quelle région ouvrir.
	if edge := edgePos(p); !isOrigin(edge) {
		return edge
	}
	// Les deux disent l'origine : alors c'est bien l'origine, ou la gare n'a
	// aucune position du tout. Rendre ce qu'on a lu vaut mieux qu'inventer.
	return pos
}

// edgePos reads the position of the track a point sits on.
//
// Gares et signaux portent tous deux une liste Edge de deux entrées — les deux
// extrémités du tronçon. La première suffit à localiser le point à la précision
// d'un tronçon, ce qui est l'usage : savoir quelle région ouvrir.
func edgePos(p nbt.Compound) model.Position {
	for _, e := range nbt.ListOrEmpty(p, "Edge") {
		c, ok := e.(nbt.Compound)
		if !ok {
			continue
		}
		if pos, ok := intArrayPos(c, "D", "Pos"); ok {
			return pos
		}
	}
	return model.Position{}
}

// nodePos reads a graph node's position.
func nodePos(node nbt.Compound) (model.Position, bool) {
	loc, err := nbt.GetCompound(node, "Location")
	if err != nil {
		return model.Position{}, false
	}
	return intArrayPos(loc, "D", "Pos")
}

// intArrayPos reads a TAG_Int_Array position plus its dimension index.
//
// Les trois composantes sont dans un seul tableau, et la dimension dans un champ
// voisin dont le nom varie selon la structure (« D » pour un nœud ou un edge,
// « BlockEntityDimension » pour une gare).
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

// isOrigin reports whether a position is [0 0 0].
//
// Ce n'est pas « invalide » : c'est une position valide qui se trouve être aussi
// ce qu'écrit Create quand il n'a pas la vraie. Seule la confrontation à une
// autre source permet de trancher — voir stationPos.
func isOrigin(p model.Position) bool {
	return p.X == 0 && p.Y == 0 && p.Z == 0
}

// connTarget resolves a connection's target node into a position.
//
// Une connexion ne porte pas la position de son extrémité : elle porte « To »,
// l'index du nœud visé dans la liste Nodes du même graphe. Sans cette
// résolution, un tronçon n'aurait qu'une extrémité.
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
// Relevé du 16/12/2026, contre ce qu'annonçait l'issue : la clé est
// SignalGroup sur 11 304 des 12 346 tronçons de Midway, tandis que PassiveGroup
// n'apparaît que 590 fois. Les deux existent et désignent des choses
// différentes — un groupe actif et un groupe passif. SignalGroup prime, et
// PassiveGroup sert de repli pour ne pas perdre les tronçons qui n'ont que lui.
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

// distance is the straight-line length of a track section.
//
// C'est une approximation : les voies de Create sont courbes, et EdgeData porte
// les vecteurs qui décrivent la courbe. La longueur exacte intéresse les lots 5
// et 6 (temps de parcours) ; à distance de vol d'oiseau près, elle suffit ici à
// ordonner les tronçons et à repérer une aberration.
func distance(a, b model.Position) float64 {
	dx := float64(a.X - b.X)
	dy := float64(a.Y - b.Y)
	dz := float64(a.Z - b.Z)
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

// edgeKey identifies a track section regardless of the direction it was read in.
//
// Un tableau plutôt qu'une chaîne formatée : la clé sert de pivot à des dizaines
// de milliers de comparaisons, et une comparaison de valeurs évite d'allouer une
// chaîne par connexion.
type edgeKey struct{ a, b model.Position }

// newEdgeKey orders both ends so that A→B and B→A give the same key.
func newEdgeKey(from, to model.Position) edgeKey {
	if less(to, from) {
		return edgeKey{a: to, b: from}
	}
	return edgeKey{a: from, b: to}
}

// less gives positions a total order, so that newEdgeKey is deterministic.
//
// L'ordre n'a pas de sens géométrique : il sert uniquement à choisir laquelle
// des deux extrémités vient en premier dans la clé.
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
// Un groupe de signal absent est le cas normal d'un signal posé en bout de voie,
// pas une anomalie : rendre une chaîne vide plutôt qu'une erreur évite de faire
// échouer la lecture du réseau entier pour un côté inutilisé.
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
