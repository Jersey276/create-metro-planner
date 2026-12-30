package exchange

import (
	"database/sql"
	"fmt"
)

// netIDs maps a network's name to the id SQLite gave it.
//
// Les identifiants ne figurent pas dans le fichier : ils sont attribués à
// l'écriture, et les lignes, qui désignent leur réseau par son nom, ont besoin de
// cette correspondance. Passée en paramètre et non portée par une variable de
// paquet, deux réimports simultanés ne devant pas se marcher dessus.
type netIDs map[string]int64

// writeNetworks inserts the networks, then their rules and stations.
func writeNetworks(tx *sql.Tx, f *File, ids netIDs) error {
	for _, n := range f.Networks {
		res, err := tx.Exec(
			`INSERT INTO saisi_network (name, color, notes) VALUES (?, ?, ?)`,
			n.Name, nullString(n.Color), nullString(n.Notes))
		if err != nil {
			return fmt.Errorf("écriture du réseau %q : %w", n.Name, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("identifiant du réseau %q : %w", n.Name, err)
		}
		ids[n.Name] = id

		for _, r := range n.Rules {
			// Activée par défaut : le fichier ne porte la clé que pour l'infirmer.
			enabled := true
			if r.Enabled != nil {
				enabled = *r.Enabled
			}
			if _, err := tx.Exec(
				`INSERT INTO saisi_rule (network_id, family, rule_key, param, severity, enabled)
				 VALUES (?, ?, ?, ?, ?, ?)`,
				id, r.Family, r.Key, nullString(r.Param), r.Severity, enabled); err != nil {
				return fmt.Errorf("écriture de la règle %q du réseau %q : %w", r.Key, n.Name, err)
			}
		}
		for _, uuid := range n.Stations {
			if _, err := tx.Exec(
				`INSERT OR IGNORE INTO saisi_network_station (network_id, station_uuid) VALUES (?, ?)`,
				id, uuid); err != nil {
				return fmt.Errorf("écriture de la gare %q du réseau %q : %w", uuid, n.Name, err)
			}
		}
	}
	return nil
}

func writeLines(tx *sql.Tx, f *File, ids netIDs) error {
	for _, l := range f.Lines {
		var network any
		if l.Network != "" {
			id, ok := ids[l.Network]
			if !ok {
				return fmt.Errorf("ligne %q : réseau %q introuvable", l.UUID, l.Network)
			}
			network = id
		}
		if _, err := tx.Exec(
			`INSERT INTO saisi_line (line_uuid, display_name, color, network_id, notes)
			 VALUES (?, ?, ?, ?, ?)`,
			l.UUID, nullString(l.Name), nullString(l.Color), network, nullString(l.Notes)); err != nil {
			return fmt.Errorf("écriture de la ligne %q : %w", l.UUID, err)
		}
	}
	return nil
}

func writeStations(tx *sql.Tx, f *File, _ netIDs) error {
	for _, s := range f.Stations {
		if _, err := tx.Exec(
			`INSERT INTO saisi_station_type (station_uuid, forced_type, notes) VALUES (?, ?, ?)`,
			s.UUID, s.Type, nullString(s.Notes)); err != nil {
			return fmt.Errorf("écriture du type de la gare %q : %w", s.UUID, err)
		}
	}
	return nil
}

func writePrefixes(tx *sql.Tx, f *File, _ netIDs) error {
	for _, p := range f.Prefixes {
		if _, err := tx.Exec(
			`INSERT INTO saisi_station_prefix (station_type, prefix) VALUES (?, ?)`,
			p.Type, p.Prefix); err != nil {
			return fmt.Errorf("écriture du préfixe de %q : %w", p.Type, err)
		}
	}
	return nil
}

func writeGroups(tx *sql.Tx, f *File, _ netIDs) error {
	for _, g := range f.Groups {
		res, err := tx.Exec(`INSERT INTO saisi_station_group (name) VALUES (?)`, g.Name)
		if err != nil {
			return fmt.Errorf("écriture du groupe %q : %w", g.Name, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("identifiant du groupe %q : %w", g.Name, err)
		}

		for _, m := range g.Members {
			if _, err := tx.Exec(
				`INSERT INTO saisi_station_group_member (group_id, station_uuid, platform_label)
				 VALUES (?, ?, ?)`,
				id, m.UUID, nullString(m.Label)); err != nil {
				return fmt.Errorf("écriture du quai %q du groupe %q : %w", m.UUID, g.Name, err)
			}
		}
	}
	return nil
}

func writeTrains(tx *sql.Tx, f *File, _ netIDs) error {
	for _, tr := range f.Trains {
		if tr.MaxSpeed != nil {
			if _, err := tx.Exec(
				`INSERT INTO saisi_train_speed (train_uuid, max_speed) VALUES (?, ?)`,
				tr.UUID, *tr.MaxSpeed); err != nil {
				return fmt.Errorf("écriture de la vitesse de la rame %q : %w", tr.UUID, err)
			}
		}
		for _, c := range tr.Carriages {
			if _, err := tx.Exec(
				`INSERT INTO saisi_carriage_role (train_uuid, position, role) VALUES (?, ?, ?)`,
				tr.UUID, c.Position, c.Role); err != nil {
				return fmt.Errorf("écriture de la voiture %d de la rame %q : %w", c.Position, tr.UUID, err)
			}
		}
	}
	return nil
}

func writeCompos(tx *sql.Tx, f *File, _ netIDs) error {
	for _, c := range f.Compos {
		if _, err := tx.Exec(
			`INSERT INTO saisi_composition (signature, name, notes) VALUES (?, ?, ?)`,
			c.Signature, nullString(c.Name), nullString(c.Notes)); err != nil {
			return fmt.Errorf("écriture de la composition %q : %w", c.Signature, err)
		}
		for _, l := range c.Liveries {
			if _, err := tx.Exec(
				`INSERT INTO saisi_livery (composition_signature, name, color) VALUES (?, ?, ?)`,
				c.Signature, l.Name, nullString(l.Color)); err != nil {
				return fmt.Errorf("écriture de la livrée %q de %q : %w", l.Name, c.Signature, err)
			}
		}
	}
	return nil
}

// nullString turns an empty string into NULL.
func nullString(s string) any {
	if s == "" {
		return nil
	}
	return s
}
