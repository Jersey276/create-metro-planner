package sync_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/analysis"
	sync "github.com/Jersey276/create-metro-planner/internal/sync"
)

// R-39 et R-40 : les colonnes écrites sont celles du modèle, tel que le lecteur
// et la déduction l'ont rempli ; les totaux eux-mêmes sont vérifiés dans
// internal/reader/trains.
func TestCarriageCountsAreWritten(t *testing.T) {
	for _, save := range []string{"elderland", "midway"} {
		w, err := sync.ExtractSave(saveDir(t, save))
		if err != nil {
			t.Fatalf("%s : ExtractSave : %v", save, err)
		}
		analysis.DeduceRoles(w)
		var seats, passengers, slots int
		for _, tr := range w.Trains {
			for _, c := range tr.Carriages {
				seats += c.Seats
				passengers += c.PassengerSeats
				slots += c.StorageSlots
			}
		}
		want := fmt.Sprintf("%d %d %d", seats, passengers, slots)

		got := column(t, imported(t, save), `SELECT SUM(seats) || ' ' || SUM(passenger_seats) || ' ' ||
			SUM(storage_slots) FROM extrait_carriage`)
		if !slices.Equal(got, []string{want}) {
			t.Errorf("%s : (places, voyageurs, stockage) = %v, attendu [%s]", save, got, want)
		}
	}
}

// R-41 : chaque wagon de Midway reçoit un rôle. Le seul wagon à commandes dont
// l'unique siège est celui du conducteur sort en locomotive ; tous les autres
// wagons à commandes ont des places et sortent en voiture pilote.
func TestMidwayRoles(t *testing.T) {
	db := imported(t, "midway")

	got := column(t, db, `SELECT COALESCE(role, '-') || ' ' || count(*)
		FROM extrait_carriage GROUP BY role ORDER BY role`)
	want := []string{"driving_trailer 71", "locomotive 1", "passenger 135"}
	if !slices.Equal(got, want) {
		t.Errorf("rôles = %v, attendu %v", got, want)
	}
	if bad := column(t, db, `SELECT count(*) FROM extrait_carriage
		WHERE (role = 'locomotive') != (has_controls = 1 AND seats <= 1)
		   OR (role = 'driving_trailer') != (has_controls = 1 AND seats > 1)`); bad[0] != "0" {
		t.Errorf("%s wagons à commandes mal classés", bad[0])
	}
	loco := column(t, db, `SELECT t.name FROM extrait_carriage c
		JOIN extrait_train t ON t.uuid = c.train_uuid WHERE c.role = 'locomotive'`)
	if !slices.Equal(loco, []string{`Maintenance`}) {
		t.Errorf("locomotives = %v, attendu le train « Maintenance »", loco)
	}

	// Moins que les blocs-sièges : les sièges de conducteur ne comptent pas.
	if seats := column(t, db, `SELECT SUM(passenger_capacity) || ' ' || SUM(baggage_capacity) || ' ' ||
		SUM(freight_capacity) FROM vue_carriage`); !slices.Equal(seats, []string{"3315 0 0"}) {
		t.Errorf("capacité (voyageurs, bagages, fret) = %v, attendu [3315 0 0]", seats)
	}
	if mixed := column(t, db, `SELECT count(*) FROM vue_train_capacity WHERE is_mixed`); mixed[0] != "0" {
		t.Errorf("%s trains mixtes, attendu 0", mixed[0])
	}
}

