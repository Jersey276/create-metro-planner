package world_test

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/anvil"
	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/nbt"
	"github.com/Jersey276/create-metro-planner/internal/reader/tracks"
)

// stationBlock is the block Create puts down for a platform.
const stationBlock = "create:track_station"

func save(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join("..", "..", "..", "testdata", name)
	if _, err := anvil.OpenRegion(filepath.Join(dir, "region", "r.0.0.mca"), 0, 0); err != nil {
		t.Skip("extrait testdata/ absent : voir testdata/README.md")
	}
	return dir
}

func stations(t *testing.T, dir string) []model.Station {
	t.Helper()
	net, err := tracks.Read(dir)
	if err != nil {
		t.Fatalf("tracks.Read : %v", err)
	}
	if len(net.Stations) == 0 {
		t.Fatal("aucune gare dans create_tracks.dat : le test ne vérifie rien")
	}
	return net.Stations
}

func blockPositions(stations []model.Station) []anvil.BlockPos {
	out := make([]anvil.BlockPos, 0, len(stations))
	for _, s := range stations {
		out = append(out, anvil.BlockPos{X: s.BlockPos.X, Y: s.BlockPos.Y, Z: s.BlockPos.Z})
	}
	return out
}

// stationIDs collects the Id of every create:track_station block found in the
// given chunks.
func stationIDs(t *testing.T, dir string, chunks []anvil.ChunkPos) map[string]anvil.ChunkPos {
	t.Helper()
	w := anvil.OpenWorld(filepath.Join(dir, "region"))
	defer func() {
		if err := w.Close(); err != nil {
			t.Errorf("Close : %v", err)
		}
	}()

	found := map[string]anvil.ChunkPos{}
	for _, p := range chunks {
		root, err := w.Chunk(p)
		if err != nil {
			if errors.Is(err, anvil.ErrChunkAbsent) {
				continue
			}
			t.Fatalf("chunk %v : %v", p, err)
		}
		for _, be := range nbt.ListOrEmpty(root, "block_entities") {
			e, ok := be.(nbt.Compound)
			if !ok {
				continue
			}
			if id, err := nbt.GetString(e, "id"); err != nil || id != stationBlock {
				continue
			}
			uuid, err := nbt.GetUUID(e, "Id")
			if err != nil {
				// Id est un TAG_Int_Array de 4 entiers, pas une chaîne : le lire
				// comme tel rendrait silencieusement la chaîne vide, et la
				// jointure se ferait sur une clé partagée par toutes les gares.
				t.Errorf("chunk %v : un %s dont le champ Id est illisible : %v", p, stationBlock, err)
				continue
			}
			found[uuid] = p
		}
	}
	return found
}

// La jointure est le livrable de F6 : relier chaque gare de create_tracks.dat au
// bloc réellement posé dans region/, par son Id.
func TestStationsJoinTheirBlockEntity(t *testing.T) {
	dir := save(t, "elderland")
	st := stations(t, dir)

	found := stationIDs(t, dir, anvil.ChunksAround(blockPositions(st), 1))
	for _, s := range st {
		if _, ok := found[s.UUID]; !ok {
			t.Errorf("gare %q (%s) en %v : aucun %s correspondant dans region/",
				s.Name, s.UUID, s.BlockPos, stationBlock)
		}
	}
	if len(found) != len(st) {
		t.Errorf("%d blocs de gare trouvés pour %d gares", len(found), len(st))
	}
}

// Ce test est la raison d'être de la marge : sans elle, la jointure rate plus de
// la moitié des gares. Les positions de create_tracks.dat désignent souvent le
// tronçon et non le bloc posé à côté — jusqu'à 20 blocs d'écart, soit un chunk.
//
// Il échouera le jour où l'extraction rendra les positions exactes ; c'est alors
// la marge qu'il faudra retirer, pas ce test qu'il faudra desserrer.
func TestMarginIsWhatMakesTheJoinComplete(t *testing.T) {
	dir := save(t, "elderland")
	st := stations(t, dir)
	pos := blockPositions(st)

	exact := stationIDs(t, dir, anvil.ChunksAround(pos, 0))
	margin := stationIDs(t, dir, anvil.ChunksAround(pos, 1))

	if len(exact) >= len(st) {
		t.Fatalf("le rayon 0 retrouve déjà %d gares sur %d : la marge de "+
			"ChunksAround n'a plus de raison d'être", len(exact), len(st))
	}
	if len(margin) <= len(exact) {
		t.Errorf("la marge n'apporte rien : %d gares au rayon 0, %d au rayon 1",
			len(exact), len(margin))
	}
	for uuid := range exact {
		if _, ok := margin[uuid]; !ok {
			t.Errorf("la gare %s est trouvée au rayon 0 mais perdue au rayon 1", uuid)
		}
	}
}

// Élargir la marge ouvre plus de chunks sans trouver une gare de plus : c'est ce
// qui justifie de s'arrêter à 1 plutôt que de prendre une marge confortable.
func TestWiderMarginOnlyCostsChunks(t *testing.T) {
	dir := save(t, "elderland")
	st := stations(t, dir)
	pos := blockPositions(st)

	one := anvil.ChunksAround(pos, 1)
	two := anvil.ChunksAround(pos, 2)
	if len(two) <= len(one) {
		t.Fatalf("rayon 2 : %d chunks, rayon 1 : %d — la marge ne s'élargit pas",
			len(two), len(one))
	}
	if got := len(stationIDs(t, dir, two)); got != len(st) {
		t.Errorf("rayon 2 : %d gares, attendu %d", got, len(st))
	}
}
