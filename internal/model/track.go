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
	// En demi-blocs, telles que Create les stocke : ce sont elles qui
	// identifient les nœuds, deux nœuds distants d'un demi-bloc ayant la même
	// position en blocs.
	From, To    Position
	Material    string // porte aussi l'écartement, qui n'est pas un champ distinct
	Length      float64
	SignalGroup string
	Electrified bool
	PowerSystem PowerSystem
}

// HalfBlocksPerBlock is the unit Create stores track graph positions in
// (TrackNodeLocation.java).
const HalfBlocksPerBlock = 2

// Blocks converts a track graph position, in half-blocks, to blocks.
//
// Ne s'applique jamais à BlockEntityPos, déjà en blocs. La division entière perd
// le demi-bloc, ce qui est assumé pour une position de bloc.
func (p Position) Blocks() Position {
	return Position{
		X:            p.X / HalfBlocksPerBlock,
		Y:            p.Y / HalfBlocksPerBlock,
		Z:            p.Z / HalfBlocksPerBlock,
		DimensionIdx: p.DimensionIdx,
	}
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
// différent : n'en garder qu'un perdrait la moitié de la signalisation. Les
// champs sans suffixe portent le sens 1, ceux en Reverse le sens 2, et chaque
// sens est facultatif.
type Signal struct {
	UUID         string
	GraphUUID    string
	BlockPos     Position // sur la voie
	TilePos      Position // du bloc posé à côté, qui désigne la région à ouvrir
	Kind         string   // ENTRY_SIGNAL, CROSS_SIGNAL
	Group        string
	KindReverse  string
	GroupReverse string
}

// Dimension is one entry of the save's dimension palette.
//
// Les positions référencent une dimension par son index, jamais par son nom.
type Dimension struct {
	Idx  int
	Name string // minecraft:overworld, minecraft:the_nether, ...
}

// SignalBlock is a block section: the stretch of track a single train may hold.
//
// Un canton ne déclare pas son graphe : le rattachement passe par les groupes
// de signal des tronçons.
type SignalBlock struct {
	UUID      string
	GraphUUID string
}
