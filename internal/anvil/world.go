package anvil

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"

	"github.com/Jersey276/create-metro-planner/internal/nbt"
)

// World is a save's region directory, read chunk by chunk on demand.
//
// Les fichiers de région sont ouverts à la première demande et gardés ouverts :
// plusieurs gares tombent dans la même région, et rouvrir le fichier à chaque
// fois relirait son en-tête de 8 Kio pour rien.
type World struct {
	dir     string
	regions map[RegionPos]*Region
	// Compte les appels à OpenRegion, et non les fichiers encore ouverts : un
	// fichier rouvert écrase son entrée dans regions, où la fuite ne se voit donc
	// pas.
	opened int
	// missing retient les régions absentes, pour ne pas retenter os.Open à
	// chaque chunk d'une zone jamais visitée par un joueur.
	missing map[RegionPos]bool
}

// OpenWorld prepares to read the region files of dir, without opening any.
func OpenWorld(dir string) *World {
	return &World{
		dir:     dir,
		regions: map[RegionPos]*Region{},
		missing: map[RegionPos]bool{},
	}
}

// Close releases every region file opened so far.
func (w *World) Close() error {
	var first error
	for _, r := range w.regions {
		if err := r.Close(); err != nil && first == nil {
			first = err
		}
	}
	clear(w.regions)
	return first
}

// Chunk decodes the chunk at p, opening its region file if needed.
//
// Rend ErrChunkAbsent quand le chunk n'existe pas, que ce soit parce que sa
// région n'a jamais été écrite ou parce que l'emplacement est vide : pour
// l'appelant, les deux cas disent la même chose.
func (w *World) Chunk(p ChunkPos) (nbt.Compound, error) {
	r, err := w.region(p)
	if err != nil {
		return nil, err
	}
	return r.Chunk(p)
}

// region returns the open region file holding p.
func (w *World) region(p ChunkPos) (*Region, error) {
	key := p.Region()
	if w.missing[key] {
		return nil, fmt.Errorf("région %d,%d : %w", key.X, key.Z, ErrChunkAbsent)
	}
	if r, ok := w.regions[key]; ok {
		return r, nil
	}

	w.opened++
	r, err := OpenRegion(filepath.Join(w.dir, p.FileName()), key)
	if err != nil {
		// Une région absente ou vide est le cas normal d'une zone jamais visitée :
		// elle est retenue comme telle, pour ne pas retenter os.Open à chaque chunk,
		// et non remontée comme une panne de lecture.
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, ErrChunkAbsent) {
			w.missing[key] = true
			return nil, fmt.Errorf("région %d,%d : %w", key.X, key.Z, ErrChunkAbsent)
		}
		return nil, err
	}
	w.regions[key] = r
	return r, nil
}

// BlockPos is a block position, as the extractors already hold one.
type BlockPos struct {
	X, Y, Z int
}

// ChunksAround gives the chunks covering a set of block positions, plus a margin
// of radius chunks around each, deduplicated and ordered by Z then X.
//
// La marge existe parce que les positions que reçoit ce paquet sont
// approximatives — pourquoi elles le sont relève de l'appelant, qui les produit,
// et non du format. Le coût croît en (2r+1)², d'où un paramètre plutôt qu'une
// marge figée.
func ChunksAround(positions []BlockPos, radius int) []ChunkPos {
	seen := map[ChunkPos]bool{}
	for _, b := range positions {
		for _, p := range ChunkOf(b.X, b.Z).Around(radius) {
			seen[p] = true
		}
	}
	out := make([]ChunkPos, 0, len(seen))
	for p := range seen {
		out = append(out, p)
	}
	// Trié pour que deux exécutions ouvrent les régions dans le même ordre, et
	// qu'un message d'erreur désigne toujours le même chunk.
	sort.Slice(out, func(i, j int) bool {
		if out[i].Z != out[j].Z {
			return out[i].Z < out[j].Z
		}
		return out[i].X < out[j].X
	})
	return out
}
