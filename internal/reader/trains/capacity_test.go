package trains

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/nbt"
)

// contraption builds a Entity/Contraption holding the given blocks, one
// BlockList entry per name.
func contraption(names ...string) nbt.Compound {
	var palette, blocks []any
	index := map[string]int{}
	for _, n := range names {
		i, ok := index[n]
		if !ok {
			i = len(palette)
			index[n] = i
			palette = append(palette, nbt.Compound{"Name": n})
		}
		blocks = append(blocks, nbt.Compound{"State": int32(i)})
	}
	return nbt.Compound{keyBlocks: nbt.Compound{keyPalette: palette, keyBlockList: blocks}}
}

// seatsByMod counts the seat blocks of a save's carriages per mod namespace,
// straight from the NBT, to tell Create seats from Interiors ones.
func seatsByMod(t *testing.T, save string) map[string]int {
	t.Helper()
	root, err := nbt.ReadDatFile(filepath.Join(saveDir(t, save), "data", "create_tracks.dat"))
	if err != nil {
		t.Fatalf("lecture : %v", err)
	}
	out := map[string]int{}
	for _, tv := range nbt.ListOrEmpty(root, keyTrains) {
		for _, cv := range nbt.ListOrEmpty(tv.(nbt.Compound), keyCarriages) {
			ct, _ := nbt.GetCompound(cv.(nbt.Compound), keyEntity, keyContraption)
			for _, name := range blockNames(ct) {
				if seat, _ := classify(name); seat {
					out[strings.SplitN(name, ":", 2)[0]]++
				}
			}
		}
	}
	return out
}

func totalSeats(t *testing.T, save string) (seats, slots int) {
	t.Helper()
	for _, tr := range world(t, save).Trains {
		for _, c := range tr.Carriages {
			seats += c.Seats
			slots += c.StorageSlots
		}
	}
	return seats, slots
}

// R-39 : Elderland n'a que des sièges Create, 98 en tout.
func TestElderlandSeatsAreCreateSeatsOnly(t *testing.T) {
	seats, slots := totalSeats(t, "elderland")
	if seats != 98 {
		t.Errorf("places = %d, attendu 98", seats)
	}
	if slots != 0 {
		t.Errorf("emplacements de stockage = %d, attendu 0", slots)
	}
	if by := seatsByMod(t, "elderland"); by["create"] != 98 || by["interiors"] != 0 {
		t.Errorf("sièges par mod = %v, attendu 98 Create et aucune banquette Interiors", by)
	}
}

// R-40 : sur Midway, les places sont celles des blocs-sièges, banquettes
// Interiors comprises, et non la liste Seats de la contraption, vide sur un
// train entier.
func TestMidwaySeatsCountCreateAndInteriorsBlocks(t *testing.T) {
	seats, slots := totalSeats(t, "midway")
	if seats != 3319 {
		t.Errorf("places = %d, attendu 3 319", seats)
	}
	if by := seatsByMod(t, "midway"); by["create"] != 1619 || by["interiors"] != 1700 {
		t.Errorf("sièges par mod = %v, attendu 1 619 Create et 1 700 Interiors", by)
	}
	if slots != 54 {
		t.Errorf("emplacements de stockage = %d, attendu 54", slots)
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		name  string
		seat  bool
		slots int
	}{
		{"create:red_seat", true, 0},
		{"create:light_blue_seat", true, 0},
		{"interiors:cyan_floor_chair", true, 0},
		{"interiors:brown_chair", true, 0},
		{"interiors:kelp_seat", true, 0},
		{"interiors:kelp_floor_chair", true, 0},
		{"interiors:red_cushion", false, 0},
		{"interiors:seatwood_planks", false, 0},
		{"interiors:wall_mounted_table", false, 0},
		{"create:controls", false, 0},
		{"copycats:copycat_slab", false, 0},
		{"minecraft:oak_stairs", false, 0},
		// Un siège d'un autre mod n'est pas reconnu tant qu'il n'a pas été vérifié.
		{"othermod:red_seat", false, 0},
		{"minecraft:chest", false, 27},
		{"minecraft:trapped_chest", false, 27},
		{"minecraft:barrel", false, 27},
		{"minecraft:shulker_box", false, 27},
		{"minecraft:lime_shulker_box", false, 27},
		{"create:item_vault", false, 20},
		{"create:toolbox", false, 0},
		{"create:depot", false, 0},
	}
	for _, c := range cases {
		if seat, slots := classify(c.name); seat != c.seat || slots != c.slots {
			t.Errorf("classify(%q) = %v, %d, attendu %v, %d", c.name, seat, slots, c.seat, c.slots)
		}
	}
}

// Les blocs se comptent un par un : un coffre double fait deux blocs, donc
// 54 emplacements, et chaque bloc d'un coffre-fort ajoute les siens.
func TestCountContents(t *testing.T) {
	seats, slots := countContents(contraption(
		"create:red_seat", "create:red_seat", "interiors:cyan_floor_chair",
		"minecraft:chest", "minecraft:chest", "create:item_vault", "create:item_vault",
		"create:controls", "copycats:copycat_slab",
	))
	if seats != 3 {
		t.Errorf("places = %d, attendu 3", seats)
	}
	if slots != 2*27+2*20 {
		t.Errorf("emplacements = %d, attendu %d", slots, 2*27+2*20)
	}
}

// Une contraption absente ou mal formée ne compte rien, sans paniquer : le
// wagon reste lu avec sa structure.
func TestCountContentsToleratesBrokenContraptions(t *testing.T) {
	broken := nbt.Compound{keyBlocks: nbt.Compound{
		keyPalette:   []any{"pas un compound", nbt.Compound{"Name": "create:red_seat"}},
		keyBlockList: []any{nbt.Compound{"State": int32(7)}, nbt.Compound{}, "x", nbt.Compound{"State": int32(1)}},
	}}
	cases := []struct {
		name        string
		contraption nbt.Compound
		seats       int
	}{
		{"absente", nil, 0},
		{"abîmée", broken, 1},
	}
	for _, c := range cases {
		if seats, slots := countContents(c.contraption); seats != c.seats || slots != 0 {
			t.Errorf("%s : places = %d, emplacements = %d, attendu %d et 0", c.name, seats, slots, c.seats)
		}
	}
}
