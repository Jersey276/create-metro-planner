package model

// RailGraph is one independent track graph.
type RailGraph struct {
	UUID  string
	Color int // couleur du graphe, pas celle d'une ligne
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
	// Porte le type de voie, et donc l'écartement : celui-ci n'est pas un champ
	// distinct. La correspondance matériau → écartement reste à tabuler.
	Material    string
	Length      float64
	SignalGroup string
	Electrified bool
	PowerSystem PowerSystem
}

// TrackPoint is any other infrastructure point of a graph: switches, buffers,
// couplers, Navigator penalty anchors.
//
// Aucun n'est extrait pour l'instant : les clés correspondantes sont vides, et
// les nœuds du graphe n'ont ni identifiant ni type pour les remplacer.
type TrackPoint struct {
	UUID      string
	Kind      string // railways:switch, railways:buffer, ...
	GraphUUID string
	BlockPos  Position
}

// Signal is a signal or semaphore.
//
// Un signal Create est bidirectionnel, et les deux sens peuvent porter un type
// différent : n'en garder qu'un perdrait la moitié de la signalisation.
//
// Les états (State1/State2) ne sont pas relevés : ils décrivent la circulation
// à l'instant de la sauvegarde, pas l'infrastructure.
type Signal struct {
	UUID      string
	GraphUUID string
	// BlockPos est la position du point de signal sur la voie. TilePos est celle
	// du bloc create:track_signal posé : les deux diffèrent de quelques blocs, le
	// signal étant posé à côté de la voie qu'il protège. C'est TilePos qui dit
	// quelle région ouvrir pour retrouver le bloc.
	BlockPos Position
	TilePos  Position
	// Kind et Group portent le sens 1, KindReverse et GroupReverse le sens 2.
	// Un signal en bout de voie peut n'avoir qu'un côté utile : les champs du
	// sens 2 sont facultatifs comme ceux du sens 1.
	Kind         string // ENTRY_SIGNAL, CROSS_SIGNAL
	Group        string
	KindReverse  string
	GroupReverse string
}

// Dimension is one entry of the save's dimension palette.
//
// Les positions référencent une dimension par son index dans cette palette,
// jamais par son nom : sans elle, une position n'est pas interprétable.
type Dimension struct {
	Idx  int
	Name string // minecraft:overworld, minecraft:the_nether, ...
}

// SignalBlock is a block section: the stretch of track a single train may hold.
//
// Les cantons ne déclarent pas le graphe auquel ils appartiennent : le
// rattachement passe par les groupes de signal des tronçons.
type SignalBlock struct {
	UUID      string
	GraphUUID string
}
