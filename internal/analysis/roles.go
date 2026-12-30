package analysis

import (
	"slices"

	"github.com/Jersey276/create-metro-planner/internal/model"
)

// DeduceRoles sets the role of every carriage from its controls, seats and
// storage.
//
// La déduction ne voit que la sauvegarde : un rôle corrigé à la main vit dans
// saisi_carriage_role et prime à la lecture, sans que l'import ait à le connaître.
func DeduceRoles(w *model.World) {
	for i := range w.Trains {
		deduceTrainRoles(&w.Trains[i])
	}
}

func deduceTrainRoles(t *model.Train) {
	carriesPassengers := slices.ContainsFunc(t.Carriages, func(c model.Carriage) bool {
		return passengerSeats(c, t.AutoDriven) > 0
	})
	for i := range t.Carriages {
		c := &t.Carriages[i]
		c.Role = deduceRole(*c, t.AutoDriven, carriesPassengers)
	}
}

// deduceRole applies the plan's table. Un wagon sans commande, sans place et sans
// stockage reste sans rôle : seul le joueur peut le dire technique.
func deduceRole(c model.Carriage, autoDriven, trainCarriesPassengers bool) model.CarriageRole {
	switch {
	case c.HasControls && passengerSeats(c, autoDriven) == 0:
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
// n'offre donc aucune place : c'est une locomotive. vue_carriage applique la même
// règle à la capacité comptée.
func passengerSeats(c model.Carriage, autoDriven bool) int {
	if c.HasControls && !autoDriven && c.Seats > 0 {
		return c.Seats - 1
	}
	return c.Seats
}
