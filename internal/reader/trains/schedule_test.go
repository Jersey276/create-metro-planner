package trains

import (
	"errors"
	"strings"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/nbt"
)

func scheduled(w *model.World) []model.Train {
	var out []model.Train
	for _, t := range w.Trains {
		if t.Schedule != nil {
			out = append(out, t)
		}
	}
	return out
}

// R-11 : le point de passage d'Elderland se reconnaît à son instruction, et n'a
// pas de temps d'arrêt. Les deux arrêts portent 20 secondes, soit 400 ticks.
func TestElderlandScheduleHasItsWaypoint(t *testing.T) {
	trains := scheduled(world(t, "elderland"))
	if len(trains) != 1 {
		t.Fatalf("%d trains avec horaire, attendu 1", len(trains))
	}
	sch := trains[0].Schedule
	if !sch.Cyclic {
		t.Error("horaire lu non cyclique")
	}
	want := []struct {
		kind  model.EntryKind
		dest  string
		dwell int64 // -1 : pas de condition de délai
	}{
		{model.EntryWaypoint, "Passage du tunnel", -1},
		{model.EntryStop, "Earlington 2", 400},
		{model.EntryOther, "", -1},
		{model.EntryStop, "Elderland Roverside 1", 400},
		{model.EntryOther, "", -1},
	}
	if len(sch.Entries) != len(want) {
		t.Fatalf("%d entrées, attendu %d", len(sch.Entries), len(want))
	}
	for i, w := range want {
		e := sch.Entries[i]
		dwell := int64(-1)
		if e.DwellTicks != nil {
			dwell = *e.DwellTicks
		}
		if e.Index != i || e.Kind != w.kind || e.Destination != w.dest || dwell != w.dwell {
			t.Errorf("entrée %d = {%d %s %q %d}, attendu {%d %s %q %d}",
				i, e.Index, e.Kind, e.Destination, dwell, i, w.kind, w.dest, w.dwell)
		}
	}
	if sch.Entries[2].Instruction != "create:rename" {
		t.Errorf("instruction brute = %q, attendu create:rename", sch.Entries[2].Instruction)
	}
}

// Sur Midway, 30 trains portent un horaire et 68 sections, rattachées à 10
// lignes ; les délais en minutes sont convertis (2 minutes = 2 400 ticks).
func TestMidwaySchedulesCarryTheirSections(t *testing.T) {
	trains := scheduled(world(t, "midway"))
	if len(trains) != 30 {
		t.Errorf("%d trains avec horaire, attendu 30", len(trains))
	}
	sections, minutes := 0, 0
	lines := map[string]bool{}
	for _, tr := range trains {
		for _, e := range tr.Schedule.Entries {
			if e.Kind == model.EntrySection {
				sections++
				lines[e.LineUUID] = true
				if e.CategoryUUID == "" {
					t.Errorf("section sans catégorie dans %s", tr.UUID)
				}
			}
			if e.DwellTicks != nil && *e.DwellTicks == 2400 {
				minutes++
			}
		}
	}
	if sections != 68 || len(lines) != 10 {
		t.Errorf("%d sections pour %d lignes, attendu 68 et 10", sections, len(lines))
	}
	if minutes != 41 {
		t.Errorf("%d délais de 2 minutes, attendu 41", minutes)
	}
}

// Un horaire absent est normal ; un horaire du mauvais type est une anomalie,
// qui ne doit pas se lire comme une absence.
func TestAScheduleOfTheWrongTypeIsAnError(t *testing.T) {
	absent := nbt.Compound{"Runtime": nbt.Compound{}}
	if sch, err := parseSchedule(absent); sch != nil || err != nil {
		t.Errorf("horaire absent : %v, %v ; attendu nil, nil", sch, err)
	}
	wrong := nbt.Compound{"Runtime": nbt.Compound{"Schedule": "pas un compound"}}
	if _, err := parseSchedule(wrong); !errors.Is(err, nbt.ErrWrongType) {
		t.Errorf("horaire du mauvais type : %v, attendu ErrWrongType", err)
	}
}

func delayEntry(delay nbt.Compound) nbt.Compound {
	return nbt.Compound{
		"Instruction": nbt.Compound{"Id": "create:destination", "Data": nbt.Compound{"Text": "A"}},
		"Conditions":  []any{[]any{delay}},
	}
}

// Un délai illisible ne fait pas échouer la lecture : l'entrée est gardée,
// sans temps d'arrêt, et l'anomalie la nomme. La convertir au hasard fausserait
// le temps d'arrêt ; échouer ferait perdre toute la sauvegarde.
func TestAnUnreadableDelayIsKeptAsAnAnomaly(t *testing.T) {
	cases := map[string]nbt.Compound{
		"unité inconnue": delayEntry(nbt.Compound{
			"Id": "create:delay", "Data": nbt.Compound{"Value": int32(5), "TimeUnit": int32(9)},
		}),
		"unité absente": delayEntry(nbt.Compound{
			"Id": "create:delay", "Data": nbt.Compound{"Value": int32(5)},
		}),
		"groupe mal formé": {
			"Instruction": nbt.Compound{"Id": "create:destination", "Data": nbt.Compound{"Text": "A"}},
			"Conditions":  []any{"pas une liste"},
		},
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			sch, err := parseSchedule(nbt.Compound{"Runtime": nbt.Compound{
				"Schedule": nbt.Compound{"Entries": []any{raw}},
			}})
			if err != nil {
				t.Fatalf("lecture : %v, attendu aucune erreur", err)
			}
			e := sch.Entries[0]
			if e.DwellTicks != nil || e.Anomaly == "" || e.Destination != "A" {
				t.Errorf("entrée = %+v, attendu gardée, sans délai, avec une anomalie", e)
			}
		})
	}
	unit := parseEntry(delayEntry(nbt.Compound{
		"Id": "create:delay", "Data": nbt.Compound{"Value": int32(5), "TimeUnit": int32(9)},
	}), 0)
	if !strings.Contains(unit.Anomaly, "9") {
		t.Errorf("anomalie %q : attendu qu'elle nomme l'unité 9", unit.Anomaly)
	}
}

// Une section dont la ligne est un UUID nul ne désigne aucune ligne : la
// prendre au mot créerait une ligne fantôme 00000000-….
func TestANilLineUUIDMeansNoLine(t *testing.T) {
	zero := []int32{0, 0, 0, 0}
	e := parseEntry(nbt.Compound{"Instruction": nbt.Compound{
		"Id":   "createrailwaysnavigator:travel_section",
		"Data": nbt.Compound{"TrainLine": zero, "TrainCategory": zero},
	}}, 0)
	if e.Kind != model.EntrySection || e.LineUUID != "" || e.CategoryUUID != "" {
		t.Errorf("section = %+v, attendu une section sans ligne ni catégorie", e)
	}
}