// R-43 : le train d'Elderland sans aucune place n'a aucune capacité ni aucun
// rôle « voyageurs », et son wagon vide reste sans rôle.
func TestATrainWithoutSeats(t *testing.T) {
	db := imported(t, "elderland")

	const seatless = `(SELECT train_uuid FROM extrait_carriage
		GROUP BY train_uuid HAVING SUM(seats) = 0)`
	roles := column(t, db, `SELECT COALESCE(role, '-') FROM vue_carriage
		WHERE train_uuid IN `+seatless+` ORDER BY position`)
	if !slices.Equal(roles, []string{"locomotive", "-"}) {
		t.Errorf("rôles = %v, attendu [locomotive -]", roles)
	}
	capacity := column(t, db, `SELECT passenger_capacity || '/' || baggage_capacity || '/' ||
		freight_capacity FROM vue_train_capacity WHERE train_uuid IN `+seatless)
	if !slices.Equal(capacity, []string{"0/0/0"}) {
		t.Errorf("capacité = %v, attendu [0/0/0]", capacity)
	}

	// Les deux autres trains sont conduits par blaze burner : leurs voitures
	// pilotes gardent toutes leurs places.
	if total := column(t, db, `SELECT SUM(passenger_capacity) FROM vue_train_capacity`); total[0] != "98" {
		t.Errorf("capacité voyageurs = %s, attendu 98", total[0])
	}
}

// R-42 : un rôle corrigé à la main survit au réimport, la déduction ne
// l'écrase pas, et la capacité comptée suit le rôle corrigé.
func TestAManualRoleSurvivesAReimport(t *testing.T) {
	db := imported(t, "midway")
	var train string
	if err := db.SQL().QueryRow(`SELECT train_uuid FROM extrait_carriage
		WHERE role = 'passenger' ORDER BY train_uuid, position LIMIT 1`).Scan(&train); err != nil {
		t.Fatalf("choix d'un wagon : %v", err)
	}
	if _, err := db.SQL().Exec(`INSERT INTO saisi_carriage_role (train_uuid, position, role)
		VALUES (?, 1, 'freight')`, train); err != nil {
		t.Fatalf("saisie du rôle : %v", err)
	}

	if _, err := sync.Import(db, saveDir(t, "midway"), "test"); err != nil {
		t.Fatalf("réimport : %v", err)
	}

	got := column(t, db, `SELECT c.role || ' ' || v.role || ' ' || v.role_is_manual || ' ' ||
		v.passenger_capacity || ' ' || v.freight_capacity
		FROM extrait_carriage c JOIN vue_carriage v USING (train_uuid, position)
		WHERE train_uuid = ? AND position = 1`, train)
	if !slices.Equal(got, []string{"passenger freight 1 0 0"}) {
		t.Errorf("wagon corrigé (déduit, effectif, manuel, voyageurs, fret) = %v, "+
			"attendu [passenger freight 1 0 0]", got)
	}
	// Un wagon de fret sans stockage ne compte rien, mais le train combine
	// désormais voyageurs et fret : il est mixte.
	if mixed := column(t, db, `SELECT is_mixed FROM vue_train_capacity WHERE train_uuid = ?`,
		train); !slices.Equal(mixed, []string{"1"}) {
		t.Errorf("is_mixed = %v, attendu [1]", mixed)
	}
}

// Une voiture pilote conduite à la main, corrigée en « voyageurs », garde le siège
// du conducteur hors de sa capacité.
func TestAManualPassengerWithControlsKeepsTheDriverSeat(t *testing.T) {
	db := imported(t, "midway")
	var train string
	var position, seats, passengers int
	if err := db.SQL().QueryRow(`SELECT train_uuid, position, seats, passenger_seats
		FROM extrait_carriage WHERE role = 'driving_trailer' AND passenger_seats < seats
		ORDER BY train_uuid, position LIMIT 1`).Scan(&train, &position, &seats, &passengers); err != nil {
		t.Fatalf("choix d'une voiture pilote conduite à la main : %v", err)
	}
	if passengers != seats-1 {
		t.Fatalf("passenger_seats = %d pour %d sièges, attendu %d", passengers, seats, seats-1)
	}
	if _, err := db.SQL().Exec(`INSERT INTO saisi_carriage_role (train_uuid, position, role)
		VALUES (?, ?, 'passenger')`, train, position); err != nil {
		t.Fatalf("saisie du rôle : %v", err)
	}

	got := column(t, db, `SELECT role || ' ' || passenger_capacity FROM vue_carriage
		WHERE train_uuid = ? AND position = ?`, train, position)
	if want := fmt.Sprintf("passenger %d", passengers); !slices.Equal(got, []string{want}) {
		t.Errorf("wagon corrigé (rôle, voyageurs) = %v, attendu [%s]", got, want)
	}
}
