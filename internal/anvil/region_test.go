package anvil

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func regionDir(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join("..", "..", "testdata", name, "region")
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		t.Skip("extrait testdata/ absent : voir testdata/README.md")
	}
	return dir
}

// Le décalage et non la division : celle-ci tronque vers zéro et rangerait tout
// le quadrant négatif dans le chunk 0, ce qui ferait ouvrir la mauvaise région.
func TestChunkOfHandlesNegatives(t *testing.T) {
	cases := []struct {
		x, z     int
		wantX    int
		wantZ    int
		wantFile string
	}{
		{0, 0, 0, 0, "r.0.0.mca"},
		{15, 15, 0, 0, "r.0.0.mca"},
		{16, 16, 1, 1, "r.0.0.mca"},
		{-1, -1, -1, -1, "r.-1.-1.mca"},
		{-15, -15, -1, -1, "r.-1.-1.mca"},
		{-16, -16, -1, -1, "r.-1.-1.mca"},
		{-17, -17, -2, -2, "r.-1.-1.mca"},
		{511, 511, 31, 31, "r.0.0.mca"},
		{512, 512, 32, 32, "r.1.1.mca"},
		{-512, 0, -32, 0, "r.-1.0.mca"},
		{-513, 0, -33, 0, "r.-2.0.mca"},
	}
	for _, c := range cases {
		got := ChunkOf(c.x, c.z)
		if got.X != c.wantX || got.Z != c.wantZ {
			t.Errorf("ChunkOf(%d, %d) = %v, attendu {%d %d}", c.x, c.z, got, c.wantX, c.wantZ)
		}
		if name := got.FileName(); name != c.wantFile {
			t.Errorf("ChunkOf(%d, %d).FileName() = %s, attendu %s", c.x, c.z, name, c.wantFile)
		}
	}
}

// Un emplacement est l'adresse d'un chunk dans sa région : deux chunks distincts
// de la même région n'en partagent jamais, et tout emplacement est dans [0,1024[.
func TestSlotIsUniqueWithinARegion(t *testing.T) {
	// Un coin de région négative, où le modulo de Go rend un négatif.
	for _, base := range []ChunkPos{{X: 0, Z: 0}, {X: -32, Z: -32}, {X: -32, Z: 64}} {
		seen := map[int]ChunkPos{}
		for dz := 0; dz < chunksPerRegion; dz++ {
			for dx := 0; dx < chunksPerRegion; dx++ {
				p := ChunkPos{X: base.X + dx, Z: base.Z + dz}
				s := p.slot()
				if s < 0 || s >= slotCount {
					t.Fatalf("%v : emplacement %d hors de [0,%d[", p, s, slotCount)
				}
				if other, dup := seen[s]; dup {
					t.Fatalf("emplacement %d partagé par %v et %v", s, other, p)
				}
				seen[s] = p
				if got := p.FileName(); got != base.FileName() {
					t.Fatalf("%v : fichier %s, attendu %s", p, got, base.FileName())
				}
			}
		}
		if len(seen) != slotCount {
			t.Errorf("région %v : %d emplacements, attendu %d", base, len(seen), slotCount)
		}
	}
}

// Les volumes de l'extrait sont figés : ils font de ce test le garde-fou d'une
// régression de la table d'en-tête, qu'une lecture décalée de quelques octets
// rendrait muette autrement.
func TestPresentChunksCountsElderland(t *testing.T) {
	dir := regionDir(t, "elderland")
	cases := []struct {
		file   string
		rx, rz int
		want   int
	}{
		{"r.-1.0.mca", -1, 0, 9},
		{"r.0.0.mca", 0, 0, 118},
		{"r.0.2.mca", 0, 2, 35},
	}
	total := 0
	for _, c := range cases {
		r, err := OpenRegion(filepath.Join(dir, c.file), c.rx, c.rz)
		if err != nil {
			t.Fatalf("OpenRegion(%s) : %v", c.file, err)
		}
		chunks := r.PresentChunks()
		if len(chunks) != c.want {
			t.Errorf("%s : %d chunks, attendu %d", c.file, len(chunks), c.want)
		}
		// Un chunk listé comme présent doit se décoder, et appartenir à la
		// région qui l'a listé : c'est ce qui lie PresentChunks à Chunk.
		for _, p := range chunks {
			if name := p.FileName(); name != c.file {
				t.Fatalf("%s a listé %v, qui est dans %s", c.file, p, name)
			}
			if !r.Present(p) {
				t.Errorf("%s : %v listé mais Present le nie", c.file, p)
			}
			if _, err := r.Chunk(p); err != nil {
				t.Errorf("%s : chunk %v listé mais illisible : %v", c.file, p, err)
			}
		}
		total += len(chunks)
		if err := r.Close(); err != nil {
			t.Errorf("Close(%s) : %v", c.file, err)
		}
	}
	if total != 162 {
		t.Errorf("%d chunks sur l'extrait, attendu 162", total)
	}
}

