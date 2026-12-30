package analysis

import (
	"slices"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/model"
)

// car builds a carriage: controls, seats, storage slots.
func car(controls bool, seats, slots int) model.Carriage {
	return model.Carriage{HasControls: controls, Seats: seats, StorageSlots: slots}
}

func rolesOf(autoDriven bool, cars ...model.Carriage) []model.CarriageRole {
	w := &model.World{Trains: []model.Train{{AutoDriven: autoDriven, Carriages: cars}}}
	DeduceRoles(w)
	var out []model.CarriageRole
	for _, c := range w.Trains[0].Carriages {
		out = append(out, c.Role)
	}
	return out
}

const (
	loco    = model.RoleLocomotive
	pilot   = model.RoleDrivingTrailer
	coach   = model.RolePassenger
	baggage = model.RoleBaggage
	freight = model.RoleFreight
)

func TestDeduceRoles(t *testing.T) {
	cases := []struct {
		name string
		auto bool
		cars []model.Carriage
		want []model.CarriageRole
	}{
		{"rame automatique à deux voitures pilotes", true,
			[]model.Carriage{car(true, 15, 0), car(false, 18, 0), car(true, 15, 0)},
			[]model.CarriageRole{pilot, coach, pilot}},
		{"locomotive sans siège", true,
			[]model.Carriage{car(true, 0, 0), car(false, 34, 0)},
			[]model.CarriageRole{loco, coach}},
		// Le seul siège est celui du conducteur : aucune place passager.
		{"engin conduit à la main, un seul siège", false,
			[]model.Carriage{car(true, 1, 54)},
			[]model.CarriageRole{loco}},
		// Sous blaze burner, le même siège est une place passager.
		{"engin automatique, un seul siège", true,
			[]model.Carriage{car(true, 1, 0)},
			[]model.CarriageRole{pilot}},
		{"voyageurs avec stockage", false,
			[]model.Carriage{car(true, 10, 0), car(false, 12, 27)},
			[]model.CarriageRole{pilot, coach}},
		// Fourgon et fret : aucun cas sur les maps, d'où des wagons construits.
		{"fourgon à bagages dans un train de voyageurs", true,
			[]model.Carriage{car(true, 15, 0), car(false, 0, 54), car(false, 18, 0)},
			[]model.CarriageRole{pilot, baggage, coach}},
		{"train de fret", true,
			[]model.Carriage{car(true, 0, 0), car(false, 0, 54), car(false, 0, 40)},
			[]model.CarriageRole{loco, freight, freight}},
		// Le siège du conducteur ne fait pas un train de voyageurs.
		{"fret derrière un engin conduit à la main", false,
			[]model.Carriage{car(true, 1, 0), car(false, 0, 27)},
			[]model.CarriageRole{loco, freight}},
		// R-43 : un train sans place ne produit aucun rôle « voyageurs », et un
		// wagon vide n'en reçoit aucun.
		{"train sans place", false,
			[]model.Carriage{car(true, 0, 0), car(false, 0, 0)},
			[]model.CarriageRole{loco, ""}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := rolesOf(c.auto, c.cars...); !slices.Equal(got, c.want) {
				t.Errorf("rôles = %v, attendu %v", got, c.want)
			}
		})
	}
}

// Les trains se déduisent chacun pour soi : des voyageurs dans un train ne font
// pas d'un wagon de fret d'un autre train un fourgon à bagages.
func TestDeduceRolesPerTrain(t *testing.T) {
	w := &model.World{Trains: []model.Train{
		{AutoDriven: true, Carriages: []model.Carriage{car(true, 15, 0)}},
		{AutoDriven: true, Carriages: []model.Carriage{car(true, 0, 0), car(false, 0, 27)}},
	}}
	DeduceRoles(w)
	if got := w.Trains[1].Carriages[1].Role; got != freight {
		t.Errorf("rôle = %q, attendu %q", got, freight)
	}
}

func TestPassengerSeats(t *testing.T) {
	cases := []struct {
		name string
		c    model.Carriage
		auto bool
		want int
	}{
		{"voiture pilote conduite à la main", car(true, 15, 0), false, 14},
		{"voiture pilote automatique", car(true, 15, 0), true, 15},
		{"voiture sans commande", car(false, 18, 0), false, 18},
		{"commandes sans siège", car(true, 0, 0), false, 0},
	}
	for _, c := range cases {
		if got := passengerSeats(c.c, c.auto); got != c.want {
			t.Errorf("%s : %d places, attendu %d", c.name, got, c.want)
		}
	}
}

// Les places voyageurs sont posées sur le wagon, pour que l'import les écrive
// sans refaire le calcul.
func TestDeduceRolesSetsPassengerSeats(t *testing.T) {
	w := &model.World{Trains: []model.Train{
		{Carriages: []model.Carriage{car(true, 15, 0), car(false, 18, 0)}},
		{AutoDriven: true, Carriages: []model.Carriage{car(true, 15, 0)}},
	}}
	DeduceRoles(w)
	got := []int{
		w.Trains[0].Carriages[0].PassengerSeats,
		w.Trains[0].Carriages[1].PassengerSeats,
		w.Trains[1].Carriages[0].PassengerSeats,
	}
	if want := []int{14, 18, 15}; !slices.Equal(got, want) {
		t.Errorf("places voyageurs = %v, attendu %v", got, want)
	}
}
