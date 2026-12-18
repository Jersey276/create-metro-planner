package anvil

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/Jersey276/create-metro-planner/internal/nbt"
)

const (
	chunksPerRegion = 32

	// L'en-tête fait deux tables de 4 Kio : les emplacements puis les
	// horodatages. Les chunks suivent, alignés sur des secteurs de 4 Kio.
	sectorSize  = 4096
	headerBytes = 2 * sectorSize
	slotCount   = chunksPerRegion * chunksPerRegion

	// En-tête d'un chunk : 4 octets de longueur puis 1 octet de schéma.
	chunkHeaderBytes = 5

	// Une taille de chunk au-delà de cette borne ne peut venir que d'un fichier
	// corrompu : un chunk tient en quelques dizaines de Kio compressés, et la
	// table n'autorise de toute façon que 255 secteurs.
	maxChunkBytes = 255 * sectorSize
)

// ErrChunkAbsent is returned when a region file holds no chunk at a position.
//
// Ce n'est pas une anomalie : une région est un pavé de 1 024 emplacements dont
// seuls ceux visités par un joueur sont remplis.
var ErrChunkAbsent = errors.New("chunk absent de la région")

// ChunkPos is a chunk position, in chunk units and absolute to the world.
type ChunkPos struct {
	X, Z int
}

// ChunkOf gives the chunk a block position falls in.
//
// Le décalage arithmétique et non une division : celle-ci tronque vers zéro, ce
// qui rangerait les blocs de -15 à -1 dans le chunk 0 au lieu du chunk -1.
func ChunkOf(blockX, blockZ int) ChunkPos {
	return ChunkPos{X: blockX >> 4, Z: blockZ >> 4}
}

// Around gives p and every chunk within radius of it, ordered by Z then X.
func (p ChunkPos) Around(radius int) []ChunkPos {
	side := 2*radius + 1
	out := make([]ChunkPos, 0, side*side)
	for dz := -radius; dz <= radius; dz++ {
		for dx := -radius; dx <= radius; dx++ {
			out = append(out, ChunkPos{X: p.X + dx, Z: p.Z + dz})
		}
	}
	return out
}

// RegionPos identifies a region file, in region units.
//
// Un type nommé et non une paire d'entiers : c'est la clé des fichiers ouverts,
// et deux ints anonymes se confondraient avec une position de chunk.
type RegionPos struct {
	X, Z int
}

// Region gives the region file a chunk belongs to.
func (p ChunkPos) Region() RegionPos {
	return RegionPos{X: p.X >> 5, Z: p.Z >> 5}
}

// FileName is the name Minecraft gives that region file.
func (p ChunkPos) FileName() string {
	return p.Region().FileName()
}

// FileName is the name Minecraft gives the region file.
func (r RegionPos) FileName() string {
	return fmt.Sprintf("r.%d.%d.mca", r.X, r.Z)
}

// slot is the index of a chunk in its region's header table.
func (p ChunkPos) slot() int {
	// Le modulo d'un négatif reste négatif en Go, d'où le repli sur 32.
	cx := p.X % chunksPerRegion
	if cx < 0 {
		cx += chunksPerRegion
	}
	cz := p.Z % chunksPerRegion
	if cz < 0 {
		cz += chunksPerRegion
	}
	return cz*chunksPerRegion + cx
}

// Region is one region file, open for reading.
type Region struct {
	// Le nom du fichier, et non son chemin : il ne sert qu'aux messages d'erreur,
	// où le chemin complet noierait la seule information utile.
	name   string
	file   *os.File
	header []byte
	// base est la position absolue du premier chunk de la région. Elle vient du
	// NOM du fichier, seul endroit où Minecraft inscrit de quelle région il
	// s'agit : l'en-tête ne le dit pas, et un chunk ne porte ses coordonnées que
	// dans son propre NBT, qu'il faudrait décompresser pour les lire.
	base ChunkPos
}

// OpenRegion opens the region file at path, which must be the one holding at.
//
// Seul l'en-tête est lu, soit 8 Kio : savoir quels chunks existent ne demande
// pas de les décompresser.
func OpenRegion(path string, at RegionPos) (*Region, error) {
	name := filepath.Base(path)
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("ouverture de %s : %w", name, err)
	}
	hdr := make([]byte, headerBytes)
	if _, err := io.ReadFull(f, hdr); err != nil {
		_ = f.Close()
		// Un fichier plus court que son en-tête ne contient aucun chunk
		// lisible — Minecraft en laisse de vides. Pour l'appelant, c'est la même
		// chose qu'une région jamais écrite, et non une panne de lecture.
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return nil, fmt.Errorf("en-tête de %s tronqué : %w", name, ErrChunkAbsent)
		}
		return nil, fmt.Errorf("en-tête de %s : %w", name, err)
	}
	return &Region{
		name:   name,
		file:   f,
		header: hdr,
		base:   ChunkPos{X: at.X * chunksPerRegion, Z: at.Z * chunksPerRegion},
	}, nil
}

