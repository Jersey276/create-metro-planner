package model

// Position is a block position in a given dimension.
type Position struct {
	X, Y, Z      int
	DimensionIdx int
}

// StationType is the role of a station, detected from a name prefix and
// overridable by hand (plan, lot 4).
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
// manuelle sinon. Les gares sont lues dans create_tracks.dat, pas dans les blocs
// du monde (F1 §3.1).
type Station struct {
	UUID      string
	Name      string
	GraphUUID string
	// BlockPos est la position du bloc create:track_station. C'est le lien vers
	// region/, et ce qui permet la lecture ciblée : on sait où chercher avant
	// d'ouvrir un fichier de région.
	BlockPos   Position
	Assembling bool
	// UsableLength est la voie disponible jusqu'au signal ou à l'aiguillage
	// suivant. PlatformLength est la mesure physique du quai, optionnelle.
	UsableLength   float64
	PlatformLength float64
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
	// StationName est conservé même sans correspondance : Navigator ne stocke
	// que le nom, et le perdre empêcherait de signaler l'écart.
	StationName   string
	PlatformLabel string // « A », « South », « Tram »
}
