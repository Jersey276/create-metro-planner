package anvil

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Une région absente ou vide est retenue comme telle : un parcours peut demander
// des centaines de chunks d'une même zone jamais visitée, et chacun rouvrirait
// le fichier pour rien.
func TestWorldRemembersMissingRegions(t *testing.T) {
	dir := t.TempDir()
	// Une région vide sur le disque, une autre qui n'existe pas du tout : les
	// deux chemins doivent mémoïser.
	if err := os.WriteFile(filepath.Join(dir, "r.0.0.mca"), nil, 0o600); err != nil {
		t.Fatalf("écriture : %v", err)
	}

	w := OpenWorld(dir)
	defer func() {
		if err := w.Close(); err != nil {
			t.Errorf("Close : %v", err)
		}
	}()

	for _, p := range []ChunkPos{{X: 0, Z: 0}, {X: 100, Z: 100}} {
		for i := range 3 {
			if _, err := w.Chunk(p); !errors.Is(err, ErrChunkAbsent) {
				t.Fatalf("Chunk(%v) appel %d : erreur %v, attendu ErrChunkAbsent", p, i+1, err)
			}
		}
		if key := p.Region(); !w.missing[key] {
			t.Errorf("région %v : elle n'est pas retenue comme absente", key)
		}
	}
	if len(w.regions) != 0 {
		t.Errorf("%d région retenue alors qu'aucune n'est lisible", len(w.regions))
	}
	// Six demandes, deux régions : chacune n'est tentée qu'une fois.
	if w.opened != 2 {
		t.Errorf("%d ouvertures tentées pour 6 demandes sur 2 régions, attendu 2", w.opened)
	}
}

// Les fichiers sont gardés ouverts entre deux chunks d'une même région : rouvrir
// relirait l'en-tête de 8 Kio à chaque gare.
func TestWorldReusesOpenRegions(t *testing.T) {
	dir := regionDir(t, "elderland")
	w := OpenWorld(dir)
	defer func() {
		if err := w.Close(); err != nil {
			t.Errorf("Close : %v", err)
		}
	}()

	r, err := OpenRegion(filepath.Join(dir, "r.0.0.mca"), RegionPos{X: 0, Z: 0})
	if err != nil {
		t.Fatalf("OpenRegion : %v", err)
	}
	chunks := r.PresentChunks()
	if err := r.Close(); err != nil {
		t.Fatalf("Close : %v", err)
	}
	if len(chunks) < 2 {
		t.Fatalf("%d chunks : trop peu pour éprouver la réutilisation", len(chunks))
	}

	for _, p := range chunks {
		if _, err := w.Chunk(p); err != nil {
			t.Fatalf("Chunk(%v) : %v", p, err)
		}
	}
	if w.opened != 1 {
		t.Errorf("%d ouvertures pour %d chunks d'une même région, attendu 1",
			w.opened, len(chunks))
	}
}

// ChunksAround est ce que l'appelant utilise réellement : il dédoublonne les
// marges qui se recouvrent, sans quoi deux gares voisines feraient ouvrir deux
// fois les mêmes chunks.
func TestChunksAroundDeduplicatesOverlap(t *testing.T) {
	// Deux blocs du même chunk, et un troisième du chunk voisin : au rayon 1,
	// leurs marges se recouvrent largement.
	positions := []BlockPos{
		{X: 0, Y: 70, Z: 0},
		{X: 15, Y: 70, Z: 15},
		{X: 16, Y: 70, Z: 0},
	}

	if got := ChunksAround(positions, 0); len(got) != 2 {
		t.Errorf("rayon 0 : %d chunks, attendu 2 (deux blocs partagent un chunk)", len(got))
	}

	got := ChunksAround(positions, 1)
	// Deux chunks voisins au rayon 1 : 9 + 9 moins les 6 en commun.
	if len(got) != 12 {
		t.Errorf("rayon 1 : %d chunks, attendu 12", len(got))
	}
	seen := map[ChunkPos]bool{}
	for i, p := range got {
		if seen[p] {
			t.Errorf("%v rendu deux fois", p)
		}
		seen[p] = true
		if i > 0 && (got[i-1].Z > p.Z || (got[i-1].Z == p.Z && got[i-1].X >= p.X)) {
			t.Errorf("ordre rompu entre %v et %v", got[i-1], p)
		}
	}
	for _, b := range positions {
		if !seen[ChunkOf(b.X, b.Z)] {
			t.Errorf("le chunk du bloc %v manque", b)
		}
	}

	if got := ChunksAround(nil, 1); len(got) != 0 {
		t.Errorf("aucune position : %d chunks, attendu 0", len(got))
	}
}
