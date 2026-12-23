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

// entered names, per tracked type, the queries that find annotated UUIDs.
//
// Une disparition ne fait conflit que si le joueur avait saisi quelque chose
// sur l'entité : sinon il n'y a rien à arbitrer, et le rapport de changements
// suffit à la signaler. Plusieurs tables peuvent porter la saisie d'un même
// type, d'où une liste de requêtes par type.
var entered = []struct {
	kind    string
	reason  string
	queries []string
}{
	{kind: entityStation, reason: "station_removed", queries: []string{
		`SELECT station_uuid FROM saisi_station_type`,
		`SELECT station_uuid FROM saisi_station_group_member`,
		`SELECT station_uuid FROM saisi_network_station`,
	}},
	{kind: entityLine, reason: "line_removed", queries: []string{
		`SELECT line_uuid FROM saisi_line`,
	}},
	{kind: entityTrain, reason: "train_removed", queries: []string{
		`SELECT train_uuid FROM saisi_carriage_role`,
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
func findConflicts(tx *sql.Tx, before, after *snapshot) ([]conflict, error) {
	alive := map[string]map[string]map[string]string{
		entityStation: after.stations,
		entityLine:    after.lines,
		entityTrain:   after.trains,
	}

	gone := map[string]map[string]map[string]string{
		entityStation: before.stations,
		entityLine:    before.lines,
		entityTrain:   before.trains,
	}

	raised, err := alreadyRaised(tx)
	if err != nil {
		return nil, err
	}

	var out []conflict
	for _, e := range entered {
		seen := map[string]bool{}
		for _, q := range e.queries {
			uuids, err := readUUIDs(tx, q)
			if err != nil {
				return nil, err
			}
			for _, uuid := range uuids {
				if _, still := alive[e.kind][uuid]; still || seen[uuid] {
					continue
				}
				if _, had := gone[e.kind][uuid]; !had {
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

// alreadyRaised lists the conflicts a previous import has already recorded.
//
// Un conflit porte sur un couple (entité, raison), pas sur un import : une fois
// posé, il attend l'arbitrage du joueur aussi longtemps qu'il le faut. Le
// réinscrire à chaque import noierait sa décision — un « kept » suivi de trois
// « pending » sur la même gare ne veut plus rien dire.
func alreadyRaised(tx *sql.Tx) (map[string]bool, error) {
	rows, err := tx.Query(`SELECT entity_type, entity_uuid, reason FROM sync_conflict`)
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
