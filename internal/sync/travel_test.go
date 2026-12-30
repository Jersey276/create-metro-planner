package sync_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/analysis"
	"github.com/Jersey276/create-metro-planner/internal/model"
	sync "github.com/Jersey276/create-metro-planner/internal/sync"
)

// R-48 : sur Elderland, deux trajets sur trois valent −1. Ils sont lus « non
// mesurés », jamais comme une durée négative, et restent non estimables tant
// que la vitesse de la rame n'est pas saisie ; une fois saisie, l'estimation
// les remplace, et coexiste avec la mesure du troisième.
func TestElderlandUnmeasuredLegsAreEstimated(t *testing.T) {
	db := imported(t, "elderland")

	sources := func() []string {
		return column(t, db, `SELECT destination || ':' || leg_source FROM vue_travel_time ORDER BY seq`)
	}
	want := []string{"Passage du tunnel:not_estimable", "Earlington 2:not_estimable", "Elderland Roverside 1:measured"}
	if got := sources(); !slices.Equal(got, want) {
		t.Fatalf("sans vitesse saisie : %v, attendu %v", got, want)
	}
	if got := column(t, db, `SELECT count(*) FROM extrait_line_stop WHERE leg_length IS NULL`); got[0] != "0" {
		t.Errorf("%s trajets sans longueur de voie, attendu aucun", got[0])
	}

	if _, err := db.SQL().Exec(`INSERT INTO saisi_train_speed (train_uuid, max_speed)
		SELECT train_uuid, 20 FROM extrait_train_line`); err != nil {
		t.Fatalf("saisie de la vitesse : %v", err)
	}
	want = []string{"Passage du tunnel:estimated", "Earlington 2:estimated", "Elderland Roverside 1:measured"}
	if got := sources(); !slices.Equal(got, want) {
		t.Errorf("avec une vitesse saisie : %v, attendu %v", got, want)
	}
	if got := column(t, db, `SELECT count(*) FROM vue_travel_time
		WHERE leg_ticks IS NULL OR leg_ticks <= 0 OR estimated_leg_ticks <= 0`); got[0] != "0" {
		t.Errorf("%s durées nulles, absentes ou négatives", got[0])
	}
	// La mesure prime, l'estimation reste à côté pour la comparer.
	if got := column(t, db, `SELECT (leg_ticks = measured_leg_ticks) || '/' || (estimated_leg_ticks > 0)
		FROM vue_travel_time WHERE leg_source = 'measured'`); !slices.Equal(got, []string{"1/1"}) {
		t.Errorf("trajet mesuré : %v, attendu la mesure retenue et l'estimation présente", got)
	}
}

// R-49 : les index de Stops ne sont pas contigus. Chaque arrêt de desserte
// retrouve sa mesure par schedule_index, et la gare que Navigator a notée est
// bien celle de l'arrêt.
func TestMidwayMeasuredTimesJoinByScheduleIndex(t *testing.T) {
	db := imported(t, "midway")

	gaps := column(t, db, `SELECT count(*) FROM (SELECT train_uuid FROM extrait_measured_time
		GROUP BY train_uuid HAVING max(schedule_index) - min(schedule_index) + 1 > count(*))`)
	if gaps[0] == "0" {
		t.Fatal("aucun train aux index non contigus : le test ne prouve rien")
	}
	got := column(t, db, `SELECT count(*) || '/' || count(m.train_uuid) || '/' ||
		coalesce(sum(m.station_name <> v.destination), 0) || '/' || count(v.measured_leg_ticks)
		FROM vue_travel_time v LEFT JOIN extrait_measured_time m
		  ON m.train_uuid = v.train_uuid AND m.schedule_index = v.schedule_index`)
	// 378 passages de trains sur la desserte de leurs lignes, tous rattachés
	// à une mesure dont la gare concorde ; 17 trajets valent −1.
	if got[0] != "378/378/0/361" {
		t.Errorf("passages/rattachés/gares discordantes/trajets mesurés = %s, attendu 378/378/0/361", got[0])
	}
}

// Les deux maps de test ne portent qu'une sorte d'incohérence : leurs trains
// sans horaire, donc sans ligne.
func TestInconsistenciesOnBothMaps(t *testing.T) {
	for save, want := range map[string][]string{
		"elderland": {"train_without_line:info:2"},
		"midway":    {"train_without_line:info:8"},
	} {
		db := imported(t, save)
		got := column(t, db, `SELECT kind || ':' || severity || ':' || count(*)
			FROM extrait_inconsistency GROUP BY kind, severity ORDER BY kind`)
		if !slices.Equal(got, want) {
			t.Errorf("%s : %v, attendu %v", save, got, want)
		}
	}
}

