package analysis

import (
	"slices"
	"strings"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/model"
)

// found lists the inconsistencies as « kind entity detail », sorted.
func found(w *model.World) []string {
	var out []string
	for _, c := range w.Inconsistencies {
		out = append(out, string(c.Kind)+" "+c.EntityUUID+" "+c.Detail)
	}
	slices.Sort(out)
	return out
}

func has(t *testing.T, w *model.World, want string) model.Inconsistency {
	t.Helper()
	for _, c := range w.Inconsistencies {
		if string(c.Kind)+" "+c.EntityUUID+" "+c.Detail == want {
			return c
		}
	}
	t.Fatalf("%q absente ; relevé : %v", want, found(w))
	return model.Inconsistency{}
}

// R-51 : une destination qu'aucune gare ne porte reste un arrêt de la ligne,
// avec son texte brut, et devient une incohérence. Deux quais homonymes sur le
// même graphe laissent aussi l'arrêt sans gare, mais ne sont pas signalés.
func TestAStationNotFoundIsKeptAndFlagged(t *testing.T) {
	w := &model.World{
		Stations: []model.Station{
			{UUID: "a", Name: "A", GraphUUID: "g"},
			{UUID: "k1", Name: "Kalington", GraphUUID: "g"},
			{UUID: "k2", Name: "Kalington", GraphUUID: "g"},
		},
		Groups: []model.StationGroup{{UUID: "grp", Name: "Hermes"}},
		Trains: []model.Train{{UUID: "t1", GraphUUID: "g", Schedule: cyclic(
			stop(0, "A"), stop(1, "Gare fantôme"), stop(2, "Kalington"), stop(3, "Hermes"),
		)}},
	}
	DeriveLines(w)
	FindInconsistencies(w)

	line := w.Lines[0]
	if got := destinations(line); !slices.Equal(got, []string{"A", "Gare fantôme", "Kalington", "Hermes"}) {
		t.Fatalf("desserte = %v : l'arrêt introuvable doit être conservé", got)
	}
	if line.Stops[1].StationUUID != "" || line.Stops[2].StationUUID != "" {
		t.Fatalf("gares résolues : %q et %q, attendu aucune", line.Stops[1].StationUUID, line.Stops[2].StationUUID)
	}

	c := has(t, w, "station_not_found "+line.UUID+" Gare fantôme")
	if c.Severity != model.SeverityWarning || c.ScheduleIndex == nil || *c.ScheduleIndex != 1 {
		t.Errorf("gare introuvable : niveau %s, index %v ; attendu warning à l'index 1", c.Severity, c.ScheduleIndex)
	}
	has(t, w, "destination_is_group "+line.UUID+" Hermes")
	for _, s := range found(w) {
		if s == "station_not_found "+line.UUID+" Kalington" {
			t.Error("deux quais homonymes signalés comme une gare introuvable")
		}
	}
}

func TestScheduleInconsistencies(t *testing.T) {
	odd := stop(1, "B")
	odd.DwellTicks, odd.Anomaly = nil, "unité de délai 7 inconnue"
	w := &model.World{
		Stations: []model.Station{{UUID: "a", Name: "A"}, {UUID: "b", Name: "B"}, {UUID: "c", Name: "C"}},
		Lines: []model.Line{
			{UUID: "l1", Origin: model.OriginNavigator, Status: model.StatusActive},
			{UUID: "vide", Origin: model.OriginNavigator, Status: model.StatusActive, RawName: "En construction"},
			{UUID: "vieille", Origin: model.OriginNavigator, Status: model.StatusHistorical},
		},
		Trains: []model.Train{
			{UUID: "t1", Schedule: cyclic(travel(0, "l1", false), stop(1, "A"), stop(2, "B"))},
			// Même ligne, mais un arrêt de plus : la jointure par index ne tient plus.
			{UUID: "t2", Schedule: cyclic(travel(0, "l1", false), stop(1, "A"), stop(2, "B"), stop(3, "C"))},
			{UUID: "t3", Schedule: &model.Schedule{Entries: []model.ScheduleEntry{
				stop(0, "A"), odd, travel(2, "", false), stop(3, "C"),
			}}},
			{UUID: "t4", Name: "Rame de dépôt"},
		},
	}
	DeriveLines(w)
	FindInconsistencies(w)

	has(t, w, "schedule_divergent t2 t1")
	has(t, w, "schedule_not_cyclic t3 A → C")
	has(t, w, "schedule_entry_anomaly t3 unité de délai 7 inconnue")
	if c := has(t, w, "section_without_line t3 "); c.Severity != model.SeverityInfo {
		t.Errorf("section sans ligne : niveau %s, attendu info", c.Severity)
	}
	if c := has(t, w, "train_without_line t4 Rame de dépôt"); c.Severity != model.SeverityInfo {
		t.Errorf("train sans ligne : niveau %s, attendu info", c.Severity)
	}
	has(t, w, "line_without_train vide En construction")
	for _, s := range found(w) {
		if s == "line_without_train vieille " || s == "schedule_divergent t1 t1" {
			t.Errorf("signalement à tort : %s", s)
		}
	}
}

