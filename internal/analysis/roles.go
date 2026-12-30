package analysis

import (
	"slices"

	"github.com/Jersey276/create-metro-planner/internal/model"
)

// DeduceRoles sets the passenger seats and the role of every carriage from its
// controls, seats and storage.
//
// La déduction ne voit que la sauvegarde : un rôle corrigé à la main vit dans
// saisi_carriage_role et prime à la lecture, sans que l'import ait à le connaître.
func DeduceRoles(w *model.World) {
	for i := range w.Trains {
		deduceTrainRoles(&w.Trains[i])
	}
}

func deduceTrainRoles(t *model.Train) {
	for i := range t.Carriages {
		c := &t.Carriages[i]
		c.PassengerSeats = passengerSeats(*c, t.AutoDriven)
	}
	carriesPassengers := slices.ContainsFunc(t.Carriages, func(c model.Carriage) bool {
		return c.PassengerSeats > 0
	})
	for i := range t.Carriages {
		c := &t.Carriages[i]
		c.Role = deduceRole(*c, carriesPassengers)
	}
}

// deduceRole applies the plan's table to a carriage whose passenger seats are set.
func deduceRole(c model.Carriage, trainCarriesPassengers bool) model.CarriageRole {
	switch {
	case c.HasControls && c.PassengerSeats == 0:
		return model.RoleLocomotive
	case c.HasControls:
		return model.RoleDrivingTrailer
	case c.Seats > 0:
		return model.RolePassenger
	case c.StorageSlots > 0 && trainCarriesPassengers:
		return model.RoleBaggage
	case c.StorageSlots > 0:
		return model.RoleFreight
	}
	return ""
}

// passengerSeats is how many seats of a carriage are left to passengers.
//
// Sur un wagon à commandes, une place revient au conducteur, sauf si un blaze
// burner conduit le train. Un engin dont l'unique siège est celui du conducteur
// n'offre donc aucune place : c'est une locomotive.
func passengerSeats(c model.Carriage, autoDriven bool) int {
	if c.HasControls && !autoDriven && c.Seats > 0 {
		return c.Seats - 1
	}
	return c.Seats
}
