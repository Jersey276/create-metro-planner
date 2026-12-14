package model

// LineOrigin says where a line comes from. Les trois origines de l'écart E-04,
// par ordre de priorité : une map sans Navigator reste exploitable, les lignes
// étant alors déduites des horaires Create.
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
// Le journal des départs de Navigator conserve des lignes supprimées (décision
// D-05) : elles passent en historique plutôt que d'être effacées, sinon les
// données saisies qui les référencent deviendraient orphelines sans raison
// visible.
type LineStatus string

const (
	StatusActive     LineStatus = "active"
	StatusHistorical LineStatus = "historical"
)

// Line is a transit line.
//
// Nom affiché et couleur ne figurent nulle part dans la sauvegarde : ils sont
// saisis par le joueur et rattachés à UUID (lacunes L-01 et L-03). Ils ne sont
// donc pas des champs de Line, qui ne porte que ce qui est extrait.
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
	// StationUUID est vide quand la destination ne correspond à aucune gare
	// connue : l'incohérence est alors signalée au lot 2 au lieu de perdre
	// l'arrêt.
	StationUUID string
	// Destination est le texte brut de l'horaire. Il peut désigner un groupe de
	// gares plutôt qu'un quai précis (lacune L-07).
	Destination string
	// IsWaypoint porte sur le couple (ligne, station) et non sur la station
	// seule : une même station peut être un arrêt pour une ligne et un point de
	// passage pour une autre, « c'est l'horaire qui décide ».
	//
	// Le critère de lecture est l'Id de l'instruction d'horaire :
	// railways:waypoint_destination au lieu de create:destination. Relevé le
	// 14/12/2026 sur Elderland. Steam 'n' Rails est donc nécessaire pour qu'un
	// point de passage existe.
	IsWaypoint bool
	DwellTicks int
	// ScheduleIndex conserve l'index d'origine dans l'horaire. Les clés de Stops
	// ne sont pas contiguës côté Navigator : ce sont des index, pas des rangs.
	ScheduleIndex int
}
