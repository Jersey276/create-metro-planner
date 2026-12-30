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

// classify tells whether a block is one passenger seat, and how many item slots
// it holds.
//
// Les sièges reprennent l'étiquette create:seats, complétée par Create: Interiors
// (fauteuils, banquettes et siège en varech). Une banquette Interiors ne peut
// figurer dans une contraption que si le mod est chargé : la reconnaître ne
// demande donc pas de consulter sa détection.
func classify(name string) (seat bool, slots int) {
	ns, id, _ := strings.Cut(name, ":")
	switch ns {
	case "create":
		seat = strings.HasSuffix(id, "_seat")
	case "interiors":
		seat = strings.HasSuffix(id, "_chair") || strings.HasSuffix(id, "_seat")
	case "minecraft":
		if strings.HasSuffix(id, "_shulker_box") {
			return false, slotsPerBlock["minecraft:shulker_box"]
		}
	}
	return seat, slotsPerBlock[name]
}

// blockNames lists the name of every block of a contraption, one per BlockList
// entry; a malformed entry is skipped.
func blockNames(contraption nbt.Compound) []string {
	palette := nbt.ListOrEmpty(contraption, keyBlocks, keyPalette)
	blocks := nbt.ListOrEmpty(contraption, keyBlocks, keyBlockList)
	names := make([]string, 0, len(blocks))
	for _, bv := range blocks {
		b, ok := bv.(nbt.Compound)
		if !ok {
			continue
		}
		state := nbt.GetIntOr(b, -1, "State")
		if state < 0 || state >= int64(len(palette)) {
			continue
		}
		p, ok := palette[state].(nbt.Compound)
		if !ok {
			continue
		}
		names = append(names, nbt.GetStringOr(p, "", "Name"))
	}
	return names
}

// countContents counts the seats and item slots of a carriage's contraption.
//
// Les places se comptent sur les blocs-sièges : Create laisse vide la liste Seats
// de la contraption sur certaines rames.
func countContents(contraption nbt.Compound) (seats, slots int) {
	for _, name := range blockNames(contraption) {
		seat, n := classify(name)
		if seat {
			seats++
		}
		slots += n
	}
	return seats, slots
}
