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
			return toBlocks(pos)
		}
	}
	return model.Position{}
}

// nodePos reads a graph node's position, in half-blocks as Create stores it.
//
// La conversion en blocs n'est pas faite ici : la longueur d'un tronçon se
// calcule sur les demi-blocs, puis se divise une fois (voir distance). Convertir
// avant perdrait un demi-bloc sur presque chaque nœud, et le plus court tronçon
// de Midway sortirait à 1,000 bloc — ce qu'une voie de Create ne mesure pas.
func nodePos(node nbt.Compound) (model.Position, bool) {
	loc, err := nbt.GetCompound(node, "Location")
	if err != nil {
		return model.Position{}, false
	}
	return intArrayPos(loc, "D", "Pos")
}

// toBlocks converts half-block coordinates to block coordinates.
//
// La conversion s'applique aux positions du graphe (Location et Edge), jamais à
// BlockEntityPos : celle-ci est un BlockPos Minecraft, déjà en blocs. Les
// convertir aussi diviserait par deux des positions correctes.
//
// La division est entière et perd donc le demi-bloc : 5 938 des 6 135 nœuds de
// Midway ont une coordonnée impaire. C'est assumé pour une position de bloc —
// model.Position est en entiers, et l'usage est de savoir quelle région ouvrir,
// ce qu'un demi-bloc ne change pas. Les longueurs, elles, sont calculées avant
// division (voir distance) et gardent la précision.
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
// n'apparaît que 590 fois — et jamais les deux sur le même tronçon. Les deux
// clés étant exclusives, un repli ordonné est le bon mécanisme : « lis celle qui
// est là », et non « rustine le cas où la première manque ». L'exclusivité est
// gardée par TestSignalGroupPrefersActiveGroup, qui échoue si elle cesse.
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
// Create range les positions de nœuds en demi-blocs : son constructeur fait
// « Math.round(x * 2) » sur X et Z et « floor(y) * 2 » sur Y, et getLocation()
// reconvertit en divisant par 2 (TrackNodeLocation.java, branche mc1.21.1/dev).
// Vérifié le 17/12/2026 sur les deux maps : le rapport entre BlockEntityPos
// d'une gare et la position de son nœud vaut 2,00 sur les trois axes, et 5 938
// des 6 135 nœuds de Midway ont une coordonnée impaire — donc un demi-bloc.
//
// Sans cette conversion, toute longueur sortait au double : le réseau de Midway
// à 185 479 au lieu de ~92 740, et le plus court tronçon à 1,00 bloc, ce qu'une
// voie de Create ne peut pas mesurer.
const halfBlocksPerBlock = 2

// distance is the straight-line length of a track section, in blocks.
//
// C'est une approximation : les voies de Create sont courbes, et EdgeData porte
// les vecteurs qui décrivent la courbe. La longueur exacte intéresse les lots 5
// et 6 (temps de parcours) ; à distance de vol d'oiseau près, elle suffit ici à
// ordonner les tronçons et à repérer une aberration.
//
// Les positions attendues sont en demi-blocs, telles que nodePos les rend : la
// division par 2 porte sur le résultat en flottant, ce qui garde le demi-bloc
// que des positions entières perdraient.
func distance(a, b model.Position) float64 {
	dx := float64(a.X - b.X)
	dy := float64(a.Y - b.Y)
	dz := float64(a.Z - b.Z)
	return math.Sqrt(dx*dx+dy*dy+dz*dz) / halfBlocksPerBlock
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

// tilePos reads the position of the signal block actually placed in the world.
//
// Un point de signal porte ses blocs physiques dans Tiles1 et Tiles2, un par
// sens, chacun un compound {Pos, Power}. Relevé le 17/12/2026 sur Midway : 227
// signaux portent 264 tuiles — 190 à un bloc, 37 à deux — ce qui réconcilie les
// deux comptes du lot 0.
//
// Pos est un BlockPos Minecraft, déjà en blocs : il ne se convertit pas. Il
// diffère de la position sur la voie de quelques blocs (4 à 12 en général), le
// signal étant posé à côté du rail qu'il protège, et c'est lui qui désigne la
// région à ouvrir au lot 6.
//
// Le premier bloc non nul suffit : les deux sens d'un même signal sont des
// blocs voisins, donc dans la même région.
//
// Les tuiles à [0 0 0] sont écartées comme le fait stationPos : les 18 signaux
// d'Elderland ont tous une tuile présente mais à l'origine, exactement le défaut
// d'écriture qui frappe les BlockEntityPos de ses gares (P-01). Sur Midway, 218
// des 227 signaux portent une position réelle. La position sur la voie reste
// disponible dans BlockPos quand celle-ci manque.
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