// Close releases the region file.
func (r *Region) Close() error { return r.file.Close() }

// Holds reports whether p falls inside this region at all.
//
// Un emplacement se calcule modulo 32, donc une position d'une AUTRE région tombe
// sur un emplacement valide de celle-ci : sans cette vérification, un chunk voisin
// serait lu dans le mauvais fichier et rendu comme s'il était le bon.
func (r *Region) Holds(p ChunkPos) bool {
	return p.X >= r.base.X && p.X < r.base.X+chunksPerRegion &&
		p.Z >= r.base.Z && p.Z < r.base.Z+chunksPerRegion
}

// Present reports whether the region holds a chunk at p.
func (r *Region) Present(p ChunkPos) bool {
	// Un emplacement vide est quatre octets nuls. Un offset seul ne suffit pas
	// comme critère : les chunks commencent au secteur 2, jamais au 0, donc un
	// offset nul assorti d'un compte ne décrit aucun chunk atteignable.
	offset, count, ok := r.locate(p)
	return ok && offset >= headerBytes/sectorSize && count != 0
}

// PresentChunks lists the chunks the region holds, ordered by Z then X.
//
// Les coordonnées de la table sont relatives à la région : elles sont ramenées
// en absolu pour désigner le même chunk que ChunkOf. Le parcours des
// emplacements les rend déjà triées, un emplacement valant z×32+x.
func (r *Region) PresentChunks() []ChunkPos {
	var out []ChunkPos
	for slot := 0; slot < slotCount; slot++ {
		p := ChunkPos{
			X: r.base.X + slot%chunksPerRegion,
			Z: r.base.Z + slot/chunksPerRegion,
		}
		if r.Present(p) {
			out = append(out, p)
		}
	}
	return out
}

// Chunk decodes the chunk at p.
func (r *Region) Chunk(p ChunkPos) (nbt.Compound, error) {
	offset, count, ok := r.locate(p)
	// Une position hors région n'est pas un chunk absent mais une erreur
	// d'appelant : les confondre ferait passer un fichier mal choisi pour une
	// zone jamais visitée.
	if !ok {
		return nil, fmt.Errorf("%s ne couvre pas le chunk %v", r.name, p)
	}
	if offset < headerBytes/sectorSize || count == 0 {
		return nil, fmt.Errorf("%s %v : %w", r.name, p, ErrChunkAbsent)
	}

	head := make([]byte, chunkHeaderBytes)
	at := int64(offset) * sectorSize
	if _, err := r.file.ReadAt(head, at); err != nil {
		return nil, fmt.Errorf("en-tête du chunk %v : %w", p, err)
	}

	// La longueur annoncée compte l'octet de schéma, d'où le retrait.
	declared := int(binary.BigEndian.Uint32(head))
	if declared < 1 || declared > maxChunkBytes {
		return nil, fmt.Errorf("chunk %v : longueur annoncée de %d octets", p, declared)
	}
	body := make([]byte, declared-1)
	if _, err := r.file.ReadAt(body, at+chunkHeaderBytes); err != nil {
		return nil, fmt.Errorf("corps du chunk %v : %w", p, err)
	}

	// Le bit de poids fort du schéma marque un chunk stocké à part, dans un
	// fichier .mcc voisin : au-delà d'un Mio, Minecraft sort le chunk de la
	// région. Le corps ne contient alors rien à décoder, d'où un refus explicite
	// plutôt qu'une erreur de NBT tronqué qui ferait croire à une corruption.
	if head[4]&0x80 != 0 {
		return nil, fmt.Errorf("chunk %v stocké hors région (.mcc), non pris en charge", p)
	}

	// Le schéma est ignoré au profit de l'en-tête réel du flux : nbt.Read
	// reconnaît gzip, zlib et le NBT nu, et un schéma qui mentirait sur son
	// contenu ferait échouer la lecture pour rien.
	root, err := nbt.Read(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("chunk %v : %w", p, err)
	}
	return root, nil
}

// locate reads a chunk's sector offset and count from the header table.
//
// ok est faux pour une position hors de cette région. Le contrôle est ici et non
// chez les appelants parce que c'est `slot` qui est permissif : il replie toute
// position modulo 32, donc une position d'une AUTRE région désigne un emplacement
// valide de celle-ci. Tout futur lecteur de la table — horodatages, carte des
// secteurs — passe par ici et hérite de la vérification.
func (r *Region) locate(p ChunkPos) (offset uint32, count byte, ok bool) {
	if !r.Holds(p) {
		return 0, 0, false
	}
	e := binary.BigEndian.Uint32(r.header[p.slot()*4:])
	return e >> 8, byte(e & 0xff), true
}
