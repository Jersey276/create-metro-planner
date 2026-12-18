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
//
// Relevé du 18/12/2026 : Midway porte 30 trains pour 376 arrêts mesurés, jusqu'à
// 109 visites par arrêt. Elderland en porte un seul, à 3 arrêts et 1 visite —
// son global_settings est vide, mais son train_data ne l'est pas, ce qui montre
// que les deux fichiers s'évaluent séparément.
//
// Les 30 trains de Navigator correspondent tous à un train de create_tracks.dat,
// qui en compte 38 : un train que Navigator ignore n'est pas une anomalie, c'est
// un train sans horaire suivi.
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
		// La clé du compound est l'UUID du train, et TrainId porte le même :
		// vérifié le 18/12/2026, zéro écart sur les 31 trains des deux maps.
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
// Stops est un compound dont les clés sont les index de l'horaire ÉCRITS EN
// TEXTE, et ces index ne sont pas contigus : les 30 trains de Midway en ont tous
// des trous (relevé du 18/12/2026, index maximum 18 pour au plus 15 arrêts). Les
// trier comme des chaînes donnerait 0, 1, 10, 11, 2… d'où la conversion.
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
			// Leg est un compound à trois clés — History, Reference, Seeded — et
			// c'est Reference qui porte la mesure retenue. History est un
			// TAG_Int_Array vide sur les deux maps : Navigator le vide une fois
			// la référence établie.
			LegTicks: measuredTicks(s, "Leg", "Reference"),
			Visits:   int(nbt.GetIntOr(s, 0, "Visits")),
		})
	}
	// Trié par index de l'horaire, et non par clé textuelle : sortedKeys les rend
	// dans l'ordre lexicographique (0, 1, 10, 11, 2…), qui n'est pas celui du
	// parcours. C'est l'ordre du parcours qui a un sens pour un temps de trajet.
	sort.Slice(out, func(i, j int) bool { return out[i].ScheduleIndex < out[j].ScheduleIndex })
	return out, nil
}

// measuredTicks reads a duration Navigator measures, nil when it never has.
//
// Navigator écrit −1 pour « pas encore chronométré », et la convention vaut pour
// PLUSIEURS champs, pas seulement pour un : relevé du 18/12/2026, 19 des 379
// arrêts portent Leg/Reference = −1, et 4 des 31 trains portent
// TotalDuration = −1. Les traiter champ par champ a déjà produit une
// incohérence — la revue du 18/12 a trouvé LegTicks normalisé et TotalDuration
// rendu brut —, d'où une seule fonction qui décide ce que vaut −1.
//
// Le repli est nil et non 0 : « pas de mesure » et « mesuré à 0 tick » doivent
// rester distinguables, le lot 0 §I exigeant d'afficher en permanence le
// caractère mesuré ou estimé d'un temps (écart E-05). Les deux colonnes du
// schéma sont nullables pour cela.
//
// Le critère est la sentinelle elle-même et NON le compte de visites, qui serait
// pourtant tentant : l'équivalence « jamais mesuré ⇔ zéro visite » est fausse
// dans un sens. Un arrêt d'Elderland porte visits=1 avec Leg/Reference=-1 — le
// train y est passé une fois sans que le trajet soit retenu. Visits reste donc
// relevé tel quel, et c'est lui qui dit quelle confiance accorder à la mesure.
func measuredTicks(c nbt.Compound, path ...string) *int64 {
	v, err := nbt.GetInt(c, path...)
	if err != nil || v < 0 {
		return nil
	}
	return &v
}
