package exchange

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/goccy/go-yaml"
)

// now is the clock, swapped in tests so a timestamp can be asserted.
var now = time.Now

// Export reads every entered table and renders the exchange file.
//
// Une transaction en lecture : les requêtes doivent voir le même état, sinon
// un réseau pourrait sortir sans ses règles. Rien n'est écrit en base ici — c'est
// LogExport qui journalise l'opération, une fois le fichier écrit.
func Export(db *sql.DB) (*File, error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, fmt.Errorf("ouverture de la lecture : %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	f := File{
		FormatVersion: FormatVersion,
		ExportedAt:    now().UTC().Format(time.RFC3339),
	}
	for _, read := range readers {
		if err := read(tx, &f); err != nil {
			return nil, err
		}
	}
	return &f, nil
}

// readers fills one section of the file each.
var readers = []func(*sql.Tx, *File) error{
	readNetworks, readLines, readStations, readPrefixes,
	readGroups, readTrains, readCompos,
}

// Render turns a file into YAML bytes.
//
// En-tête en commentaire : le fichier est fait pour être ouvert à la main, et la
// première chose qu'un lecteur doit savoir est que la base reste la référence.
func Render(f *File) ([]byte, error) {
	body, err := yaml.MarshalWithOptions(f, yaml.Indent(2), yaml.IndentSequence(true))
	if err != nil {
		return nil, fmt.Errorf("écriture du YAML : %w", err)
	}
	header := "# Données saisies, exportées par create-metro-planner.\n" +
		"# Le fichier projet SQLite reste la source de vérité : ce fichier est un\n" +
		"# format d'échange, et son réimport est toujours explicite.\n" +
		"#\n" +
		"# Les UUID désignent des objets de la sauvegarde Minecraft et ne doivent pas\n" +
		"# être inventés. Tout le reste se modifie librement, commentaires compris.\n" +
		"#\n" +
		"# vitesse_max, la vitesse maximale d'une rame, est en blocs par seconde.\n\n"
	return append([]byte(header), body...), nil
}

// readNetworks reads the networks with their rules and stations.
func readNetworks(tx *sql.Tx, f *File) error {
	rows, err := tx.Query(`SELECT id, name, coalesce(color, ''), coalesce(notes, '')
	                         FROM saisi_network ORDER BY name`)
	if err != nil {
		return fmt.Errorf("lecture des réseaux : %w", err)
	}
	defer func() { _ = rows.Close() }()

	ids := map[int64]int{} // id en base → rang dans f.Networks
	for rows.Next() {
		var id int64
		var n Network
		if err := rows.Scan(&id, &n.Name, &n.Color, &n.Notes); err != nil {
			return fmt.Errorf("lecture des réseaux : %w", err)
		}
		ids[id] = len(f.Networks)
		f.Networks = append(f.Networks, n)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("lecture des réseaux : %w", err)
	}

	if err := readRules(tx, f, ids); err != nil {
		return err
	}
	return readNetworkStations(tx, f, ids)
}

