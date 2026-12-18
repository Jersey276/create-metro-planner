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
type TrackPoint struct {
	UUID      string
	Kind      string // railways:switch, railways:buffer, ...
	GraphUUID string
	BlockPos  Position
}

// Signal is a signal or semaphore.
type Signal struct {
	UUID      string
	GraphUUID string
	BlockPos  Position
	Kind      string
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
