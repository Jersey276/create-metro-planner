package sync

import (
	"database/sql"
	"fmt"
	"sort"

	"github.com/Jersey276/create-metro-planner/internal/model"
)

// tracked entity types, those a player can annotate.
//
// Le rapport ne couvre pas tout ce qui est extrait : un canton ajouté n'apprend
// rien au joueur, alors qu'une gare disparue invalide peut-être son plan. Ce
// sont exactement les entités qu'une table saisi_* référence.
const (
	entityStation = "station"
	entityLine    = "line"
	entityTrain   = "train"
)

// snapshot is the state the report compares against, read before the wipe.
//
// Il faut relever AVANT de vider : la reconstruction n'est pas un diff appliqué
// à l'existant, elle écrase. Seuls les champs comparés sont retenus, inutile de
// recharger un réseau entier en mémoire pour en rapprocher trois colonnes.
type snapshot struct {
	stations map[string]map[string]string
	lines    map[string]map[string]string
	trains   map[string]map[string]string
}

// takeSnapshot reads the comparable fields of the tracked entities.
func takeSnapshot(tx *sql.Tx) (*snapshot, error) {
	s := &snapshot{}
	var err error
	if s.stations, err = readFields(tx,
		`SELECT uuid, name, graph_uuid, block_x, block_y, block_z FROM extrait_station`,
		"name", "graph_uuid", "block_x", "block_y", "block_z"); err != nil {
		return nil, err
	}
	if s.lines, err = readFields(tx,
		`SELECT uuid, raw_name, raw_color, category, status FROM extrait_line`,
		"raw_name", "raw_color", "category", "status"); err != nil {
		return nil, err
	}
	if s.trains, err = readFields(tx,
		`SELECT uuid, name, line_uuid, graph_uuid, carriage_count FROM extrait_train`,
		"name", "line_uuid", "graph_uuid", "carriage_count"); err != nil {
		return nil, err
	}
	return s, nil
}

// readFields loads one row per UUID, the first column being that UUID.
//
// Les valeurs passent par des chaînes nulles et non par leurs types réels : le
// rapport les stocke en TEXT, et une comparaison de chaînes suffit à dire qu'un
// champ a bougé. Un NULL devient la chaîne vide, qui est aussi ce que le modèle
// porte pour un champ absent : nullString écrit NULL pour une chaîne vide, les
// deux représentations se rejoignent donc et la comparaison reste symétrique.
func readFields(tx *sql.Tx, query string, fields ...string) (map[string]map[string]string, error) {
	rows, err := tx.Query(query)
	if err != nil {
		return nil, fmt.Errorf("relevé de l'état antérieur : %w", err)
	}
	defer func() { _ = rows.Close() }()

	out := map[string]map[string]string{}
	for rows.Next() {
		var uuid string
		vals := make([]sql.NullString, len(fields))
		dst := make([]any, 0, len(fields)+1)
		dst = append(dst, &uuid)
		for i := range vals {
			dst = append(dst, &vals[i])
		}
		if err := rows.Scan(dst...); err != nil {
			return nil, fmt.Errorf("relevé de l'état antérieur : %w", err)
		}
		row := make(map[string]string, len(fields))
		for i, f := range fields {
			row[f] = vals[i].String
		}
		out[uuid] = row
	}
	return out, rows.Err()
}

// change is one line of the report.
type change struct {
	entityType string
	uuid       string
	changeType string
	field      string
	old        string
	new        string
}

// fieldsOf reads the comparable fields of a World, as takeSnapshot reads them
// from the database — the two must describe the same thing to be comparable.
func fieldsOf(w *model.World) *snapshot {
	s := &snapshot{
		stations: make(map[string]map[string]string, len(w.Stations)),
		lines:    make(map[string]map[string]string, len(w.Lines)),
		trains:   make(map[string]map[string]string, len(w.Trains)),
	}
	for _, st := range w.Stations {
		s.stations[st.UUID] = map[string]string{
			"name":       st.Name,
			"graph_uuid": st.GraphUUID,
			"block_x":    fmt.Sprint(st.BlockPos.X),
			"block_y":    fmt.Sprint(st.BlockPos.Y),
			"block_z":    fmt.Sprint(st.BlockPos.Z),
		}
	}
	for _, l := range w.Lines {
		s.lines[l.UUID] = map[string]string{
			"raw_name":  l.RawName,
			"raw_color": l.RawColor,
			"category":  l.Category,
			"status":    string(l.Status),
		}
	}
	for _, t := range w.Trains {
		s.trains[t.UUID] = map[string]string{
			"name":           t.Name,
			"line_uuid":      t.LineUUID,
			"graph_uuid":     t.GraphUUID,
			"carriage_count": fmt.Sprint(len(t.Carriages)),
		}
	}
	return s
}

// diff compares two snapshots, in the tracked types' order.
func diff(before, after *snapshot) []change {
	var out []change
	out = append(out, diffKind(entityStation, before.stations, after.stations)...)
	out = append(out, diffKind(entityLine, before.lines, after.lines)...)
	out = append(out, diffKind(entityTrain, before.trains, after.trains)...)
	return out
}

// diffKind reports what happened to one entity type.
//
// Une entité ajoutée ou retirée vaut une ligne sans champ ; une entité modifiée
// en vaut une PAR CHAMP, parce que le rapport sert à expliquer ce qui a changé
// et qu'« une gare a bougé » ne le dit pas.
func diffKind(kind string, before, after map[string]map[string]string) []change {
	var out []change
	for uuid := range after {
		if _, had := before[uuid]; !had {
			out = append(out, change{entityType: kind, uuid: uuid, changeType: "added"})
		}
	}
	for uuid, old := range before {
		now, still := after[uuid]
		if !still {
			out = append(out, change{entityType: kind, uuid: uuid, changeType: "removed"})
			continue
		}
		for field, was := range old {
			if is := now[field]; is != was {
				out = append(out, change{
					entityType: kind, uuid: uuid, changeType: "modified",
					field: field, old: was, new: is,
				})
			}
		}
	}
	sortChanges(out)
	return out
}

// sortChanges fixes the report's order.
//
// Le parcours d'une map Go est volontairement aléatoire : sans tri, deux imports
// identiques produiraient le même rapport dans un ordre différent, et aucun test
// ne pourrait le figer.
func sortChanges(cs []change) {
	sort.Slice(cs, func(i, j int) bool {
		if cs[i].uuid != cs[j].uuid {
			return cs[i].uuid < cs[j].uuid
		}
		return cs[i].field < cs[j].field
	})
}

// writeChanges stores the report under its import.
func writeChanges(tx *sql.Tx, importID int64, cs []change) error {
	return insertEach(tx, "rapport de changements",
		`INSERT INTO sync_change
		 (import_id, entity_type, entity_uuid, change_type, field, old_value, new_value)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		len(cs), func(i int) []any {
			c := cs[i]
			return []any{
				importID, c.entityType, c.uuid, c.changeType,
				nullString(c.field), nullString(c.old), nullString(c.new),
			}
		})
}