// R-51, côté base : l'arrêt introuvable est écrit avec sa destination brute, et
// l'incohérence avec l'index de l'entrée.
func TestAStationNotFoundIsStoredWithItsDestination(t *testing.T) {
	db := newProject(t)
	w := &model.World{Trains: []model.Train{{UUID: "t1", Schedule: &model.Schedule{
		Cyclic: true,
		Entries: []model.ScheduleEntry{
			{Index: 0, Kind: model.EntryOther},
			{Index: 1, Kind: model.EntryStop, Destination: "Gare fantôme"},
		},
	}}}}
	analysis.DeriveLines(w)
	analysis.FindInconsistencies(w)
	rebuild(t, db, w)

	stops := column(t, db, `SELECT destination || '/' || coalesce(station_uuid, '-') FROM extrait_line_stop`)
	if !slices.Equal(stops, []string{"Gare fantôme/-"}) {
		t.Errorf("arrêts = %v, attendu la destination brute sans gare", stops)
	}
	found := column(t, db, `SELECT kind || '/' || severity || '/' || entity_type || '/' ||
		schedule_index || '/' || detail FROM extrait_inconsistency WHERE kind = 'station_not_found'`)
	if !slices.Equal(found, []string{"station_not_found/warning/line/1/Gare fantôme"}) {
		t.Errorf("incohérences = %v", found)
	}
}

// Navigator sauté, ses temps restent en base, et c'est sur eux que se juge une
// ligne non mesurée : ni toutes signalées, ni plus aucune.
func TestASkippedNavigatorKeepsJudgingOnTheStoredTimes(t *testing.T) {
	dir := copyFullSave(t, "midway")
	db := newProject(t)
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("premier import : %v", err)
	}
	// Une ligne dont aucun trajet n'aurait été chronométré.
	if _, err := db.SQL().Exec(`UPDATE extrait_measured_time SET leg_ticks = NULL
		WHERE train_uuid IN (SELECT train_uuid FROM extrait_train_line tl JOIN extrait_line l
		ON l.uuid = tl.line_uuid WHERE l.raw_name = 'Line A')`); err != nil {
		t.Fatalf("effacement des mesures : %v", err)
	}
	for _, f := range navigatorFiles {
		if err := os.Remove(filepath.Join(dir, "data", f)); err != nil {
			t.Fatalf("retrait de %s : %v", f, err)
		}
	}
	if _, err := sync.Import(db, dir, "test"); err != nil {
		t.Fatalf("réimport sans Navigator : %v", err)
	}
	got := column(t, db, `SELECT l.raw_name FROM extrait_inconsistency i JOIN extrait_line l
		ON l.uuid = i.entity_uuid WHERE i.kind = 'line_unmeasured'`)
	if !slices.Equal(got, []string{"Line A"}) {
		t.Errorf("lignes non mesurées après un réimport sans Navigator : %v, attendu Line A", got)
	}
}

// Navigator sauté, les incohérences se jugent sur les groupes restés en base,
// comme sur ceux qu'il aurait relus.
func TestASkippedNavigatorKeepsTheStoredGroups(t *testing.T) {
	dir := copyFullSave(t, "midway")
	db := newProject(t)
	first, err := sync.Import(db, dir, "test")
	if err != nil {
		t.Fatalf("premier import : %v", err)
	}
	for _, f := range navigatorFiles {
		if err := os.Remove(filepath.Join(dir, "data", f)); err != nil {
			t.Fatalf("retrait de %s : %v", f, err)
		}
	}
	again, err := sync.Import(db, dir, "test")
	if err != nil {
		t.Fatalf("réimport sans Navigator : %v", err)
	}
	if len(first.World.Groups) == 0 {
		t.Fatal("aucun groupe au premier import : le test ne prouve rien")
	}
	if got, want := groupKeys(again.World.Groups), groupKeys(first.World.Groups); !slices.Equal(got, want) {
		t.Errorf("groupes relus = %v, attendu ceux du premier import %v", got, want)
	}
}

func groupKeys(groups []model.StationGroup) []string {
	var out []string
	for _, g := range groups {
		for _, m := range g.Members {
			out = append(out, g.UUID+"/"+g.Name+"/"+m.StationUUID+"/"+m.StationName+"/"+m.PlatformLabel)
		}
		if len(g.Members) == 0 {
			out = append(out, g.UUID+"/"+g.Name)
		}
	}
	slices.Sort(out)
	return out
}
