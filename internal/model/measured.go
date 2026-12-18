package model

// MeasuredTime is one stop of a train's schedule, as Navigator timed it in game.
//
// C'est l'écart E-05 : Navigator MESURE les temps de parcours, accélérations et
// arrêts aux signaux compris, là où le plan prévoyait de les estimer depuis la
// longueur des voies et la vitesse des trains. La mesure prime, l'estimation
// reste un repli, et les deux coexistent pour qu'on puisse les comparer.
type MeasuredTime struct {
	TrainUUID string
	// ScheduleIndex est l'index dans l'horaire, et non un rang : les clés de
	// Stops ne sont pas contiguës côté Navigator (relevé le 18/12/2026, un train
	// de Midway porte 0,1,2,…,6,9,10,…,15 — les index 7, 8, 16 et 17 manquent).
	// Les conserver tels quels permet de recouper avec l'horaire Create au lot 2.
	ScheduleIndex int
	// StationName est le nom du quai tel que l'horaire le porte. Navigator ne
	// stocke pas d'UUID de gare ici : le rattachement se fait par nom, comme pour
	// les membres d'un groupe.
	StationName string
	// DwellTicks est le temps d'arrêt mesuré en gare, DwellResidual non compris.
	DwellTicks int64
	// LegTicks est le temps de trajet mesuré depuis l'arrêt précédent, pris dans
	// Leg/Reference — la valeur de référence que Navigator tient à jour, et non
	// l'historique brut, qui est vide sur les deux maps.
	//
	// Nil quand le trajet n'a JAMAIS été chronométré : Navigator écrit alors −1,
	// sur 19 des 379 arrêts des deux maps. Un pointeur et non un zéro, parce que
	// « pas de mesure » et « mesuré à 0 tick » doivent rester distinguables — le
	// lot 0 §I exige d'afficher en permanence le caractère mesuré ou estimé d'un
	// temps (écart E-05), et extrait_measured_time.leg_ticks est nullable pour
	// cela. Le zéro effacerait l'information au moment même de la lire.
	LegTicks *int64
	// Visits est le nombre de passages ayant servi à établir la mesure. Il dit
	// quelle confiance lui accorder : une mesure à 1 visite vaut moins qu'une
	// mesure à 108.
	Visits int
}

// TrainService is a train's service state, as Navigator tracks it.
//
// Distinct de model.Train, qui vient de Create : ces champs n'existent que si
// Navigator est actif, et un train peut être présent dans Create sans l'être
// ici — relevé le 18/12/2026, Midway compte 38 trains dans create_tracks.dat
// pour 30 dans train_data.nbt.
type TrainService struct {
	TrainUUID string
	// TotalDuration est la durée mesurée d'un tour complet, en ticks.
	//
	// Nil tant que le tour n'a jamais été bouclé, cas où Navigator écrit −1 :
	// relevé du 18/12/2026, 4 trains sur les 31 des deux maps. Même convention et
	// même traitement que MeasuredTime.LegTicks, la colonne total_duration étant
	// nullable elle aussi.
	TotalDuration *int64
	// State est l'état de service tel que Navigator l'écrit : « IN_SERVICE » sur
	// les 30 trains de Midway. Conservé en texte brut faute de connaître les
	// autres valeurs possibles.
	State string
	// DelayOffset est le retard accumulé, en ticks. Aucune sentinelle relevée :
	// les 31 trains des deux maps portent une valeur positive ou nulle.
	DelayOffset int64
}
