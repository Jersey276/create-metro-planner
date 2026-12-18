package model

// MeasuredTime is one stop of a train's schedule, as Navigator timed it in game.
//
// LegTicks est nil quand le trajet n'a jamais été chronométré : « pas de
// mesure » et « mesuré à 0 tick » doivent rester distinguables.
type MeasuredTime struct {
	TrainUUID string
	// Index dans l'horaire et non un rang : les clés ne sont pas contiguës.
	ScheduleIndex int
	StationName   string // Navigator ne stocke pas d'UUID de gare ici
	DwellTicks    int64  // DwellResidual non compris
	LegTicks      *int64
	Visits        int // nombre de passages ayant établi la mesure
}

// TrainService is a train's service state, as Navigator tracks it.
//
// Distinct de Train, qui vient de Create : un train peut exister là sans
// exister ici. TotalDuration suit la convention de MeasuredTime.LegTicks.
type TrainService struct {
	TrainUUID     string
	TotalDuration *int64
	State         string // texte brut : les valeurs possibles ne sont pas connues
	DelayOffset   int64
}
