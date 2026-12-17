package trains

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/nbt"
	"github.com/Jersey276/create-metro-planner/internal/reader"
)

// Les clés de la section Trains de create_tracks.dat, relevées sur les deux
// maps le 17/12/2026. Plusieurs diffèrent de ce qu'annonçait l'issue #8 : le
// graphe est sous « Graph » et non « GraphId », et les commandes de conduite
// sous « FrontConductor »/« BackConductor » et non « FrontControls »/
// « BackControls ». Les regrouper ici évite qu'une chaîne nue se disperse.
const (
	keyTrains    = "Trains"
	keyCarriages = "Carriages"

	// Les champs d'Electro Energetics sont préfixés CEE. Ils existent même sur
	// une map qui n'utilise pas le mod (F1 §7) : c'est leur contenu qui tranche.
	keyMotor       = "CEEHasElectricMotor"
	keyPantographs = "CEEPantographs"
)

// Les types de capteur de courant d'Electro Energetics, portés par le TypeID
// d'une entrée de CEEPantographs. Relevé le 17/12/2026 : seul le patin apparaît
// sur Midway (112 entrées), le pantographe n'y est pas posé — d'où la table
// plutôt qu'un test sur une seule valeur.
var pickupByTypeID = map[string]model.PickupType{
	"electroenergetics:rail_contact_shoe": model.PickupShoe,
	"electroenergetics:pantograph":        model.PickupPantograph,
}

// Extractor reads the trains of a save into the model.
//
// Il implémente reader.Extractor et concatène dans model.World, comme tracks
// (décision D-20) : l'orchestrateur n'a donc aucune recopie à écrire.
type Extractor struct{}

// RequiredMod returns "" : les trains sont du Create nu, toujours disponible.
//
// L'électrification dépend d'Electro Energetics, mais elle se lit sur les mêmes
// wagons : subordonner tout l'extracteur à ce mod perdrait les trains d'une map
// qui ne l'installe pas.
func (Extractor) RequiredMod() string { return "" }

// Extract fills dst with the trains. La sauvegarde n'est jamais écrite.
func (Extractor) Extract(s *reader.Save, dst *model.World) error {
	root, err := nbt.ReadDatFile(filepath.Join(s.Path, "data", "create_tracks.dat"))
	if err != nil {
		return fmt.Errorf("trains: %w", err)
	}
	return parse(root, dst)
}

// Read extracts the trains of a save into a fresh World.
//
// Raccourci pour les appelants qui n'ont qu'un extracteur à lancer — les tests,
// surtout. L'orchestrateur, lui, passe par Extractor.
func Read(savePath string) (*model.World, error) {
	var w model.World
	if err := (Extractor{}).Extract(&reader.Save{Path: savePath}, &w); err != nil {
		return nil, err
	}
	return &w, nil
}

// parse fills dst from the decoded file.
//
// Comme dans tracks, le résultat est monté à part puis versé d'un bloc : un
// fichier à moitié lu ne doit rien laisser derrière lui.
func parse(root nbt.Compound, dst *model.World) error {
	entries := nbt.ListOrEmpty(root, keyTrains)
	out := make([]model.Train, 0, len(entries))

	for i, tv := range entries {
		t, ok := tv.(nbt.Compound)
		if !ok {
			return fmt.Errorf("trains: %s[%d] n'est pas un compound", keyTrains, i)
		}
		uuid, err := nbt.GetUUID(t, "Id")
		if err != nil {
			return fmt.Errorf("trains: %s[%d]/Id : %w", keyTrains, i, err)
		}
		out = append(out, parseTrain(t, uuid))
	}

	// Concaténer et non affecter : plusieurs extracteurs remplissent le même
	// World, et une affectation écraserait ce qu'un autre y a déjà mis.
	dst.Trains = append(dst.Trains, out...)
	return nil
}

// parseTrain builds one train and its carriages.
func parseTrain(t nbt.Compound, uuid string) model.Train {
	carriages := parseCarriages(t)
	gaps := carriageGaps(t)
	pickup, hasPickup := pickupType(t)
	return model.Train{
		UUID: uuid,
		Name: trainName(t),
		// Le graphe est facultatif : un train sur 38 n'en déclare aucun sur
		// Midway, et la colonne extrait_train.graph_uuid est nullable avec
		// ON DELETE SET NULL pour cette raison.
		GraphUUID:   nbt.GetUUIDOr(t, "", "Graph"),
		Backwards:   nbt.GetBoolOr(t, false, "Backwards"),
		DoubleEnded: nbt.GetBoolOr(t, false, "DoubleEnded"),
		IsHandcar:   nbt.GetBoolOr(t, false, "IsHandcar"),
		Carriages:   carriages,
		AutoDriven: slices.ContainsFunc(carriages, func(c model.Carriage) bool {
			return c.HasControls
		}),
		// L'espacement est celui ENTRE les wagons ; la longueur y ajoute leurs
		// empattements. Les deux se lisent de sources différentes, d'où les
		// deux arguments.
		CarriageSpacing: averageSpacing(gaps),
		Length:          totalLength(carriages, gaps),
		Electric:        electrification(carriages, hasPickup),
		PickupType:      pickup,
	}
}