// Une région est un pavé de 1 024 emplacements dont seuls les visités sont
// remplis : un emplacement vide est un cas normal, pas une panne de lecture.
func TestChunkAbsentOnEmptySlot(t *testing.T) {
	dir := regionDir(t, "elderland")
	r, err := OpenRegion(filepath.Join(dir, "r.-1.0.mca"), -1, 0)
	if err != nil {
		t.Fatalf("OpenRegion : %v", err)
	}
	defer func() { _ = r.Close() }()

	present := map[ChunkPos]bool{}
	for _, p := range r.PresentChunks() {
		present[p] = true
	}
	empty := 0
	for dz := 0; dz < chunksPerRegion && empty == 0; dz++ {
		for dx := 0; dx < chunksPerRegion; dx++ {
			p := ChunkPos{X: -chunksPerRegion + dx, Z: dz}
			if present[p] {
				continue
			}
			if r.Present(p) {
				t.Fatalf("%v absent de PresentChunks mais Present l'affirme", p)
			}
			if _, err := r.Chunk(p); !errors.Is(err, ErrChunkAbsent) {
				t.Fatalf("Chunk(%v) : erreur %v, attendu ErrChunkAbsent", p, err)
			}
			empty++
			break
		}
	}
	if empty == 0 {
		t.Fatal("aucun emplacement vide trouvé : le test ne vérifie rien")
	}
}

// Une longueur aberrante vient d'un fichier corrompu et doit s'arrêter là :
// sans garde, elle devient un make() de la taille annoncée.
func TestChunkRejectsAbsurdLength(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "r.0.0.mca")

	// Un seul chunk déclaré, en secteur 2, dont l'en-tête annonce 4 Gio.
	buf := make([]byte, 3*sectorSize)
	binary.BigEndian.PutUint32(buf[0:], 2<<8|1)
	binary.BigEndian.PutUint32(buf[headerBytes:], 0xffffffff)
	buf[headerBytes+4] = 2
	if err := os.WriteFile(path, buf, 0o600); err != nil {
		t.Fatalf("écriture : %v", err)
	}

	r, err := OpenRegion(path, 0, 0)
	if err != nil {
		t.Fatalf("OpenRegion : %v", err)
	}
	defer func() { _ = r.Close() }()

	_, err = r.Chunk(ChunkPos{X: 0, Z: 0})
	if err == nil {
		t.Fatal("aucune erreur sur une longueur de 4 Gio")
	}
	if errors.Is(err, ErrChunkAbsent) {
		t.Errorf("erreur ErrChunkAbsent sur un chunk déclaré présent : %v", err)
	}
}

// Une longueur nulle ne laisserait aucun octet de corps : elle est rejetée au
// même titre qu'une longueur démesurée.
func TestChunkRejectsZeroLength(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "r.0.0.mca")
	buf := make([]byte, 3*sectorSize)
	binary.BigEndian.PutUint32(buf[0:], 2<<8|1)
	if err := os.WriteFile(path, buf, 0o600); err != nil {
		t.Fatalf("écriture : %v", err)
	}
	r, err := OpenRegion(path, 0, 0)
	if err != nil {
		t.Fatalf("OpenRegion : %v", err)
	}
	defer func() { _ = r.Close() }()
	if _, err := r.Chunk(ChunkPos{X: 0, Z: 0}); err == nil {
		t.Fatal("aucune erreur sur une longueur nulle")
	}
}

// Un fichier plus court que son en-tête n'est pas une région : s'arrêter à
// l'ouverture évite de lire une table d'index faite de zéros.
func TestOpenRegionRejectsTruncatedHeader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.0.0.mca")
	if err := os.WriteFile(path, make([]byte, sectorSize), 0o600); err != nil {
		t.Fatalf("écriture : %v", err)
	}
	if _, err := OpenRegion(path, 0, 0); err == nil {
		t.Fatal("aucune erreur sur un en-tête tronqué")
	}
}

