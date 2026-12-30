package model

// InconsistencyKind names what is wrong.
type InconsistencyKind string

const (
	KindStationNotFound InconsistencyKind = "station_not_found"
	// La destination est le nom d'un groupe de gares, pas d'un quai.
	KindDestinationIsGroup InconsistencyKind = "destination_is_group"
	KindScheduleNotCyclic  InconsistencyKind = "schedule_not_cyclic"
	KindScheduleDivergent  InconsistencyKind = "schedule_divergent"
	KindScheduleAnomaly    InconsistencyKind = "schedule_entry_anomaly"
	KindSectionWithoutLine InconsistencyKind = "section_without_line"
	KindLineWithoutTrain   InconsistencyKind = "line_without_train"
	KindTrainWithoutLine   InconsistencyKind = "train_without_line"
	KindLineUnmeasured     InconsistencyKind = "line_unmeasured"
)

// Inconsistency is one problem found in the lines, schedules or trains.
type Inconsistency struct {
	Kind       InconsistencyKind
	Severity   Severity
	EntityType string // line, train
	EntityUUID string
	// Entrée d'horaire en cause, pour une incohérence qui en vise une.
	ScheduleIndex *int
	Detail        string // destination brute, anomalie, train de référence…
}
