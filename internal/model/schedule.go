package model

// EntryKind classifies a schedule entry by its instruction.
type EntryKind string

const (
	EntryStop     EntryKind = "stop"     // create:destination
	EntryWaypoint EntryKind = "waypoint" // railways:waypoint_destination
	// createrailwaysnavigator:travel_section : ouvre une section rattachée à une
	// ligne, qui court jusqu'à la section suivante.
	EntrySection EntryKind = "section"
	// Tout le reste (create:rename, reset_timings…) : conservé pour que les index
	// restent ceux de l'horaire, sur lesquels se joignent les temps mesurés.
	EntryOther EntryKind = "other"
)

// Schedule is a train's Create schedule, as written in the save.
type Schedule struct {
	Cyclic  bool
	Entries []ScheduleEntry
}

// ScheduleEntry is one entry of a schedule.
type ScheduleEntry struct {
	// Position dans la liste Entries, qui est l'index que Navigator utilise
	// pour ses temps mesurés.
	Index       int
	Kind        EntryKind
	Instruction string
	Destination string
	// nil sans condition create:delay : un point de passage n'a pas d'arrêt.
	// nil aussi quand le délai est illisible, ce que dit alors Anomaly.
	DwellTicks *int64
	// Vide si l'entrée est lisible. Une entrée étrange est gardée et signalée
	// plutôt que de faire échouer la lecture de toute la sauvegarde.
	Anomaly string
	// Renseignés pour une section seulement. Vide quand la section ne désigne
	// aucune ligne : ses arrêts ne sont alors rattachés à rien.
	LineUUID     string
	CategoryUUID string
	// La section commence à l'arrêt qui précède l'instruction, et non au
	// suivant : c'est la gare de départ du trajet.
	IncludePrevious bool
}

// LineCategory is a Navigator train category (« DeltaSub », « UTN »).
type LineCategory struct {
	UUID string
	Name string
}