// Une longueur de 4 Gio dépasse de loin ce que la table peut adresser : 255
// secteurs, soit un peu plus d'un méga-octet. Le test vise la borne elle-même
// plutôt que l'échec d'allocation qui suivrait, lequel dépend de la mémoire
// disponible et non du code.
func TestChunkRejectsLengthBeyondSectorCount(t *testing.T) {
	// Un octet de plus que ce que 255 secteurs peuvent contenir.
	for _, declared := range []uint32{maxChunkBytes + 1, 1 << 24, 0xffffffff} {
		dir := t.TempDir()
		path := filepath.Join(dir, "r.0.0.mca")
		buf := make([]byte, 3*sectorSize)
		binary.BigEndian.PutUint32(buf[0:], 2<<8|1)
		binary.BigEndian.PutUint32(buf[headerBytes:], declared)
		buf[headerBytes+4] = 2
		if err := os.WriteFile(path, buf, 0o600); err != nil {
			t.Fatalf("écriture : %v", err)
		}
		r, err := OpenRegion(path, 0, 0)
		if err != nil {
			t.Fatalf("OpenRegion : %v", err)
		}
		_, err = r.Chunk(ChunkPos{X: 0, Z: 0})
		if err == nil {
			t.Errorf("longueur %d : aucune erreur", declared)
		} else if !strings.Contains(err.Error(), "longueur annoncée") {
			t.Errorf("longueur %d : erreur %v, attendu un rejet de la longueur", declared, err)
		}
		if err := r.Close(); err != nil {
			t.Errorf("Close : %v", err)
		}
	}
}

// Les chunks commencent au secteur 2, les deux premiers étant l'en-tête : un
// emplacement qui annonce un compte de secteurs mais un offset dans l'en-tête ne
// décrit aucun chunk, et le lire renverrait la table d'index elle-même.
func TestPresentRejectsOffsetInsideHeader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.0.0.mca")
	buf := make([]byte, 3*sectorSize)
	// Emplacement 0 : offset 0, un secteur. Emplacement 1 : offset 1, un secteur.
	binary.BigEndian.PutUint32(buf[0:], 0<<8|1)
	binary.BigEndian.PutUint32(buf[4:], 1<<8|1)
	// Emplacement 2 : un chunk valide, pour que le test distingue le rejet d'un
	// fichier globalement illisible.
	binary.BigEndian.PutUint32(buf[8:], 2<<8|1)
	binary.BigEndian.PutUint32(buf[headerBytes:], 2)
	buf[headerBytes+4] = 3
	buf[headerBytes+5] = 0x00 // TAG_End : un NBT nu, vide mais valide
	if err := os.WriteFile(path, buf, 0o600); err != nil {
		t.Fatalf("écriture : %v", err)
	}
	r, err := OpenRegion(path, 0, 0)
	if err != nil {
		t.Fatalf("OpenRegion : %v", err)
	}
	defer func() { _ = r.Close() }()

	for _, p := range []ChunkPos{{X: 0, Z: 0}, {X: 1, Z: 0}} {
		if r.Present(p) {
			t.Errorf("%v : offset dans l'en-tête, pourtant déclaré présent", p)
		}
		if _, err := r.Chunk(p); !errors.Is(err, ErrChunkAbsent) {
			t.Errorf("Chunk(%v) : erreur %v, attendu ErrChunkAbsent", p, err)
		}
	}
	if got := r.PresentChunks(); len(got) != 1 || got[0] != (ChunkPos{X: 2, Z: 0}) {
		t.Errorf("PresentChunks() = %v, attendu le seul chunk du secteur 2", got)
	}
}

// Un emplacement qui annonce un offset mais aucun secteur est incohérent : le
// retenir ferait lire un chunk de longueur nulle.
func TestPresentRejectsZeroSectorCount(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.0.0.mca")
	buf := make([]byte, 3*sectorSize)
	// Offset 2, mais zéro secteur.
	const noSectors = 2 << 8
	binary.BigEndian.PutUint32(buf[0:], noSectors)
	if err := os.WriteFile(path, buf, 0o600); err != nil {
		t.Fatalf("écriture : %v", err)
	}
	r, err := OpenRegion(path, 0, 0)
	if err != nil {
		t.Fatalf("OpenRegion : %v", err)
	}
	defer func() { _ = r.Close() }()

	p := ChunkPos{X: 0, Z: 0}
	if r.Present(p) {
		t.Error("un emplacement à zéro secteur est déclaré présent")
	}
	if _, err := r.Chunk(p); !errors.Is(err, ErrChunkAbsent) {
		t.Errorf("Chunk : erreur %v, attendu ErrChunkAbsent", err)
	}
	if got := r.PresentChunks(); len(got) != 0 {
		t.Errorf("PresentChunks() = %v, attendu vide", got)
	}
}

