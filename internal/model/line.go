package model

// LineOrigin says where a line comes from, par ordre de priorité : une map sans
// Navigator reste exploitable, les lignes étant déduites des horaires Create.
type LineOrigin string

const (
	// OriginNavigator : ligne référencée par Create Railways Navigator.
	OriginNavigator LineOrigin = "navigator"
	// OriginSchedule : ligne déduite des horaires Create, seule source disponible
	// sur une map sans Navigator.
	OriginSchedule LineOrigin = "schedule"
	// OriginManual : ligne créée à la main par le joueur.
	OriginManual LineOrigin = "manual"
)

// LineStatus distingue une ligne en service d'une ligne disparue des horaires.
//
// Le journal des départs de Navigator conserve des lignes supprimées : elles
// passent en historique plutôt que d'être effacées, sinon les données saisies
// qui les référencent deviendraient orphelines sans raison visible.
type LineStatus string

const (
	StatusActive     LineStatus = "active"
	StatusHistorical LineStatus = "historical"
)

// Line is a transit line.
//
// Les champs Raw* portent ce que la sauvegarde dit de la ligne. Le nom et la
// couleur AFFICHÉS sont saisis par le joueur et rattachés à l'UUID : ils vivent
// dans saisi_line, et vue_line prend la saisie d'abord, les Raw* en repli.
type Line struct {
	UUID     string
	Origin   LineOrigin
	Status   LineStatus
	RawName  string // nom technique éventuel, pas le nom affiché
	Category string // travel_section → TrainCategory
	Stops    []LineStop
}

// LineStop is one entry of a line's schedule, in order.
type LineStop struct {
	Seq int
	// Vide quand la destination ne correspond à aucune gare connue :
	// l'incohérence est signalée plutôt que l'arrêt perdu.
	StationUUID string
	// Texte brut de l'horaire. Peut désigner un groupe de gares plutôt qu'un
	// quai précis.
	Destination string
	// Porte sur le couple (ligne, station) et non sur la station seule : une même
	// station peut être un arrêt pour une ligne et un point de passage pour une
	// autre. Se lit sur l'Id de l'instruction d'horaire,
	// railways:waypoint_destination au lieu de create:destination — Steam 'n'
	// Rails est donc nécessaire pour qu'un point de passage existe.
	IsWaypoint bool
	DwellTicks int
	// Index d'origine dans l'horaire, et non un rang : les clés de Stops ne sont
	// pas contiguës côté Navigator.
	ScheduleIndex int
}
