package sync

import (
	"database/sql"
	"fmt"
	"sort"

	"github.com/Jersey276/create-metro-planner/internal/conflict"
)

// tracked entity types, those a player can annotate.
//
// Le rapport ne couvre pas tout ce qui est extrait : un canton ajouté n'apprend
// rien au joueur, alors qu'une gare disparue invalide peut-être son plan. Ce
// sont exactement les entités qu'une table saisi_* référence.
const (
	entityStation = conflict.Station
	entityLine    = conflict.Line
	entityTrain   = conflict.Train
)

// fields holds one entity's comparable columns, by column name.
type fields map[string]string

// snapshot is the state the report compares against, read before the wipe.
//
// Indexée par type d'entité, puis par UUID. Il faut relever AVANT de vider : la
// reconstruction n'est pas un diff appliqué à l'existant, elle écrase. Seuls les
// champs comparés sont retenus, inutile de recharger un réseau entier en mémoire
// pour en rapprocher trois colonnes.
type snapshot map[string]map[string]fields

// tracked describes, per entity type, what the report compares.
//
// Une table plutôt qu'un champ par type : les trois se lisent, se comparent et
// se cherchent exactement pareil, et suivre une quatrième entité ne doit pas
// demander de retoucher quatre endroits.
//
// label est recopié dans le rapport pour une entité ajoutée ou retirée : une
// gare disparue n'est plus en base, et le rapport ne pourrait plus la désigner
// que par son UUID.
var tracked = []struct {
	kind   string
	query  string
	fields []string
	label  string
}{
	{entityStation,
		`SELECT uuid, name, graph_uuid, block_x, block_y, block_z FROM extrait_station`,
		[]string{"name", "graph_uuid", "block_x", "block_y", "block_z"}, "name"},
	{entityLine,
		`SELECT uuid, raw_name, raw_color, category, status FROM extrait_line`,
		[]string{"raw_name", "raw_color", "category", "status"}, "raw_name"},
	{entityTrain,
		`SELECT uuid, name, line_uuid, graph_uuid, carriage_count FROM extrait_train`,
		[]string{"name", "line_uuid", "graph_uuid", "carriage_count"}, "name"},
}

// takeSnapshot reads the comparable fields of the tracked entities.
func takeSnapshot(tx *sql.Tx) (snapshot, error) {
	s := make(snapshot, len(tracked))
	for _, t := range tracked {
		rows, err := readFields(tx, t.query, t.fields...)
		if err != nil {
			return nil, err
		}
		s[t.kind] = rows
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
func readFields(tx *sql.Tx, query string, cols ...string) (map[string]fields, error) {
	rows, err := tx.Query(query)
	if err != nil {
		return nil, fmt.Errorf("relevé de l'état antérieur : %w", err)
	}
	defer func() { _ = rows.Close() }()

	out := map[string]fields{}
	for rows.Next() {
		var uuid string
		vals := make([]sql.NullString, len(cols))
		dst := make([]any, 0, len(cols)+1)
		dst = append(dst, &uuid)
		for i := range vals {
			dst = append(dst, &vals[i])
		}
		if err := rows.Scan(dst...); err != nil {
			return nil, fmt.Errorf("relevé de l'état antérieur : %w", err)
		}
		row := make(fields, len(cols))
		for i, f := range cols {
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

// diff compares two snapshots, in the tracked types' order.
func diff(before, after snapshot) []change {
	var out []change
	for _, t := range tracked {
		out = append(out, diffKind(t.kind, t.label, before[t.kind], after[t.kind])...)
	}
	return out
}

// diffKind reports what happened to one entity type.
//
// Une entité ajoutée ou retirée vaut une ligne sans champ, son nom en valeur ;
// une entité modifiée en vaut une PAR CHAMP, parce que le rapport sert à
// expliquer ce qui a changé et qu'« une gare a bougé » ne le dit pas.
func diffKind(kind, label string, before, after map[string]fields) []change {
	var out []change
	for uuid, now := range after {
		if _, had := before[uuid]; !had {
			out = append(out, change{entityType: kind, uuid: uuid, changeType: "added", new: now[label]})
		}
	}
	for uuid, old := range before {
		now, still := after[uuid]
		if !still {
			out = append(out, change{entityType: kind, uuid: uuid, changeType: "removed", old: old[label]})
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