// PresentChunks rend les chunks triés par Z puis X : l'ordre vient du parcours
// des emplacements et non d'un tri, et rien ne le dirait s'il se perdait.
func TestPresentChunksIsSorted(t *testing.T) {
	dir := regionDir(t, "elderland")
	r, err := OpenRegion(filepath.Join(dir, "r.0.0.mca"), 0, 0)
	if err != nil {
		t.Fatalf("OpenRegion : %v", err)
	}
	defer func() { _ = r.Close() }()

	got := r.PresentChunks()
	if len(got) < 2 {
		t.Fatalf("%d chunks : trop peu pour éprouver l'ordre", len(got))
	}
	for i := 1; i < len(got); i++ {
		a, b := got[i-1], got[i]
		if a.Z > b.Z || (a.Z == b.Z && a.X >= b.X) {
			t.Fatalf("ordre rompu entre %v et %v", a, b)
		}
	}
}

func TestOpenRegionFailsWithoutFile(t *testing.T) {
	_, err := OpenRegion(filepath.Join(t.TempDir(), "r.0.0.mca"), 0, 0)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("erreur %v, attendu fs.ErrNotExist", err)
	}
}

// Un emplacement se calcule modulo 32 : la position d'une autre région tombe sur
// un emplacement valide de celle-ci, et serait lue dans le mauvais fichier. Le
// cas n'est pas théorique — les 118 chunks de la région 1,0 se déclaraient
// présents dans r.0.0.mca.
func TestRegionRefusesForeignPositions(t *testing.T) {
	dir := regionDir(t, "elderland")
	r, err := OpenRegion(filepath.Join(dir, "r.0.0.mca"), 0, 0)
	if err != nil {
		t.Fatalf("OpenRegion : %v", err)
	}
	defer func() { _ = r.Close() }()

	claimed := 0
	for _, base := range []ChunkPos{{X: chunksPerRegion, Z: 0}, {X: -chunksPerRegion, Z: 0}, {X: 0, Z: chunksPerRegion}} {
		for dz := 0; dz < chunksPerRegion; dz++ {
			for dx := 0; dx < chunksPerRegion; dx++ {
				p := ChunkPos{X: base.X + dx, Z: base.Z + dz}
				if r.Holds(p) {
					t.Fatalf("%v appartient à %s, pourtant Holds l'affirme", p, p.FileName())
				}
				if r.Present(p) {
					claimed++
				}
				if _, err := r.Chunk(p); err == nil {
					t.Fatalf("Chunk(%v) a décodé un chunk depuis %s", p, "r.0.0.mca")
				} else if errors.Is(err, ErrChunkAbsent) {
					// Une position hors région n'est pas une zone jamais visitée :
					// les confondre ferait passer un mauvais fichier pour un trou.
					t.Errorf("Chunk(%v) : ErrChunkAbsent, attendu un refus de couverture", p)
				}
			}
		}
	}
	if claimed != 0 {
		t.Errorf("%d chunks d'autres régions déclarés présents", claimed)
	}

	// Le témoin : la région répond toujours pour ce qu'elle couvre réellement.
	own := r.PresentChunks()
	if len(own) == 0 {
		t.Fatal("plus aucun chunk propre : la vérification est trop stricte")
	}
	for _, p := range own {
		if !r.Holds(p) {
			t.Fatalf("%v listé par sa propre région, pourtant Holds le nie", p)
		}
	}
}

