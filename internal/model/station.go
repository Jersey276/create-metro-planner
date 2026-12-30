package model

// Position is a block position in a given dimension.
type Position struct {
	X, Y, Z      int
	DimensionIdx int
}

// StationType is the role of a station, detected from a name prefix and
// overridable by hand.
type StationType string

const (
	StationCommercial StationType = "commercial"
	StationTurnback   StationType = "turnback"
	StationWaypoint   StationType = "waypoint"
	StationTechnical  StationType = "technical"
)

// Station is a single platform, not a station in the passenger sense.
//
// Create nomme les gares par quai : « Kalington - platform C ». Le regroupement
// en gare passe par StationGroup quand Navigator est actif, et par une saisie
// manuelle sinon.
type Station struct {
	UUID      string
	Name      string
	GraphUUID string
	// Position du bloc create:track_station, et donc le lien vers region/ : on
	// sait où chercher avant d'ouvrir un fichier de région.
	BlockPos   Position
	Assembling bool
	// Voie disponible jusqu'au signal ou à l'aiguillage suivant, contre la
	// mesure physique du quai, optionnelle.
	UsableLength   float64
	PlatformLength float64
	// nil quand la sauvegarde ne situe pas la gare sur un tronçon lisible.
	Track *TrackLocation
}

// TrackLocation is where a platform sits on the track.
//
// Le bloc de gare peut être posé à plusieurs blocs de la voie qu'il vise : seul
// le tronçon dit où le train s'arrête.
type TrackLocation struct {
	From, To Position // extrémités du tronçon, en demi-blocs comme TrackEdge.FromNode
	Offset   float64  // distance depuis From, le long du tronçon
}

// StationGroup gathers the platforms of one station (Navigator StationTags).
type StationGroup struct {
	UUID    string
	Name    string
	Members []StationGroupMember
}

// StationGroupMember links a platform to its group, with its short label.
type StationGroupMember struct {
	StationUUID string
	// Conservé même sans correspondance : Navigator ne stocke que le nom, et le
	// perdre empêcherait de signaler l'écart.
	StationName   string
	PlatformLabel string // « A », « South », « Tram »
}
