package trains

import (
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
	for i, cv := range entries {
		c, ok := cv.(nbt.Compound)
		if !ok {
			// Un wagon mal formé est sauté et non fatal, à la différence d'un
			// train sans identifiant : le train reste exploitable amputé d'un
			// wagon, là où un train sans clé ne se rattache à rien.
			continue
		}
		out = append(out, model.Carriage{
			Position: i,
			// Les commandes de conduite sont sous FrontConductor et
			// BackConductor, et non FrontControls/BackControls comme
			// l'annonçait l'issue. Relevé le 17/12/2026 : 35 de chaque sur
			// Midway, pour 68 wagons ayant au moins un côté armé.
			HasControls:      hasControls(c),
			HasElectricMotor: nbt.GetIntOr(c, 0, keyMotor) != 0,
			// Spacing est l'écart entre les deux bogies du wagon : c'est la
			// seule mesure de longueur accessible sans charger la contraption,
			// ce que le lot 2 fera. Relevé sur Midway : de 5 à 10, les 207
			// wagons ayant tous leurs deux bogies.
			Length: float64(nbt.GetIntOr(c, 0, "Spacing")),
		})
	}
	return out
}

// hasControls reports whether a carriage has driving controls on either end.
func hasControls(c nbt.Compound) bool {
	return nbt.GetIntOr(c, 0, "FrontConductor") != 0 ||
		nbt.GetIntOr(c, 0, "BackConductor") != 0
}

// hasConductor reports whether any carriage carries driving controls.
//
// C'est ce qui fait la conduite automatique : un train sans aucune commande ne
// roule pas tout seul. L'issue attribuait ces drapeaux à « FrontBlazeConductor »
// et « BackBlazeConductor », qui n'existent dans aucune des deux maps — les
// comptes qu'elle donnait (35 et 35 sur Midway) sont ceux de FrontConductor et
// BackConductor, vérifiés le 17/12/2026.
func hasConductor(carriages []model.Carriage) bool {
	for _, c := range carriages {
		if c.HasControls {
			return true
		}
	}
	return false
}

// averageSpacing is the mean distance between carriages.
//
// Le champ CarriageSpacing du train existe mais est VIDE sur les 41 trains des
// deux maps (relevé du 17/12/2026) : l'espacement réel est porté par chaque
// wagon. La moyenne vaut mieux que la première valeur, un train pouvant mêler
// des wagons d'espacements différents — Midway en a de 5 à 10.
func averageSpacing(carriages []model.Carriage) float64 {
	if len(carriages) == 0 {
		return 0
	}
	var total float64
	for _, c := range carriages {
		total += c.Length
	}
	return total / float64(len(carriages))
}

// totalLength is the sum of the carriage lengths.
func totalLength(carriages []model.Carriage) float64 {
	var total float64
	for _, c := range carriages {
		total += c.Length
	}
	return total
}

// electrification tells whether a train runs on electricity, and how.
//
// Le critère est le CONTENU et jamais la présence des champs CEE* : Electro
// Energetics les écrit dans les trains de Create même sur une map qui ne
// l'utilise pas (F1 §7, décision D-03). Elderland en est la preuve — ses trois
// trains portent tous CEETrainSoundType mais aucun moteur ni capteur.
//
// Le moteur suffit à dire « électrique » : relevé du 17/12/2026 sur Midway, 29
// trains ont un moteur et 28 ont aussi un capteur. Les 2 wagons à moteur sans
// capteur restent électriques — un train peut être motorisé sans que tous ses
// wagons captent le courant —, ils n'ont simplement pas de type de captage.
func electrification(t nbt.Compound) (bool, model.PickupType) {
	electric := false
	var pickup model.PickupType
	for _, cv := range nbt.ListOrEmpty(t, keyCarriages) {
		c, ok := cv.(nbt.Compound)
		if !ok {
			continue
		}
		if nbt.GetIntOr(c, 0, keyMotor) != 0 {
			electric = true
		}
		for _, pv := range nbt.ListOrEmpty(c, keyPantographs) {
			p, ok := pv.(nbt.Compound)
			if !ok {
				continue
			}
			if k, known := pickupByTypeID[nbt.GetStringOr(p, "", "TypeID")]; known && pickup == "" {
				// Un capteur implique l'électrification, même sans moteur
				// relevé sur ce wagon-là.
				electric = true
				pickup = k
			}
		}
	}
	return electric, pickup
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

// uuidOr reads a UUID, or "" when the field is absent or malformed.
//
// Absent n'est pas une erreur : un train sur les 38 de Midway ne déclare aucun
// graphe, et extrait_train.graph_uuid est nullable pour cela.
func uuidOr(c nbt.Compound, key string) string {
	raw, err := nbt.GetIntArray(c, key)
	if err != nil {
		return ""
	}
	uuid, err := nbt.UUIDFromInts(raw)
	if err != nil {
		return ""
	}
	return uuid
}
