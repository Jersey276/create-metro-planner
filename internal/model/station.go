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
}

// StationGroup gathers the platforms of one station (Navigator StationTags).
type StationGroup struct {
	UUID    string
	Name    string
	Members []StationGroupMember
}

// StationGroupMember names a platform of a group, with its short label.
//
// Pas d'UUID : Navigator ne stocke que le nom, et un nom peut désigner
// plusieurs quais. Le rattachement se fait à l'écriture du fichier projet.
type StationGroupMember struct {
	StationName   string
	PlatformLabel string // « A », « South », « Tram »
}