// Une ligne n'est signalée non mesurée que si Navigator suit des trains : sur
// une map sans lui, toutes le seraient.
func TestALineWithoutAnyMeasuredLegIsFlagged(t *testing.T) {
	world := func(measured ...model.MeasuredTime) *model.World {
		w := &model.World{
			Stations: []model.Station{{UUID: "a", Name: "A"}, {UUID: "b", Name: "B"}},
			Lines: []model.Line{
				{UUID: "l1", Origin: model.OriginNavigator, Status: model.StatusActive},
				{UUID: "l2", Origin: model.OriginNavigator, Status: model.StatusActive},
			},
			Trains: []model.Train{
				{UUID: "t1", Schedule: cyclic(travel(0, "l1", false), stop(1, "A"), travel(2, "l2", false), stop(3, "B"))},
			},
			Measured: measured,
		}
		DeriveLines(w)
		FindInconsistencies(w)
		return w
	}

	w := world(
		model.MeasuredTime{TrainUUID: "t1", ScheduleIndex: 1, LegTicks: ticks(600)},
		model.MeasuredTime{TrainUUID: "t1", ScheduleIndex: 3}, // −1 dans la sauvegarde
	)
	has(t, w, "line_unmeasured l2 ")
	for _, s := range found(w) {
		if s == "line_unmeasured l1 " {
			t.Error("l1 a un trajet mesuré et se trouve signalée")
		}
	}

	if got := found(world()); slices.ContainsFunc(got, func(s string) bool { return strings.HasPrefix(s, "line_unmeasured") }) {
		t.Errorf("sans aucune mesure, des lignes sont signalées : %v", got)
	}
	// Navigator installé mais aucun trajet encore chronométré : tout vaut −1.
	unmeasured := world(model.MeasuredTime{TrainUUID: "t1", ScheduleIndex: 1}, model.MeasuredTime{TrainUUID: "t1", ScheduleIndex: 3})
	if got := found(unmeasured); slices.ContainsFunc(got, func(s string) bool { return strings.HasPrefix(s, "line_unmeasured") }) {
		t.Errorf("sans aucun trajet chronométré, des lignes sont signalées : %v", got)
	}
}

// Create accepte « * » dans une destination : un arrêt « Gare* » atteint « Gare 1 »
// en jeu, il n'est pas introuvable. Un joker qui ne répond à aucun quai l'est.
func TestAWildcardDestinationIsNotFlaggedWhenAPlatformMatches(t *testing.T) {
	w := &model.World{
		Stations: []model.Station{{UUID: "g1", Name: "Gare 1", GraphUUID: "g"}, {UUID: "g2", Name: "Gare 2", GraphUUID: "g"}},
		Trains: []model.Train{{UUID: "t1", GraphUUID: "g", Schedule: cyclic(
			stop(0, "Gare*"), stop(1, "Port*"), stop(2, "gare*"),
		)}},
	}
	DeriveLines(w)
	FindInconsistencies(w)

	line := w.Lines[0]
	has(t, w, "station_not_found "+line.UUID+" Port*")
	has(t, w, "station_not_found "+line.UUID+" gare*") // la casse compte, comme en jeu
	for _, s := range found(w) {
		if s == "station_not_found "+line.UUID+" Gare*" {
			t.Error("une destination à joker qui atteint un quai est signalée introuvable")
		}
	}
}