// Minecraft laisse des fichiers de région vides. Les lire comme une panne
// arrêterait tout un parcours, alors que pour l'appelant c'est la même chose
// qu'une région jamais écrite.
func TestEmptyRegionFileReadsAsAbsent(t *testing.T) {
	for _, size := range []int{0, 1, sectorSize, headerBytes - 1} {
		dir := t.TempDir()
		path := filepath.Join(dir, "r.0.0.mca")
		if err := os.WriteFile(path, make([]byte, size), 0o600); err != nil {
			t.Fatalf("écriture : %v", err)
		}

		if _, err := OpenRegion(path, 0, 0); !errors.Is(err, ErrChunkAbsent) {
			t.Errorf("OpenRegion sur %d octets : erreur %v, attendu ErrChunkAbsent", size, err)
		}

		// Et par World, qui est le chemin réel : un fichier vide ne doit pas
		// interrompre le parcours des autres chunks.
		w := OpenWorld(dir)
		if _, err := w.Chunk(ChunkPos{X: 0, Z: 0}); !errors.Is(err, ErrChunkAbsent) {
			t.Errorf("World.Chunk sur %d octets : erreur %v, attendu ErrChunkAbsent", size, err)
		}
		if err := w.Close(); err != nil {
			t.Errorf("Close : %v", err)
		}
	}
}

// Au-delà d'un Mio, Minecraft sort le chunk de la région et le range dans un
// fichier .mcc. Le corps ne contient alors rien : sans refus explicite, l'erreur
// est celle d'un NBT tronqué, qu'on prendrait pour une corruption.
func TestChunkRejectsExternalStorage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.0.0.mca")
	buf := make([]byte, 3*sectorSize)
	binary.BigEndian.PutUint32(buf[0:], 2<<8|1)
	binary.BigEndian.PutUint32(buf[headerBytes:], 1)
	buf[headerBytes+4] = 2 | 0x80
	if err := os.WriteFile(path, buf, 0o600); err != nil {
		t.Fatalf("écriture : %v", err)
	}
	r, err := OpenRegion(path, 0, 0)
	if err != nil {
		t.Fatalf("OpenRegion : %v", err)
	}
	defer func() { _ = r.Close() }()

	_, err = r.Chunk(ChunkPos{X: 0, Z: 0})
	if err == nil {
		t.Fatal("aucune erreur sur un chunk stocké hors région")
	}
	if !strings.Contains(err.Error(), "hors région") {
		t.Errorf("erreur %v, attendu une mention du stockage externe", err)
	}
}

// R-07 : l'outil ne modifie jamais la map. Les fichiers de région sont ouverts
// en lecture, et l'empreinte le prouve plutôt que de s'en remettre au mode.
func TestReadNeverModifiesTheSave(t *testing.T) {
	dir := regionDir(t, "elderland")
	before := fingerprint(t, dir)
	if len(before) == 0 {
		t.Fatal("aucun fichier empreinté : le test ne vérifie rien")
	}

	w := OpenWorld(dir)
	read := 0
	for _, p := range ChunkOf(0, 0).neighbours(2) {
		if _, err := w.Chunk(p); err == nil {
			read++
		}
	}
	for _, c := range []struct {
		file   string
		rx, rz int
	}{{"r.-1.0.mca", -1, 0}, {"r.0.0.mca", 0, 0}, {"r.0.2.mca", 0, 2}} {
		r, err := OpenRegion(filepath.Join(dir, c.file), c.rx, c.rz)
		if err != nil {
			t.Fatalf("OpenRegion(%s) : %v", c.file, err)
		}
		for _, p := range r.PresentChunks() {
			if _, err := r.Chunk(p); err != nil {
				t.Fatalf("chunk %v : %v", p, err)
			}
			read++
		}
		if err := r.Close(); err != nil {
			t.Errorf("Close : %v", err)
		}
	}
	if err := w.Close(); err != nil {
		t.Errorf("Close(World) : %v", err)
	}
	if read == 0 {
		t.Fatal("aucun chunk lu : le test ne vérifie rien")
	}

	after := fingerprint(t, dir)
	for path, sum := range before {
		if after[path] != sum {
			t.Errorf("FICHIER MODIFIÉ : %s", path)
		}
	}
	if len(after) != len(before) {
		t.Errorf("%d fichiers après lecture, %d avant", len(after), len(before))
	}
}

// neighbours gives p and the chunks within radius of it.
func (p ChunkPos) neighbours(radius int) []ChunkPos {
	return ChunksAround([]BlockPos{{X: p.X * 16, Z: p.Z * 16}}, radius)
}

func fingerprint(t *testing.T, root string) map[string]string {
	t.Helper()
	sums := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		sums[filepath.ToSlash(rel)] = hex.EncodeToString(h.Sum(nil))
		return nil
	})
	if err != nil {
		t.Fatalf("empreinte : %v", err)
	}
	return sums
}
