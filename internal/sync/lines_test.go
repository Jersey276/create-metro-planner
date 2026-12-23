package sync_test

import (
	"database/sql"
	"slices"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/store"
	sync "github.com/Jersey276/create-metro-planner/internal/sync"
)

func imported(t *testing.T, save string) *store.DB {
	t.Helper()
	db := newProject(t)
	if _, err := sync.Import(db, saveDir(t, save), "test"); err != nil {
		t.Fatalf("Import : %v", err)
	}
	return db
}

func column(t *testing.T, db *store.DB, query string, args ...any) []string {
	t.Helper()
	rows, err := db.SQL().Query(query, args...)
	if err != nil {
		t.Fatalf("%s : %v", query, err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var v sql.NullString
		if err := rows.Scan(&v); err != nil {
			t.Fatalf("lecture : %v", err)
		}
		out = append(out, v.String)
	}
	return out
}

// R-09 et R-37 : les dix lignes des horaires de Midway sont actives, avec leur
// desserte ; les deux anciens UUID de la ligne D ne sont plus que dans le
// journal, et restent historiques, sans arrêt.
func TestMidwayLinesAndStatus(t *testing.T) {
	db := imported(t, "midway")

	active := column(t, db, `SELECT substr(uuid, 1, 8) FROM extrait_line
		WHERE status = 'active' AND origin = 'navigator' ORDER BY uuid`)
	want := []string{"1a426cfb", "3e646a4f", "3f433d5c", "752557d2", "75eb331f",
		"78910616", "b1f78010", "b6faf0e6", "c4e564de", "ffff404c"}
	if !slices.Equal(active, want) {
		t.Errorf("lignes actives = %v, attendu %v", active, want)
	}
	historical := column(t, db, `SELECT substr(uuid, 1, 8) FROM extrait_line
		WHERE status = 'historical' ORDER BY uuid`)
	if !slices.Equal(historical, []string{"107d1a27", "8c7e99e8"}) {
		t.Errorf("lignes historiques = %v", historical)
	}
	if got := column(t, db, `SELECT count(*) FROM extrait_line l
		WHERE status = 'active' AND NOT EXISTS
		(SELECT 1 FROM extrait_line_stop s WHERE s.line_uuid = l.uuid)`); got[0] != "0" {
		t.Errorf("%s lignes actives sans desserte", got[0])
	}
	if got := column(t, db, `SELECT count(*) FROM extrait_line_stop s JOIN extrait_line l
		ON l.uuid = s.line_uuid WHERE l.status = 'historical'`); got[0] != "0" {
		t.Errorf("%s arrêts sur des lignes historiques", got[0])
	}
	stops := column(t, db, `SELECT count(*) FROM extrait_line_stop s JOIN extrait_line l
		ON l.uuid = s.line_uuid WHERE l.raw_name = 'Line A'`)
	if stops[0] != "15" {
		t.Errorf("Line A : %s arrêts, attendu 15", stops[0])
	}
}

// R-10 et R-11 : sur Elderland, sans Navigator, l'horaire produit une ligne
// d'origine « horaires Create », de deux arrêts et un point de passage, sans
// temps d'arrêt sur ce dernier.
func TestElderlandLineIsDeducedFromItsSchedule(t *testing.T) {
	db := imported(t, "elderland")

	origin := column(t, db, `SELECT origin || '/' || status FROM extrait_line`)
	if !slices.Equal(origin, []string{"schedule/active"}) {
		t.Fatalf("lignes = %v, attendu une seule, schedule/active", origin)
	}
	stops := column(t, db, `SELECT destination || '/' || is_waypoint || '/' || coalesce(dwell_ticks, '-')
		|| '/' || (station_uuid IS NOT NULL) FROM extrait_line_stop ORDER BY seq`)
	want := []string{"Passage du tunnel/1/-/1", "Earlington 2/0/400/1", "Elderland Roverside 1/0/400/1"}
	if !slices.Equal(stops, want) {
		t.Errorf("desserte = %v, attendu %v", stops, want)
	}
}

// R-33 : un train sans horaire n'est rattaché à aucune ligne — 2 sur Elderland,
// 8 sur Midway ; R-38 : la catégorie d'une ligne est le nom que Navigator lui
// donne, rattaché par l'horaire.
func TestUnattachedTrainsAndCategories(t *testing.T) {
	for save, want := range map[string]string{"elderland": "2", "midway": "8"} {
		db := imported(t, save)
		got := column(t, db, `SELECT count(*) FROM extrait_train t WHERE NOT EXISTS
			(SELECT 1 FROM extrait_train_line tl WHERE tl.train_uuid = t.uuid)`)
		if got[0] != want {
			t.Errorf("%s : %s trains non rattachés, attendu %s", save, got[0], want)
		}
		if save != "midway" {
			continue
		}
		cats := column(t, db, `SELECT category || ':' || count(*) FROM extrait_line
			WHERE status = 'active' GROUP BY category ORDER BY category`)
		if !slices.Equal(cats, []string{"DeltaSub:8", "UTN:2"}) {
			t.Errorf("catégories = %v, attendu DeltaSub:8 et UTN:2", cats)
		}
	}
}

// Un horaire à deux lignes rattache son train aux deux dans extrait_train_line,
// et laisse extrait_train.line_uuid vide ; un train à une ligne a les deux.
func TestTrainsServingTwoLines(t *testing.T) {
	db := imported(t, "midway")

	multi := column(t, db, `SELECT train_uuid FROM extrait_train_line
		GROUP BY train_uuid HAVING count(*) = 2`)
	if len(multi) != 2 {
		t.Fatalf("%d trains à deux lignes, attendu 2", len(multi))
	}
	for _, uuid := range multi {
		if got := column(t, db, `SELECT line_uuid FROM extrait_train WHERE uuid = ?`, uuid); got[0] != "" {
			t.Errorf("train %s à deux lignes : line_uuid = %s, attendu NULL", uuid, got[0])
		}
	}
	if got := column(t, db, `SELECT count(*) FROM extrait_train t JOIN extrait_train_line tl
		ON tl.train_uuid = t.uuid WHERE t.line_uuid IS NOT tl.line_uuid
		AND t.uuid NOT IN (SELECT train_uuid FROM extrait_train_line
		GROUP BY train_uuid HAVING count(*) > 1)`); got[0] != "0" {
		t.Errorf("%s trains à une ligne dont line_uuid diffère du rattachement", got[0])
	}
}
