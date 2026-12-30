package sync

import (
	"database/sql"
	"fmt"
)

// conflict is an entered row whose entity left the save.
type conflict struct {
	entityType string
	uuid       string
	reason     string
}

// enteredRef is a saisi_* column holding the UUID of an extracted entity.
type enteredRef struct{ table, column string }

// entered names, per tracked type, the entered columns that reference it.
//
// Une disparition ne fait conflit que si le joueur avait saisi quelque chose
// sur l'entité : sinon il n'y a rien à arbitrer, et le rapport de changements
// suffit à la signaler. La résolution suit la même liste : une table oubliée
// ici ne lèverait aucun conflit, et sa saisie ne serait ni rattachée ni supprimée.
var entered = []struct {
	kind   string
	reason string
	refs   []enteredRef
}{
	{kind: entityStation, reason: "station_removed", refs: []enteredRef{
		{"saisi_station_type", "station_uuid"},
		{"saisi_station_group_member", "station_uuid"},
		{"saisi_network_station", "station_uuid"},
	}},
	{kind: entityLine, reason: "line_removed", refs: []enteredRef{
		{"saisi_line", "line_uuid"},
	}},
	{kind: entityTrain, reason: "train_removed", refs: []enteredRef{
		{"saisi_carriage_role", "train_uuid"},
	}},
}

// findConflicts lists the entered rows left dangling by this import.
//
// Appelée APRÈS la reconstruction : l'état courant de la base est celui de la
// nouvelle sauvegarde, et une saisie dont l'UUID ne s'y retrouve plus est
// orpheline. Rien n'est supprimé — tant que le conflit n'est pas résolu, la
// saisie reste, l'outil ne décidant pas à la place du joueur.
//
// Il faut DISPARAÎTRE pour faire conflit, et non simplement manquer : une saisie
// que l'état antérieur ne connaissait pas davantage ne désigne rien que cet
// import ait retiré. Sans ce filtre, une ligne créée à la main par le joueur —
// qui par nature n'est dans aucune sauvegarde — se verrait signalée supprimée à
// chaque import.
func findConflicts(tx *sql.Tx, before, after snapshot) ([]conflict, error) {
	raised, err := alreadyRaised(tx)
	if err != nil {
		return nil, err
	}

	var out []conflict
	for _, e := range entered {
		seen := map[string]bool{}
		for _, r := range e.refs {
			uuids, err := readUUIDs(tx, "SELECT "+r.column+" FROM "+r.table)
			if err != nil {
				return nil, err
			}
			for _, uuid := range uuids {
				if _, still := after[e.kind][uuid]; still || seen[uuid] {
					continue
				}
				if _, had := before[e.kind][uuid]; !had {
					continue
				}
				seen[uuid] = true
				c := conflict{entityType: e.kind, uuid: uuid, reason: e.reason}
				if raised[c.key()] {
					continue
				}
				out = append(out, c)
			}
		}
	}
	return out, nil
}

// readUUIDs runs a one-column query.
func readUUIDs(tx *sql.Tx, query string) ([]string, error) {
	rows, err := tx.Query(query)
	if err != nil {
		return nil, fmt.Errorf("recherche des conflits : %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []string
	for rows.Next() {
		var uuid string
		if err := rows.Scan(&uuid); err != nil {
			return nil, fmt.Errorf("recherche des conflits : %w", err)
		}
		out = append(out, uuid)
	}
	return out, rows.Err()
}

// alreadyRaised lists the conflicts still awaiting the player's decision.
//
// Un conflit en attente n'est pas réinscrit : la même gare signalée à chaque
// import noierait la décision à prendre. Un conflit tranché ne bloque plus
// rien : une saisie gardée dont l'entité revient puis redisparaît appelle une
// nouvelle décision.
func alreadyRaised(tx *sql.Tx) (map[string]bool, error) {
	rows, err := tx.Query(`SELECT entity_type, entity_uuid, reason FROM sync_conflict WHERE resolution = 'pending'`)
	if err != nil {
		return nil, fmt.Errorf("conflits déjà signalés : %w", err)
	}
	defer func() { _ = rows.Close() }()

	out := map[string]bool{}
	for rows.Next() {
		var kind, uuid, reason string
		if err := rows.Scan(&kind, &uuid, &reason); err != nil {
			return nil, fmt.Errorf("conflits déjà signalés : %w", err)
		}
		out[kind+"\x00"+uuid+"\x00"+reason] = true
	}
	return out, rows.Err()
}

// key identifies a conflict across imports.
func (c conflict) key() string { return c.entityType + "\x00" + c.uuid + "\x00" + c.reason }

// writeConflicts stores the conflicts as pending.
//
// « pending » et non NULL : l'index partiel du schéma ne porte que sur cette
// valeur, et c'est lui qui rend le relevé des conflits à arbitrer immédiat.
func writeConflicts(tx *sql.Tx, importID int64, cs []conflict) error {
	return insertEach(tx, "conflits",
		`INSERT INTO sync_conflict (import_id, entity_type, entity_uuid, reason, resolution)
		 VALUES (?, ?, ?, ?, 'pending')`,
		len(cs), func(i int) []any {
			c := cs[i]
			return []any{importID, c.entityType, c.uuid, c.reason}
		})
}
