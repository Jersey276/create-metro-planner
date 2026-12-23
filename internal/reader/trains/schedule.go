package trains

import (
	"errors"
	"fmt"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/nbt"
)

// Les instructions d'horaire que l'outil interprète. Le classement se fait sur
// l'Id et jamais sur les conditions : un point de passage se reconnaît à son
// instruction, l'absence de délai n'en est qu'une conséquence.
var kindByInstruction = map[string]model.EntryKind{
	"create:destination":                     model.EntryStop,
	"railways:waypoint_destination":          model.EntryWaypoint,
	"createrailwaysnavigator:travel_section": model.EntrySection,
}

// Unités de create:delay, par ordinal de l'énumération TimeUnit de Create.
var ticksPerUnit = map[int64]int64{
	0: 1,    // ticks
	1: 20,   // secondes
	2: 1200, // minutes
}

// parseSchedule reads Runtime/Schedule, or returns nil for a train without one.
//
// Un horaire absent est normal (train garé, draisine) ; un horaire du mauvais
// type est une anomalie, remontée plutôt que lue comme une absence.
func parseSchedule(t nbt.Compound) (*model.Schedule, error) {
	sch, err := nbt.GetCompound(t, "Runtime", "Schedule")
	if err != nil {
		if errors.Is(err, nbt.ErrFieldMissing) {
			return nil, nil
		}
		return nil, fmt.Errorf("Runtime/Schedule : %w", err)
	}
	raw, err := nbt.GetList(sch, "Entries")
	if err != nil && !errors.Is(err, nbt.ErrFieldMissing) {
		return nil, fmt.Errorf("Runtime/Schedule/Entries : %w", err)
	}

	out := &model.Schedule{
		Cyclic:  nbt.GetBoolOr(sch, false, "Cyclic"),
		Entries: make([]model.ScheduleEntry, 0, len(raw)),
	}
	for i, ev := range raw {
		e, ok := ev.(nbt.Compound)
		if !ok {
			return nil, fmt.Errorf("Runtime/Schedule/Entries[%d] n'est pas un compound", i)
		}
		entry, err := parseEntry(e, i)
		if err != nil {
			return nil, fmt.Errorf("Runtime/Schedule/Entries[%d] : %w", i, err)
		}
		out.Entries = append(out.Entries, entry)
	}
	return out, nil
}

func parseEntry(e nbt.Compound, index int) (model.ScheduleEntry, error) {
	id := nbt.GetStringOr(e, "", "Instruction", "Id")
	kind, known := kindByInstruction[id]
	if !known {
		kind = model.EntryOther
	}
	entry := model.ScheduleEntry{Index: index, Kind: kind, Instruction: id}

	switch kind {
	case model.EntryStop, model.EntryWaypoint:
		entry.Destination = nbt.GetStringOr(e, "", "Instruction", "Data", "Text")
		dwell, err := dwellTicks(e)
		if err != nil {
			return entry, err
		}
		entry.DwellTicks = dwell
	case model.EntrySection:
		entry.LineUUID = nbt.GetUUIDOr(e, "", "Instruction", "Data", "TrainLine")
		entry.CategoryUUID = nbt.GetUUIDOr(e, "", "Instruction", "Data", "TrainCategory")
		entry.IncludePrevious = nbt.GetBoolOr(e, false, "Instruction", "Data", "IncludePreviousStation")
	}
	return entry, nil
}

// dwellTicks returns the first create:delay of an entry, in ticks.
//
// Conditions est une liste de groupes : les groupes s'enchaînent en « ou », les
// conditions d'un groupe en « et ». Les deux maps n'en portent qu'un par entrée ;
// c'est le premier délai rencontré qui fait foi.
func dwellTicks(e nbt.Compound) (*int64, error) {
	groups, err := nbt.GetList(e, "Conditions")
	if err != nil {
		if errors.Is(err, nbt.ErrFieldMissing) {
			return nil, nil
		}
		return nil, fmt.Errorf("conditions : %w", err)
	}
	for _, gv := range groups {
		group, ok := gv.([]any)
		if !ok {
			return nil, fmt.Errorf("conditions : groupe de type %T", gv)
		}
		for _, cv := range group {
			c, ok := cv.(nbt.Compound)
			if !ok || nbt.GetStringOr(c, "", "Id") != "create:delay" {
				continue
			}
			unit := nbt.GetIntOr(c, -1, "Data", "TimeUnit")
			factor, ok := ticksPerUnit[unit]
			if !ok {
				return nil, fmt.Errorf("create:delay : unité de temps %d inconnue", unit)
			}
			ticks := nbt.GetIntOr(c, 0, "Data", "Value") * factor
			return &ticks, nil
		}
	}
	return nil, nil
}
