package model

// LineOrigin says where a line comes from, par ordre de priorité : une map sans
// Navigator reste exploitable, les lignes étant déduites des horaires Create.
type LineOrigin string

const (
	OriginNavigator LineOrigin = "navigator"
	OriginSchedule  LineOrigin = "schedule"
	OriginManual    LineOrigin = "manual"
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
// Les champs Raw* portent ce que la sauvegarde dit de la ligne : Navigator nomme
// et colore les siennes, une ligne déduite des horaires Create n'a ni l'un ni
// l'autre. Le nom et la couleur AFFICHÉS sont saisis par le joueur et vivent
// dans saisi_line, où vue_line prend la saisie d'abord et les Raw* en repli.
type Line struct {
	UUID     string
	Origin   LineOrigin
	Status   LineStatus
	RawName  string
	RawColor string // #RRGGBB, vide hors Navigator et pour une ligne historique
	Category string // nom de la catégorie Navigator citée par travel_section
	Stops    []LineStop
}

// LineStop is one entry of a line's schedule, in order.
type LineStop struct {
	Seq int
	// Vide quand la destination ne correspond à aucune gare connue :
	// l'incohérence est signalée plutôt que l'arrêt perdu.
	StationUUID string
	Destination string // texte brut, peut désigner un groupe plutôt qu'un quai
	// Porte sur le couple (ligne, station) et non sur la station seule : une même
	// station peut être un arrêt pour une ligne et un point de passage pour une
	// autre. Se lit sur railways:waypoint_destination au lieu de
	// create:destination, et exige donc Steam 'n' Rails.
	IsWaypoint bool
	DwellTicks *int64
	// Index d'origine dans l'horaire et non un rang : les clés ne sont pas
	// contiguës côté Navigator.
	ScheduleIndex int
	// Longueur de voie depuis l'arrêt ou le point de passage précédent dans
	// l'horaire. nil quand le parcours n'a pu être établi : la durée reste alors
	// non estimable.
	LegLength *float64
}
