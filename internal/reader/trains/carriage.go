package trains

import (
	"slices"
	"strings"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/nbt"
)

// parseCarriages reads the carriages of one train, in order, and whether a blaze
// burner drives any of them.
//
// L'ordre de la liste EST le rang dans le train : rien dans le NBT ne le porte
// séparément.
func parseCarriages(t nbt.Compound) (carriages []model.Carriage, autoDriven bool) {
	entries := nbt.ListOrEmpty(t, keyCarriages)
	out := make([]model.Carriage, 0, len(entries))
	for _, cv := range entries {
		c, ok := cv.(nbt.Compound)
		if !ok {
			// Sauté et non fatal : le train reste exploitable amputé d'un wagon.
			continue
		}
		contraption, _ := nbt.GetCompound(c, keyEntity, keyContraption)
		seats, slots := countContents(contraption)
		autoDriven = autoDriven || eitherEnd(contraption, "BlazeConductor")
		out = append(out, model.Carriage{
			// Rang pris sur la longueur courante : un wagon sauté laisserait
			// sinon un trou, que la clé primaire n'attend pas.
			Position:         len(out),
			HasControls:      eitherEnd(contraption, "Controls"),
			Seats:            seats,
			StorageSlots:     slots,
			HasElectricMotor: nbt.GetBoolOr(c, false, keyMotor),
			Wheelbase:        float64(nbt.GetIntOr(c, 0, "Spacing")),
		})
	}
	return out, autoDriven
}

// eitherEnd reports whether a contraption flag is set at its front or its back.
//
// Les drapeaux de Carriages[] (FrontConductor…) disent qu'un conducteur est
// présent, pas qu'il y a un poste de conduite : seuls ceux de la contraption
// distinguent les commandes du blaze burner conducteur.
func eitherEnd(contraption nbt.Compound, flag string) bool {
	return nbt.GetBoolOr(contraption, false, "Front"+flag) ||
		nbt.GetBoolOr(contraption, false, "Back"+flag)
}

// carriageGaps reads the distance between each pair of consecutive carriages.
//
// CarriageSpacing est un TAG_Int_Array de N−1 entrées pour N wagons. C'est
// l'écart ENTRE les wagons, à ne pas confondre avec le Spacing d'un wagon, qui
// est l'empattement entre ses deux bogies.
//
// Le lire avec ListOrEmpty le donnerait vide : un TAG_Int_Array n'est pas une
// TAG_List, et l'accesseur rend alors son défaut sans rien signaler.
func carriageGaps(t nbt.Compound) []int32 {
	gaps, err := nbt.GetIntArray(t, "CarriageSpacing")
	if err != nil {
		return nil
	}
	return gaps
}

// averageSpacing is the mean gap between consecutive carriages.
//
// La moyenne et non la première valeur : un train peut panacher ses écarts.
func averageSpacing(gaps []int32) float64 {
	if len(gaps) == 0 {
		return 0
	}
	var total int64
	for _, g := range gaps {
		total += int64(g)
	}
	return float64(total) / float64(len(gaps))
}

// totalLength is how long the whole train is, in blocks.
//
// La somme des empattements NE SUFFIT PAS : il faut y ajouter les écarts entre
// wagons, sans quoi un train sort sensiblement plus court qu'il ne l'est.
func totalLength(carriages []model.Carriage, gaps []int32) float64 {
	var total float64
	for _, c := range carriages {
		total += c.Wheelbase
	}
	for _, g := range gaps {
		total += float64(g)
	}
	return total
}

// electrification tells whether a train runs on electricity, and how.
//
// Le critère est le CONTENU et jamais la présence des champs CEE* : Electro
// Energetics les écrit dans les trains de Create même sur une map qui ne
// l'utilise pas.
//
// Deux faits suffisent à dire « électrique », et chacun seul : un moteur, ou un
// capteur de courant. Un train motorisé sans capteur reste électrique, sans
// type de captage — tous ses wagons ne captent pas forcément le courant.
func electrification(carriages []model.Carriage, hasPickup bool) bool {
	if hasPickup {
		return true
	}
	return slices.ContainsFunc(carriages, func(c model.Carriage) bool {
		return c.HasElectricMotor
	})
}

// pickupType reads how a train draws current, and whether it draws any at all.
//
// Les deux réponses sont distinctes : un capteur au TypeID inconnu rend « capte
// du courant » sans type, pour qu'un futur troisième type ne fasse pas passer un
// train électrifié pour thermique. Le modèle n'a pas de valeur « inconnu », d'où
// le booléen.
func pickupType(t nbt.Compound) (model.PickupType, bool) {
	var pickup model.PickupType
	any := false
	for _, cv := range nbt.ListOrEmpty(t, keyCarriages) {
		c, ok := cv.(nbt.Compound)
		if !ok {
			continue
		}
		for _, pv := range nbt.ListOrEmpty(c, keyPantographs) {
			p, ok := pv.(nbt.Compound)
			if !ok {
				continue
			}
			any = true
			// Le pantographe prime : il exige une caténaire, donc la contrainte
			// la plus forte sur l'infrastructure. Garder le premier type
			// rencontré ferait dépendre le résultat de l'ordre des wagons.
			switch k := pickupByTypeID[nbt.GetStringOr(p, "", "TypeID")]; {
			case k == model.PickupPantograph:
				return k, true
			case pickup == "":
				pickup = k
			}
		}
	}
	return pickup, any
}

// trainName reads a train's name, stripped of its JSON quoting.
//
// Create écrit le nom comme un Component Minecraft sérialisé, donc entouré de
// guillemets littéraux : la sauvegarde contient `"A"` et non A.
func trainName(t nbt.Compound) string {
	name := nbt.GetStringOr(t, "", "Name")
	if len(name) >= 2 && strings.HasPrefix(name, `"`) && strings.HasSuffix(name, `"`) {
		return name[1 : len(name)-1]
	}
	return name
}
