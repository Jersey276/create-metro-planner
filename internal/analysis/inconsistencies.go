package analysis

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/Jersey276/create-metro-planner/internal/model"
)

// FindInconsistencies lists what looks wrong in the lines, schedules and trains.
//
// Appelée après DeriveLines, dont elle lit les rattachements. Rien n'est
// corrigé : chaque constat est signalé, et la décision reste au joueur.
func FindInconsistencies(w *model.World) {
	var out []model.Inconsistency
	out = append(out, destinationIssues(w)...)
	out = append(out, scheduleIssues(w)...)
	out = append(out, attachmentIssues(w)...)
	out = append(out, unmeasuredIssues(w)...)
	w.Inconsistencies = out
}

// destinationIssues flags the line stops whose destination names no platform at all.
//
// Des quais homonymes que le graphe ne départage pas laissent aussi l'arrêt
// sans gare, mais Create y envoie le train vers le quai libre : ce n'est pas une
// incohérence. Une destination à joker (« Gare* ») non plus, dès qu'un quai y
// répond.
func destinationIssues(w *model.World) []model.Inconsistency {
	stations := indexStations(w.Stations)
	groups := map[string]bool{}
	for _, g := range w.Groups {
		groups[g.Name] = true
	}
	var out []model.Inconsistency
	for _, l := range w.Lines {
		for _, s := range l.Stops {
			if s.StationUUID != "" || len(stations[s.Destination]) > 0 || anyStationMatches(w.Stations, s.Destination) {
				continue
			}
			kind := model.KindStationNotFound
			if groups[s.Destination] {
				kind = model.KindDestinationIsGroup
			}
			out = append(out, model.Inconsistency{
				Kind: kind, Severity: model.SeverityWarning,
				EntityType: "line", EntityUUID: l.UUID,
				ScheduleIndex: entryIndex(s.ScheduleIndex), Detail: s.Destination,
			})
		}
	}
	return out
}

// anyStationMatches reads a destination as Create does: « * » stands for any
// run of characters, the rest must match exactly, case included.
func anyStationMatches(stations []model.Station, destination string) bool {
	if !strings.Contains(destination, "*") {
		return false
	}
	parts := strings.Split(destination, "*")
	for i, p := range parts {
		parts[i] = regexp.QuoteMeta(p)
	}
	re := regexp.MustCompile("^" + strings.Join(parts, ".*") + "$")
	for _, s := range stations {
		if re.MatchString(s.Name) {
			return true
		}
	}
	return false
}

// scheduleIssues flags, train by train, what its schedule says about itself.
//
// Un train dont l'horaire diffère de celui du train de référence de sa ligne
// est signalé : la desserte et la jointure des temps mesurés, par index
// d'horaire, supposent qu'ils sont identiques.
func scheduleIssues(w *model.World) []model.Inconsistency {
	ref := referenceTrains(w.Trains)
	var out []model.Inconsistency
	for _, i := range byUUID(w.Trains) {
		t := &w.Trains[i]
		if t.Schedule == nil {
			continue
		}
		train := func(kind model.InconsistencyKind, sev model.Severity, at *int, detail string) {
			out = append(out, model.Inconsistency{
				Kind: kind, Severity: sev, EntityType: "train", EntityUUID: t.UUID,
				ScheduleIndex: at, Detail: detail,
			})
		}
		if !t.Schedule.Cyclic {
			if stops := stopEntries(t.Schedule.Entries); len(stops) > 0 {
				train(model.KindScheduleNotCyclic, model.SeverityWarning, nil,
					fmt.Sprintf("%s → %s", stops[0].Destination, stops[len(stops)-1].Destination))
			}
		}
		for _, e := range t.Schedule.Entries {
			if e.Anomaly != "" {
				train(model.KindScheduleAnomaly, model.SeverityWarning, entryIndex(e.Index), e.Anomaly)
			}
			if e.Kind == model.EntrySection && e.LineUUID == "" {
				train(model.KindSectionWithoutLine, model.SeverityInfo, entryIndex(e.Index), "")
			}
		}
		for _, l := range t.LineUUIDs {
			r := ref[l]
			if r != t && r.Schedule != nil && !sameSchedule(t.Schedule, r.Schedule) {
				train(model.KindScheduleDivergent, model.SeverityWarning, nil, r.UUID)
				break
			}
		}
	}
	return out
}

// sameSchedule compares what the desserte and the measured times rest on.
//
// Les temps d'arrêt n'en font pas partie : les modifier ne change pas la ligne.
func sameSchedule(a, b *model.Schedule) bool {
	if a.Cyclic != b.Cyclic {
		return false
	}
	return slices.EqualFunc(a.Entries, b.Entries, func(x, y model.ScheduleEntry) bool {
		return x.Index == y.Index && x.Kind == y.Kind &&
			x.Destination == y.Destination && x.LineUUID == y.LineUUID
	})
}

// attachmentIssues flags the active lines without a train and the trains without a line.
//
// Une ligne historique n'a plus de train par définition, et n'est pas signalée.
func attachmentIssues(w *model.World) []model.Inconsistency {
	served := map[string]bool{}
	var out []model.Inconsistency
	for _, i := range byUUID(w.Trains) {
		t := w.Trains[i]
		for _, l := range t.LineUUIDs {
			served[l] = true
		}
		if len(t.LineUUIDs) == 0 {
			out = append(out, model.Inconsistency{
				Kind: model.KindTrainWithoutLine, Severity: model.SeverityInfo,
				EntityType: "train", EntityUUID: t.UUID, Detail: t.Name,
			})
		}
	}
	for _, l := range w.Lines {
		if l.Status == model.StatusActive && !served[l.UUID] {
			out = append(out, model.Inconsistency{
				Kind: model.KindLineWithoutTrain, Severity: model.SeverityInfo,
				EntityType: "line", EntityUUID: l.UUID, Detail: l.RawName,
			})
		}
	}
	return out
}

// unmeasuredIssues flags the lines on which Navigator timed no leg at all.
//
// Tant que Navigator n'a chronométré aucun trajet dans la sauvegarde, entrées à
// -1 comprises, chaque ligne serait signalée sans rien apprendre au joueur.
func unmeasuredIssues(w *model.World) []model.Inconsistency {
	timed := map[string]map[int]bool{}
	for _, m := range w.Measured {
		if m.LegTicks == nil {
			continue
		}
		if timed[m.TrainUUID] == nil {
			timed[m.TrainUUID] = map[int]bool{}
		}
		timed[m.TrainUUID][m.ScheduleIndex] = true
	}
	if len(timed) == 0 {
		return nil
	}
	trains := map[string][]string{}
	for _, t := range w.Trains {
		for _, l := range t.LineUUIDs {
			trains[l] = append(trains[l], t.UUID)
		}
	}

	var out []model.Inconsistency
	for _, l := range w.Lines {
		if len(trains[l.UUID]) == 0 || lineIsTimed(l, trains[l.UUID], timed) {
			continue
		}
		out = append(out, model.Inconsistency{
			Kind: model.KindLineUnmeasured, Severity: model.SeverityInfo,
			EntityType: "line", EntityUUID: l.UUID, Detail: l.RawName,
		})
	}
	return out
}

func lineIsTimed(l model.Line, trains []string, timed map[string]map[int]bool) bool {
	for _, t := range trains {
		for _, s := range l.Stops {
			if timed[t][s.ScheduleIndex] {
				return true
			}
		}
	}
	return false
}

func entryIndex(i int) *int { return &i }
