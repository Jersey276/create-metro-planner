package exchange_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/store"
)

// newProject opens an empty project file for one test.
func newProject(t *testing.T) *store.DB {
	t.Helper()
	db, err := store.Create(filepath.Join(t.TempDir(), "projet.cmp"))
	if err != nil {
		t.Fatalf("store.Create : %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("Close : %v", err)
		}
	})
	return db
}

// seed fills every entered table, so a test can check the round trip covers all
// of them rather than only those a smaller fixture happens to touch.
func seed(t *testing.T, db *store.DB) {
	t.Helper()
	for _, q := range []string{
		`INSERT INTO saisi_network (id, name, color, notes) VALUES
		   (1, 'Métro', '#E2001A', 'Le réseau urbain'),
		   (2, 'Fret', NULL, NULL)`,
		`INSERT INTO saisi_rule (network_id, family, rule_key, param, severity, enabled) VALUES
		   (1, 'station', 'quai_trop_court', '120', 'warning', 1),
		   (1, 'track', 'pente_max', NULL, 'error', 0),
		   (2, 'transfer', 'correspondance', NULL, 'info', 1)`,
		`INSERT INTO saisi_network_station (network_id, station_uuid) VALUES
		   (1, 'gare-a'), (1, 'gare-b'), (2, 'gare-c')`,
		`INSERT INTO saisi_line (line_uuid, display_name, color, network_id, notes) VALUES
		   ('ligne-1', 'Ligne 1', '#FFCD00', 1, 'La première'),
		   ('ligne-2', NULL, NULL, NULL, NULL)`,
		`INSERT INTO saisi_station_type (station_uuid, forced_type, notes) VALUES
		   ('gare-a', 'turnback', 'Terminus provisoire'),
		   ('gare-c', 'technical', NULL)`,
		`INSERT INTO saisi_station_prefix (station_type, prefix) VALUES
		   ('commercial', 'G '), ('technical', 'T ')`,
		`INSERT INTO saisi_station_group (id, name) VALUES (1, 'Châtelet'), (2, 'Gare du Nord')`,
		`INSERT INTO saisi_station_group_member (group_id, station_uuid, platform_label) VALUES
		   (1, 'gare-a', 'Quai 1'), (1, 'gare-b', NULL), (2, 'gare-c', 'Voie A')`,
		`INSERT INTO saisi_carriage_role (train_uuid, position, role) VALUES
		   ('rame-1', 0, 'locomotive'), ('rame-1', 1, 'passenger'), ('rame-2', 0, 'freight')`,
		`INSERT INTO saisi_train_speed (train_uuid, max_speed) VALUES
		   ('rame-1', 28.5), ('rame-3', 12)`,
		`INSERT INTO saisi_composition (signature, name, notes) VALUES
		   ('sig-a', 'Rame courte', 'Deux voitures'), ('sig-b', NULL, NULL)`,
		`INSERT INTO saisi_livery (composition_signature, name, color) VALUES
		   ('sig-a', 'Origine', '#003DA5'), ('sig-a', 'Révisée', NULL)`,
	} {
		if _, err := db.SQL().Exec(q); err != nil {
			t.Fatalf("jeu d'essai : %v\nrequête : %s", err, q)
		}
	}
}

// enteredTables lists every saisi_* table, so a test can assert the round trip
// leaves none behind.
var enteredTables = []string{
	"saisi_network", "saisi_rule", "saisi_network_station", "saisi_line",
	"saisi_station_type", "saisi_station_prefix", "saisi_station_group",
	"saisi_station_group_member", "saisi_carriage_role", "saisi_train_speed",
	"saisi_composition", "saisi_livery",
}

// rowCount reports how many rows a table holds.
func rowCount(t *testing.T, db *store.DB, table string) int {
	t.Helper()
	var n int
	// Le nom vient du test, jamais d'une entrée.
	if err := db.SQL().QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil {
		t.Fatalf("comptage de %s : %v", table, err)
	}
	return n
}

// dumpEntered renders every entered table as text, for comparing two states.
//
// Les identifiants numériques sont exclus : ils sont réattribués à l'écriture et
// n'ont pas à être conservés, seul le contenu désigné par un nom compte.
func dumpEntered(t *testing.T, db *store.DB) string {
	t.Helper()
	var out strings.Builder
	for _, q := range []string{
		`SELECT name, coalesce(color,''), coalesce(notes,'') FROM saisi_network ORDER BY name`,
		`SELECT n.name, r.family, r.rule_key, coalesce(r.param,''), r.severity, r.enabled
		   FROM saisi_rule r JOIN saisi_network n ON n.id = r.network_id
		  ORDER BY n.name, r.rule_key`,
		`SELECT n.name, s.station_uuid FROM saisi_network_station s
		   JOIN saisi_network n ON n.id = s.network_id ORDER BY n.name, s.station_uuid`,
		`SELECT l.line_uuid, coalesce(l.display_name,''), coalesce(l.color,''),
		        coalesce(n.name,''), coalesce(l.notes,'')
		   FROM saisi_line l LEFT JOIN saisi_network n ON n.id = l.network_id ORDER BY l.line_uuid`,
		`SELECT station_uuid, forced_type, coalesce(notes,'') FROM saisi_station_type ORDER BY station_uuid`,
		`SELECT station_type, prefix FROM saisi_station_prefix ORDER BY station_type`,
		`SELECT name FROM saisi_station_group ORDER BY name`,
		`SELECT g.name, m.station_uuid, coalesce(m.platform_label,'')
		   FROM saisi_station_group_member m JOIN saisi_station_group g ON g.id = m.group_id
		  ORDER BY g.name, m.station_uuid`,
		`SELECT train_uuid, position, role FROM saisi_carriage_role ORDER BY train_uuid, position`,
		`SELECT train_uuid, max_speed FROM saisi_train_speed ORDER BY train_uuid`,
		`SELECT signature, coalesce(name,''), coalesce(notes,'') FROM saisi_composition ORDER BY signature`,
		`SELECT composition_signature, name, coalesce(color,'') FROM saisi_livery
		  ORDER BY composition_signature, name`,
	} {
		rows, err := db.SQL().Query(q)
		if err != nil {
			t.Fatalf("relevé : %v\nrequête : %s", err, q)
		}
		cols, err := rows.Columns()
		if err != nil {
			_ = rows.Close()
			t.Fatalf("colonnes : %v", err)
		}
		for rows.Next() {
			vals := make([]any, len(cols))
			dst := make([]any, len(cols))
			for i := range vals {
				dst[i] = &vals[i]
			}
			if err := rows.Scan(dst...); err != nil {
				_ = rows.Close()
				t.Fatalf("scan : %v", err)
			}
			fmt.Fprintf(&out, "%v\n", vals)
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			t.Fatalf("parcours : %v", err)
		}
		_ = rows.Close()
	}
	return out.String()
}
