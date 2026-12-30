package sync_test

import (
	"slices"
	"testing"

	sync "github.com/Jersey276/create-metro-planner/internal/sync"
)

// R-59 : chaque membre d'un groupe est relié à TOUS les quais de son nom.
// Kalington compte ainsi sept quais pour cinq noms, « platform D » et
// « platform E » existant chacun en deux blocs.
func TestMidwayGroupMembersLinkToEveryPlatformOfTheirName(t *testing.T) {
	db := imported(t, "midway")

	kalington := column(t, db, `SELECT m.station_name FROM vue_station_group_member m
		JOIN extrait_station_group g ON g.uuid = m.group_uuid
		WHERE g.name = 'Kalington' AND m.station_uuid IS NOT NULL ORDER BY m.station_name`)
	want := []string{
		"Kalington - platform A", "Kalington - platform B", "Kalington - platform C",
		"Kalington - platform D", "Kalington - platform D",
		"Kalington - platform E", "Kalington - platform E",
	}
	if !slices.Equal(kalington, want) {
		t.Errorf("quais de Kalington = %v, attendu %v", kalington, want)
	}
	if got := column(t, db, `SELECT count(*) FROM vue_station_group_member`); got[0] != "87" {
		t.Errorf("%s rattachements, attendu 87 : 82 membres, dont cinq désignent chacun deux quais", got[0])
	}
}

// R-60 : un membre sans quai de son nom est gardé, avec son nom et un
// station_uuid nul, et l'import aboutit. Midway en porte quatre, dont les quais
// en jeu s'appellent autrement (« C.C. Hospital - A » et non « … A1 »).
func TestAMemberWithoutAPlatformIsKept(t *testing.T) {
	db := imported(t, "midway")

	orphans := column(t, db, `SELECT station_name FROM vue_station_group_member
		WHERE station_uuid IS NULL ORDER BY station_name`)
	want := []string{"Admin Office A", "Admin Office B", "C.C. Hospital - A1", "C.C. Hospital - A2"}
	if !slices.Equal(orphans, want) {
		t.Errorf("membres sans quai = %v, attendu %v", orphans, want)
	}
}

// membersListing lists every group member and its platform as one comparable line.
const membersListing = `SELECT group_uuid || '|' || station_name || '|' ||
	ifnull(station_uuid, '-') || '|' || ifnull(platform_label, '-')
	FROM vue_station_group_member ORDER BY 1`

// R-61 : un réimport sans Navigator garde les rattachements du dernier import.
func TestAReimportWithoutNavigatorKeepsTheGroupLinks(t *testing.T) {
	dir := copyFullSave(t, "midway")
	db := newProject(t)
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("import initial : %v", err)
	}
	before := column(t, db, membersListing)
	if got := column(t, db, `SELECT count(*) FROM vue_station_group_member
		WHERE station_uuid IS NOT NULL`); got[0] == "0" {
		t.Fatal("aucun membre rattaché au premier import : le cas n'est pas éprouvable")
	}

	removeNavigator(t, dir)
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("réimport sans Navigator : %v", err)
	}

	if after := column(t, db, membersListing); !slices.Equal(after, before) {
		t.Errorf("membres après le réimport :\n%v\navant :\n%v", after, before)
	}
}

// Sans Navigator, un membre dont le quai a disparu de la sauvegarde reste dans
// son groupe, sans quai, au lieu de disparaître avec lui.
func TestAPreservedMemberOutlivesItsPlatform(t *testing.T) {
	dir := copyFullSave(t, "midway")
	db := newProject(t)
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("import initial : %v", err)
	}
	// Un quai absent de la sauvegarde, membre d'un groupe existant.
	if _, err := db.SQL().Exec(
		`INSERT INTO extrait_station (uuid, name, block_x, block_y, block_z, dimension_idx)
		 VALUES ('fantome', 'Quai fantôme', 0, 64, 0, 0)`); err != nil {
		t.Fatalf("quai : %v", err)
	}
	if _, err := db.SQL().Exec(
		`INSERT INTO extrait_station_group_member (group_uuid, station_name, platform_label)
		 SELECT uuid, 'Quai fantôme', 'Z' FROM extrait_station_group WHERE name = 'Kalington'`,
	); err != nil {
		t.Fatalf("membre : %v", err)
	}

	removeNavigator(t, dir)
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("réimport sans Navigator : %v", err)
	}

	got := column(t, db, `SELECT ifnull(station_uuid, '-') || '|' || platform_label
		FROM vue_station_group_member WHERE station_name = 'Quai fantôme'`)
	if !slices.Equal(got, []string{"-|Z"}) {
		t.Errorf("membre du quai disparu = %v, attendu [-|Z]", got)
	}
}
