package trains

import (
	"strings"

	"github.com/Jersey276/create-metro-planner/internal/nbt"
)

// Les clés de Entity/Contraption, la structure de blocs d'un wagon.
const (
	keyBlocks    = "Blocks"
	keyPalette   = "Palette"
	keyBlockList = "BlockList"
)

// slotsPerBlock gives how many item slots one block of a container offers once
// mounted on a train.
//
// Ce sont les stockages que Create monte sur une contraption (étiquettes
// chest_mounted_storage et simple_mounted_storage, plus le coffre-fort) ; les
// boîtes à outils, présentoirs et distributeurs n'emportent pas de chargement.
// Un coffre double est fait de deux blocs : il compte 2 × 27 sans traitement
// particulier.
var slotsPerBlock = map[string]int{
	"minecraft:chest":         27,
	"minecraft:trapped_chest": 27,
	"minecraft:barrel":        27,
	"minecraft:shulker_box":   27,
	"create:item_vault":       20,
}

// isSeat tells whether a block is one passenger seat.
//
// La liste reprend l'étiquette create:seats, complétée par Create: Interiors
// (fauteuils, banquettes et siège en varech). Une banquette Interiors ne peut
// figurer dans une contraption que si le mod est chargé : la reconnaître ne
// demande donc pas de consulter sa détection.
func isSeat(name string) bool {
	switch {
	case strings.HasPrefix(name, "create:"):
		return strings.HasSuffix(name, "_seat")
	case strings.HasPrefix(name, "interiors:"):
		return strings.HasSuffix(name, "_chair") || strings.HasSuffix(name, "_seat")
	}
	return false
}

// storageSlots is how many item slots one block holds, 0 for a non-container.
func storageSlots(name string) int {
	if strings.HasPrefix(name, "minecraft:") && strings.HasSuffix(name, "_shulker_box") {
		return slotsPerBlock["minecraft:shulker_box"]
	}
	return slotsPerBlock[name]
}

// countContents counts the seats and item slots of a carriage's contraption.
//
// Les places se comptent sur les blocs-sièges et non sur la liste Seats de la
// contraption, que Create laisse vide sur certaines rames.
//
// BlockList désigne chaque bloc par son rang dans Palette : on qualifie la
// palette une fois, puis on additionne.
func countContents(contraption nbt.Compound) (seats, slots int) {
	palette := nbt.ListOrEmpty(contraption, keyBlocks, keyPalette)
	seatAt := make([]bool, len(palette))
	slotsAt := make([]int, len(palette))
	for i, pv := range palette {
		p, ok := pv.(nbt.Compound)
		if !ok {
			continue
		}
		name := nbt.GetStringOr(p, "", "Name")
		seatAt[i] = isSeat(name)
		slotsAt[i] = storageSlots(name)
	}
	for _, bv := range nbt.ListOrEmpty(contraption, keyBlocks, keyBlockList) {
		b, ok := bv.(nbt.Compound)
		if !ok {
			continue
		}
		state := nbt.GetIntOr(b, -1, "State")
		if state < 0 || state >= int64(len(palette)) {
			continue
		}
		if seatAt[state] {
			seats++
		}
		slots += slotsAt[state]
	}
	return seats, slots
}
