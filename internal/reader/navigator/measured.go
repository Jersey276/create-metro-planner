package navigator

import (
	"errors"
	"fmt"
	"sort"
	"strconv"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/nbt"
)

// parseMeasured reads the times Navigator measured in game (écart E-05).
//
// Navigator chronomètre chaque arrêt et chaque trajet au fil des passages :
// accélérations, freinages et attentes aux signaux comprises. C'est une donnée
// qu'aucune estimation ne reproduit, d'où la règle « la mesure prime,
// l'estimation est un repli ».
// Un train que Navigator ignore n'est pas une anomalie : c'est un train sans
// horaire suivi.
func parseMeasured(trainData nbt.Compound) ([]model.MeasuredTime, []model.TrainService, error) {
	trains, err := nbt.GetCompound(trainData, keyTrains)
	if err != nil {
		return nil, nil, fmt.Errorf("navigator: %s : %w", keyTrains, err)
	}

	times := make([]model.MeasuredTime, 0, len(trains))
	services := make([]model.TrainService, 0, len(trains))
	for _, uuid := range sortedKeys(trains) {
		t, err := nbt.GetCompound(trains, uuid)
		if err != nil {
			return nil, nil, fmt.Errorf("navigator: %s/%s : %w", keyTrains, uuid, err)
		}
		// La clé du compound porte l'UUID du train, que TrainId répète.
		services = append(services, model.TrainService{
			TrainUUID:     uuid,
			TotalDuration: measuredTicks(t, "TotalDuration"),
			State:         nbt.GetStringOr(t, "", "ServiceState"),
			DelayOffset:   nbt.GetIntOr(t, 0, "DelayOffset"),
		})

		stops, err := parseStops(t, uuid)
		if err != nil {
			return nil, nil, err
		}
		times = append(times, stops...)
	}
	return times, services, nil
}

// parseStops reads one train's measured stops, ordered by schedule index.
//
// Stops est un compound dont les clés sont les index de l'horaire écrits en
// TEXTE, et ces index ne sont pas contigus : les trier comme des chaînes
// donnerait 0, 1, 10, 11, 2… d'où la conversion.
func parseStops(t nbt.Compound, trainUUID string) ([]model.MeasuredTime, error) {
	stops, err := nbt.GetCompound(t, "Stops")
	if err != nil {
		if !errors.Is(err, nbt.ErrFieldMissing) {
			return nil, fmt.Errorf("navigator: %s/%s/Stops : %w", keyTrains, trainUUID, err)
		}
		// Un train sans arrêt mesuré est normal : il vient d'être mis en service.
		return nil, nil
	}

	out := make([]model.MeasuredTime, 0, len(stops))
	for _, key := range sortedKeys(stops) {
		idx, err := strconv.Atoi(key)
		if err != nil {
			return nil, fmt.Errorf("navigator: %s/%s/Stops : la clé %q n'est pas un index : %w",
				keyTrains, trainUUID, key, err)
		}
		s, err := nbt.GetCompound(stops, key)
		if err != nil {
			return nil, fmt.Errorf("navigator: %s/%s/Stops/%s : %w", keyTrains, trainUUID, key, err)
		}
		out = append(out, model.MeasuredTime{
			TrainUUID:     trainUUID,
			ScheduleIndex: idx,
			StationName:   nbt.GetStringOr(s, "", "Station"),
			DwellTicks:    nbt.GetIntOr(s, 0, "Dwell"),
			// Leg porte History, Reference et Residual : c'est Reference qui
			// porte la mesure retenue, History étant vidé une fois la référence
			// établie.
			LegTicks: measuredTicks(s, "Leg", "Reference"),
			Visits:   int(nbt.GetIntOr(s, 0, "Visits")),
		})
	}
	// Trié par index de l'horaire et non par clé textuelle, qui rangerait les
	// arrêts dans un ordre sans rapport avec le parcours.
	sort.Slice(out, func(i, j int) bool { return out[i].ScheduleIndex < out[j].ScheduleIndex })
	return out, nil
}

// measuredTicks reads a duration Navigator measures, nil when it never has.
//
// Navigator écrit −1 pour « pas encore chronométré », sur plusieurs champs :
// une seule fonction décide donc ce que vaut cette sentinelle.
//
// Le repli est nil et non 0 : « pas de mesure » et « mesuré à 0 tick » doivent
// rester distinguables, et les colonnes du schéma sont nullables pour cela.
//
// Le critère est la sentinelle et NON le compte de visites : l'équivalence
// « jamais mesuré ⇔ zéro visite » est fausse dans un sens, un arrêt pouvant
// porter visits=1 avec Reference=-1.
func measuredTicks(c nbt.Compound, path ...string) *int64 {
	v, err := nbt.GetInt(c, path...)
	if err != nil || v < 0 {
		return nil
	}
	return &v
}
