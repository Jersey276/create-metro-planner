package trains

import (
	"slices"
	"strings"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/nbt"
)

// parseCarriages reads the carriages of one train, in order.
//
// L'ordre de la liste EST le rang dans le train : Position s'en déduit, et rien
// dans le NBT ne le porte séparément.
func parseCarriages(t nbt.Compound) []model.Carriage {
	entries := nbt.ListOrEmpty(t, keyCarriages)
	out := make([]model.Carriage, 0, len(entries))
	for _, cv := range entries {
		c, ok := cv.(nbt.Compound)
		if !ok {
			// Un wagon mal formé est sauté et non fatal, à la différence d'un
			// train sans identifiant : le train reste exploitable amputé d'un
			// wagon, là où un train sans clé ne se rattache à rien.
			continue
		}
		out = append(out, model.Carriage{
			// Le rang vient de la longueur courante et non de l'index de la
			// liste : un wagon sauté laisserait sinon un trou (0, 2, 3…), ce
			// que la clé primaire (train_uuid, position) n'attend pas.
			Position:         len(out),
			HasControls:      hasControls(c),
			HasElectricMotor: nbt.GetBoolOr(c, false, keyMotor),
			// Spacing est l'empattement, l'écart entre les deux bogies du
			// wagon, et non sa longueur hors tout, qui exigerait de parcourir
			// la contraption.
			Wheelbase: float64(nbt.GetIntOr(c, 0, "Spacing")),
		})
	}
	return out
}

// hasControls reports whether a carriage has driving controls on either end.
//
// C'est ce qui fait la conduite automatique : un train dont aucun wagon n'est
// armé ne roule pas tout seul.
func hasControls(c nbt.Compound) bool {
	return nbt.GetBoolOr(c, false, "FrontConductor") ||
		nbt.GetBoolOr(c, false, "BackConductor")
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
// Les deux réponses sont distinctes : un capteur dont le TypeID n'est pas connu
// rend « capte du courant » sans type. C'est le fait qui compte, et une version
// ultérieure du mod ajoutant un troisième type ne doit pas faire passer un train
// électrifié pour thermique. Le modèle n'a pas de valeur « type inconnu » et le
// CHECK de extrait_train.pickup_type ne l'accepterait pas, d'où le booléen.
//
// CEEPantographs n'est pas remonté dans model.Carriage, d'où la relecture du NBT
// ici : c'est le seul champ des wagons que parseCarriages ne garde pas.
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
			// Le pantographe prime sur le patin quand un train porte les deux :
			// il faut une caténaire, donc c'est la contrainte la plus forte sur
			// l'infrastructure, et c'est elle que la planification doit voir.
			// Aucune des deux maps n'en pose, mais garder le premier type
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
// guillemets littéraux : la sauvegarde contient `"A"` et non A. Les rendre tels
// quels afficherait les guillemets partout dans l'interface.
func trainName(t nbt.Compound) string {
	name := nbt.GetStringOr(t, "", "Name")
	if len(name) >= 2 && strings.HasPrefix(name, `"`) && strings.HasSuffix(name, `"`) {
		return name[1 : len(name)-1]
	}
	return name
}
