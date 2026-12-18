package model

// MeasuredTime is one stop of a train's schedule, as Navigator timed it in game.
type MeasuredTime struct {
	TrainUUID string
	// Index dans l'horaire, et non un rang : les clés de Stops ne sont pas
	// contiguës. Conservé tel quel pour recouper avec l'horaire Create.
	ScheduleIndex int
	// Rattachement par nom : Navigator ne stocke pas d'UUID de gare ici.
	StationName string
	// Temps d'arrêt en gare, DwellResidual non compris.
	DwellTicks int64
	// Temps de trajet depuis l'arrêt précédent, pris dans Leg/Reference.
	// Nil quand le trajet n'a jamais été chronométré : « pas de mesure » et
	// « mesuré à 0 tick » doivent rester distinguables.
	LegTicks *int64
	// Nombre de passages ayant établi la mesure : dit quelle confiance lui
	// accorder.
	Visits int
}

// TrainService is a train's service state, as Navigator tracks it.
//
// Distinct de Train, qui vient de Create : un train peut exister là sans
// exister ici.
type TrainService struct {
	TrainUUID string
	// Durée d'un tour complet, en ticks. Nil tant qu'aucun tour n'a été bouclé,
	// même convention que MeasuredTime.LegTicks.
	TotalDuration *int64
	// État de service, en texte brut : les valeurs possibles ne sont pas connues.
	State string
	// Retard accumulé, en ticks.
	DelayOffset int64
}
