package model

// RailGraph is one independent track graph (22 on Midway).
type RailGraph struct {
	UUID  string
	Color int // couleur du graphe, pas celle d'une ligne (lacune L-03)
}

// PowerSystem is how a track section is electrified.
type PowerSystem string

const (
	PowerCatenary  PowerSystem = "catenary"
	PowerThirdRail PowerSystem = "third_rail"
)

// TrackEdge is a track section between two nodes.
type TrackEdge struct {
	GraphUUID string
	From, To  Position
	// Material porte le type de voie, et donc l'écartement : celui-ci n'est pas
	// un champ distinct (F1 §3). La correspondance matériau → écartement reste à
	// tabuler (lacune L-05).
	Material    string
	Length      float64
	SignalGroup string
	Electrified bool
	PowerSystem PowerSystem
}

// TrackPoint is any other infrastructure point of a graph: switches, buffers,
// couplers, Navigator penalty anchors. Le type distingue (F1 §3.1).
//
// Aucun n'est relevé à l'issue du lot 1 : les clés de Points correspondantes
// sont à zéro élément sur les deux maps, et les nœuds du graphe n'ont ni
// identifiant ni type pour les remplacer. Voir le commentaire
// d'extrait_track_point dans schema.sql — écart E-09, tranché le 16/12/2026.
type TrackPoint struct {
	UUID      string
	Kind      string // railways:switch, railways:buffer, ...
	GraphUUID string
	BlockPos  Position
}

// Signal is a signal or semaphore.
//
// Un signal Create est bidirectionnel : les champs en Reverse portent le sens 2
// (Type2, Group2) et les autres le sens 1. Relevé le 16/12/2026 sur Midway :
// 183 ENTRY_SIGNAL et 44 CROSS_SIGNAL en sens 1, 184 et 43 en sens 2 — certains
// signaux n'ont donc pas le même type des deux côtés, et n'en garder qu'un
// perdrait la moitié de la signalisation (écart E-10).
//
// Les états (State1/State2) ne sont pas relevés ici : ils décrivent la
// circulation à l'instant de la sauvegarde, pas l'infrastructure. Ils relèvent
// du lot 4.
type Signal struct {
	UUID      string
	GraphUUID string
	// BlockPos est la position du point de signal sur la voie, convertie en
	// blocs. TilePos est celle du premier bloc create:track_signal réellement
	// posé, lue dans Tiles1/Tiles2 : les deux diffèrent de quelques blocs, le
	// signal étant posé à côté de la voie qu'il protège. C'est TilePos qui dit
	// quelle région ouvrir pour retrouver le bloc (lot 6).
	BlockPos Position
	TilePos  Position
	// Kind et Group portent le sens 1, KindReverse et GroupReverse le sens 2.
	// Un signal posé en bout de voie peut n'avoir qu'un côté utile, donc les
	// champs du sens 2 sont facultatifs comme ceux du sens 1.
	Kind         string // ENTRY_SIGNAL, CROSS_SIGNAL
	Group        string
	KindReverse  string
	GroupReverse string
}

// Dimension is one entry of the save's dimension palette.
//
// Les positions de create_tracks.dat référencent une dimension par son index
// dans cette palette, jamais par son nom : sans elle, une position n'est pas
// interprétable. Les deux maps de test n'ont qu'une dimension (overworld), mais
// Steam 'n' Rails autorise les voies entre dimensions.
type Dimension struct {
	Idx  int
	Name string // minecraft:overworld, minecraft:the_nether, ...
}

// SignalBlock is a block section: the stretch of track a single train may hold.
//
// Les cantons vivent à la racine de create_tracks.dat, hors des graphes, et ne
// déclarent pas le graphe auquel ils appartiennent (relevé du 16/12/2026). Le
// rattachement passe par les groupes de signal des tronçons.
type SignalBlock struct {
	UUID      string
	GraphUUID string
}

// Dimension is one entry of the save's dimension palette.
//
// Les positions de create_tracks.dat référencent une dimension par son index
// dans cette palette, jamais par son nom : sans elle, une position n'est pas
// interprétable. Les deux maps de test n'ont qu'une dimension (overworld), mais
// Steam 'n' Rails autorise les voies entre dimensions.
type Dimension struct {
	Idx  int
	Name string // minecraft:overworld, minecraft:the_nether, ...
}

// SignalBlock is a block section: the stretch of track a single train may hold.
//
// Les cantons vivent à la racine de create_tracks.dat, hors des graphes, et ne
// déclarent pas le graphe auquel ils appartiennent (relevé du 16/12/2026). Le
// rattachement passe par les groupes de signal des tronçons.
type SignalBlock struct {
	UUID      string
	GraphUUID string
}