// readRules hangs each rule under its network.
func readRules(tx *sql.Tx, f *File, ids map[int64]int) error {
	rows, err := tx.Query(`SELECT network_id, family, rule_key, coalesce(param, ''), severity, enabled
	                         FROM saisi_rule ORDER BY network_id, rule_key`)
	if err != nil {
		return fmt.Errorf("lecture des règles : %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var netID int64
		var r Rule
		var enabled bool
		if err := rows.Scan(&netID, &r.Family, &r.Key, &r.Param, &r.Severity, &enabled); err != nil {
			return fmt.Errorf("lecture des règles : %w", err)
		}
		// Écrit seulement quand il s'écarte du défaut : un fichier lisible ne
		// répète pas « activee: true » sur chaque règle.
		if !enabled {
			r.Enabled = &enabled
		}
		at, ok := ids[netID]
		if !ok {
			return fmt.Errorf("règle %q rattachée au réseau %d, introuvable", r.Key, netID)
		}
		f.Networks[at].Rules = append(f.Networks[at].Rules, r)
	}
	return rows.Err()
}

// readNetworkStations hangs each station UUID under its network.
func readNetworkStations(tx *sql.Tx, f *File, ids map[int64]int) error {
	rows, err := tx.Query(`SELECT network_id, station_uuid
	                         FROM saisi_network_station ORDER BY network_id, station_uuid`)
	if err != nil {
		return fmt.Errorf("lecture des gares de réseau : %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var netID int64
		var uuid string
		if err := rows.Scan(&netID, &uuid); err != nil {
			return fmt.Errorf("lecture des gares de réseau : %w", err)
		}
		at, ok := ids[netID]
		if !ok {
			return fmt.Errorf("gare %q rattachée au réseau %d, introuvable", uuid, netID)
		}
		f.Networks[at].Stations = append(f.Networks[at].Stations, uuid)
	}
	return rows.Err()
}

// readLines reads the lines' displayed name and colour.
func readLines(tx *sql.Tx, f *File) error {
	rows, err := tx.Query(`SELECT l.line_uuid, coalesce(l.display_name, ''), coalesce(l.color, ''),
	                              coalesce(n.name, ''), coalesce(l.notes, '')
	                         FROM saisi_line l
	                         LEFT JOIN saisi_network n ON n.id = l.network_id
	                        ORDER BY l.line_uuid`)
	if err != nil {
		return fmt.Errorf("lecture des lignes : %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var l Line
		if err := rows.Scan(&l.UUID, &l.Name, &l.Color, &l.Network, &l.Notes); err != nil {
			return fmt.Errorf("lecture des lignes : %w", err)
		}
		f.Lines = append(f.Lines, l)
	}
	return rows.Err()
}

// readStations reads the forced station types.
func readStations(tx *sql.Tx, f *File) error {
	rows, err := tx.Query(`SELECT station_uuid, forced_type, coalesce(notes, '')
	                         FROM saisi_station_type ORDER BY station_uuid`)
	if err != nil {
		return fmt.Errorf("lecture des types de gare : %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var s Station
		if err := rows.Scan(&s.UUID, &s.Type, &s.Notes); err != nil {
			return fmt.Errorf("lecture des types de gare : %w", err)
		}
		f.Stations = append(f.Stations, s)
	}
	return rows.Err()
}

// readPrefixes reads the naming conventions.
func readPrefixes(tx *sql.Tx, f *File) error {
	rows, err := tx.Query(`SELECT station_type, prefix FROM saisi_station_prefix ORDER BY station_type`)
	if err != nil {
		return fmt.Errorf("lecture des préfixes : %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var p Prefix
		if err := rows.Scan(&p.Type, &p.Prefix); err != nil {
			return fmt.Errorf("lecture des préfixes : %w", err)
		}
		f.Prefixes = append(f.Prefixes, p)
	}
	return rows.Err()
}

// readGroups reads the hand-made platform groups.
func readGroups(tx *sql.Tx, f *File) error {
	rows, err := tx.Query(`SELECT id, name FROM saisi_station_group ORDER BY name`)
	if err != nil {
		return fmt.Errorf("lecture des groupes : %w", err)
	}
	defer func() { _ = rows.Close() }()

	ids := map[int64]int{}
	for rows.Next() {
		var id int64
		var g Group
		if err := rows.Scan(&id, &g.Name); err != nil {
			return fmt.Errorf("lecture des groupes : %w", err)
		}
		ids[id] = len(f.Groups)
		f.Groups = append(f.Groups, g)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("lecture des groupes : %w", err)
	}

	members, err := tx.Query(`SELECT group_id, station_uuid, coalesce(platform_label, '')
	                            FROM saisi_station_group_member ORDER BY group_id, station_uuid`)
	if err != nil {
		return fmt.Errorf("lecture des quais : %w", err)
	}
	defer func() { _ = members.Close() }()

	for members.Next() {
		var groupID int64
		var m Member
		if err := members.Scan(&groupID, &m.UUID, &m.Label); err != nil {
			return fmt.Errorf("lecture des quais : %w", err)
		}
		at, ok := ids[groupID]
		if !ok {
			return fmt.Errorf("quai %q rattaché au groupe %d, introuvable", m.UUID, groupID)
		}
		f.Groups[at].Members = append(f.Groups[at].Members, m)
	}
	return members.Err()
}

// readTrains reads, train by train, the maximum speed and the corrected carriage roles.
func readTrains(tx *sql.Tx, f *File) error {
	rows, err := tx.Query(`SELECT u.train_uuid, s.max_speed
	                         FROM (SELECT train_uuid FROM saisi_carriage_role
	                               UNION SELECT train_uuid FROM saisi_train_speed) u
	                         LEFT JOIN saisi_train_speed s ON s.train_uuid = u.train_uuid
	                        ORDER BY u.train_uuid`)
	if err != nil {
		return fmt.Errorf("lecture des rames : %w", err)
	}
	defer func() { _ = rows.Close() }()

	at := map[string]int{}
	for rows.Next() {
		var tr Train
		var speed sql.NullFloat64
		if err := rows.Scan(&tr.UUID, &speed); err != nil {
			return fmt.Errorf("lecture des rames : %w", err)
		}
		if speed.Valid {
			tr.MaxSpeed = &speed.Float64
		}
		at[tr.UUID] = len(f.Trains)
		f.Trains = append(f.Trains, tr)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("lecture des rames : %w", err)
	}

	roles, err := tx.Query(`SELECT train_uuid, position, role
	                          FROM saisi_carriage_role ORDER BY train_uuid, position`)
	if err != nil {
		return fmt.Errorf("lecture des rôles de voiture : %w", err)
	}
	defer func() { _ = roles.Close() }()

	for roles.Next() {
		var uuid string
		var c Carriage
		if err := roles.Scan(&uuid, &c.Position, &c.Role); err != nil {
			return fmt.Errorf("lecture des rôles de voiture : %w", err)
		}
		f.Trains[at[uuid]].Carriages = append(f.Trains[at[uuid]].Carriages, c)
	}
	return roles.Err()
}

// readCompos reads the composition names with their liveries.
func readCompos(tx *sql.Tx, f *File) error {
	rows, err := tx.Query(`SELECT signature, coalesce(name, ''), coalesce(notes, '')
	                         FROM saisi_composition ORDER BY signature`)
	if err != nil {
		return fmt.Errorf("lecture des compositions : %w", err)
	}
	defer func() { _ = rows.Close() }()

	at := map[string]int{}
	for rows.Next() {
		var c Compo
		if err := rows.Scan(&c.Signature, &c.Name, &c.Notes); err != nil {
			return fmt.Errorf("lecture des compositions : %w", err)
		}
		at[c.Signature] = len(f.Compos)
		f.Compos = append(f.Compos, c)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("lecture des compositions : %w", err)
	}

	liveries, err := tx.Query(`SELECT composition_signature, name, coalesce(color, '')
	                             FROM saisi_livery ORDER BY composition_signature, name`)
	if err != nil {
		return fmt.Errorf("lecture des livrées : %w", err)
	}
	defer func() { _ = liveries.Close() }()

	for liveries.Next() {
		var sig string
		var l Livery
		if err := liveries.Scan(&sig, &l.Name, &l.Color); err != nil {
			return fmt.Errorf("lecture des livrées : %w", err)
		}
		i, ok := at[sig]
		if !ok {
			return fmt.Errorf("livrée %q rattachée à la composition %q, introuvable", l.Name, sig)
		}
		f.Compos[i].Liveries = append(f.Compos[i].Liveries, l)
	}
	return liveries.Err()
}
