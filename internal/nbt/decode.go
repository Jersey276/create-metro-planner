package nbt

import (
	"bufio"
	"compress/gzip"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
)

// Limites de garde. Un fichier corrompu ou forgé annonce parfois une longueur
// absurde ; sans borne, l'allocation qui suit épuise la mémoire avant la
// moindre vérification.
//
// La borne porte sur les octets alloués et non sur le nombre d'éléments : un
// élément de liste pèse 16 octets (une interface) là où un TAG_Byte_Array en
// pèse 1. Un plafond en éléments laisserait 12 octets d'entrée réserver 1 Gio.
const (
	maxAllocBytes = 1 << 26 // 64 Mio par tableau ou liste
	maxDepth      = 512     // imbrication : le réel ne dépasse pas 10

	// Taille d'une interface vide sur amd64 et arm64. Une cible 32 bits la
	// surestime, ce qui durcit la garde sans jamais la relâcher.
	elemBytesAny = 16
)

// ErrDepthExceeded is returned when nesting goes beyond maxDepth.
//
// Un NBT bien formé n'imbrique qu'une dizaine de niveaux : au-delà, le fichier
// est forgé pour faire exploser la pile.
var ErrDepthExceeded = errors.New("nbt: imbrication trop profonde")

// ReadDatFile decodes a Minecraft .dat file and unwraps its "data" envelope.
//
// Les `.dat` enveloppent leur contenu : la racine ne porte que `DataVersion` et
// un compound `data`. Déplier ici évite le piège de l'oubli, qui ne produit pas
// une erreur mais un « champ absent » trompeur sur une donnée présente.
// L'absence d'enveloppe est signalée plutôt que tolérée en silence.
//
// Pour un fichier sans enveloppe, voir ReadNBTFile.
func ReadDatFile(path string) (Compound, error) {
	root, err := readFile(path)
	if err != nil {
		return nil, err
	}
	data, err := GetCompound(root, "data")
	if err != nil {
		return nil, fmt.Errorf("nbt: %s : enveloppe .dat absente : %w", path, err)
	}
	return data, nil
}

// ReadNBTFile decodes an NBT file whose root holds the content directly.
//
// C'est le cas des fichiers de Navigator (`.nbt`), dont la racine porte
// directement `TrainLines`, `StationTags` et le reste.
func ReadNBTFile(path string) (Compound, error) {
	return readFile(path)
}

// readFile opens a file, decodes it and closes it.
func readFile(path string) (Compound, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("nbt: ouverture de %s : %w", path, err)
	}
	defer func() { _ = f.Close() }()

	root, err := Read(f)
	if err != nil {
		return nil, fmt.Errorf("nbt: %s : %w", path, err)
	}
	return root, nil
}

// Read decodes NBT from r, transparently handling gzip and zlib compression.
//
// Les trois formes existent et se reconnaissent à leur en-tête plutôt que de
// s'imposer : gzip pour les fichiers de data/, zlib pour les chunks de region/,
// nu pour ce que produisent certains outils.
func Read(r io.Reader) (Compound, error) {
	src := bufio.NewReader(r)

	// Peek ne consomme rien, donc le flux reste utilisable tel quel s'il n'est
	// pas compressé.
	magic, err := src.Peek(2)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("lecture de l'en-tête : %w", err)
	}

	var zr io.ReadCloser
	switch {
	case isGzip(magic):
		zr, err = gzip.NewReader(src)
		if err != nil {
			return nil, fmt.Errorf("flux gzip invalide : %w", err)
		}
	case isZlib(magic):
		zr, err = zlib.NewReader(src)
		if err != nil {
			return nil, fmt.Errorf("flux zlib invalide : %w", err)
		}
	}
	if zr != nil {
		defer func() { _ = zr.Close() }()
		// Ni gzip.Reader ni zlib.Reader ne sont tamponnés, et le décodeur lit
		// par 2 à 8 octets.
		src = bufio.NewReader(zr)
	}

	d := &decoder{r: src}
	root, err := d.readRoot()
	if err != nil {
		return nil, err
	}
	if err := finish(src, zr); err != nil {
		return nil, err
	}
	return root, nil
}

// finish checks that the root tag ended the stream, and validates the gzip
// trailer when there is one.
//
// Le décodeur s'arrête au TAG_End de la racine, sans atteindre la fin du flux.
// Or gzip ne compare son CRC qu'à EOF : sans cette lecture, une sauvegarde
// corrompue se décode en succès et ses voies manquantes passent pour de vraies
// absences.
//
// Les octets en trop sont refusés dans la foulée : sur les cinq fichiers des
// deux maps, la racine finit exactement avec le flux. En lire après elle
// signale un fichier concaténé ou tronqué en son milieu, pas une donnée à
// ignorer.
func finish(src *bufio.Reader, zr io.Closer) error {
	// Un octet suffit à savoir s'il reste quelque chose, et le demander amène
	// gzip jusqu'à son trailer, donc à vérifier son CRC. C'est ce Peek qui
	// détecte les corruptions, et il les rend ici sous « fin du flux » —
	// vérifié par mutation : les cas de corruption passent même si le Close
	// ci-dessous n'est pas vérifié.
	extra, err := src.Peek(1)
	if err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("fin du flux : %w", err)
	}
	if len(extra) > 0 {
		return errors.New("octets en trop après la fin de la racine")
	}

	if zr == nil {
		return nil
	}
	// Ceinture et bretelles : s'appuyer sur l'effet de bord du Peek serait
	// fragile, une version de compress/gzip pouvant différer sa vérification.
	if err := zr.Close(); err != nil {
		return fmt.Errorf("flux compressé corrompu : %w", err)
	}
	return nil
}

// isGzip reports whether b opens a gzip stream.
func isGzip(b []byte) bool {
	return len(b) == 2 && b[0] == 0x1f && b[1] == 0x8b
}

// isZlib reports whether b opens a zlib stream.
//
// Le test porte sur la STRUCTURE de l'en-tête et non sur une valeur relevée :
// le quartet bas du premier octet doit valoir 8 (deflate) et les deux octets
// forment un multiple de 31. Le second octet varie avec le niveau de
// compression (01, 5e, 9c, da), donc le figer serait fragile.
//
// Aucune confusion possible avec du NBT nu, qui commence par 0x0a
// (TAG_Compound) : son quartet bas vaut 10, pas 8.
func isZlib(b []byte) bool {
	return len(b) == 2 && b[0]&0x0f == 8 && (int(b[0])<<8|int(b[1]))%31 == 0
}

type decoder struct {
	r *bufio.Reader

	// Tampon des lectures d'entiers. Un tableau local échapperait sur le tas à
	// chaque appel, `b[:]` passant par l'interface io.Reader. Sûr parce que la
	// valeur est consommée aussitôt et que le décodeur n'est jamais partagé.
	buf [8]byte
}

// readRoot reads the outermost tag, which NBT requires to be a compound.
//
// Le nom du tag racine est lu puis écarté : le format le prévoit, mais aucun
// appelant n'en a l'usage.
func (d *decoder) readRoot() (Compound, error) {
	t, err := d.readTagType()
	if err != nil {
		return nil, fmt.Errorf("type du tag racine : %w", err)
	}
	if t != TagCompound {
		return nil, fmt.Errorf("le tag racine est %s, attendu TAG_Compound", t)
	}
	if _, err := d.readString(); err != nil {
		return nil, fmt.Errorf("nom du tag racine : %w", err)
	}
	return d.readCompound(0)
}

func (d *decoder) readTagType() (TagType, error) {
	b, err := d.r.ReadByte()
	if err != nil {
		return TagEnd, err
	}
	t := TagType(b)
	if t > TagLongArray {
		return TagEnd, fmt.Errorf("type de tag inconnu : %d", b)
	}
	return t, nil
}

// readCompound reads named tags until TAG_End.
//
// La garde de profondeur est portée par readPayload seul, par où passe toute
// descente.
func (d *decoder) readCompound(depth int) (Compound, error) {
	c := make(Compound)
	for {
		t, err := d.readTagType()
		if err != nil {
			return nil, fmt.Errorf("type d'un champ de compound : %w", err)
		}
		if t == TagEnd {
			return c, nil
		}
		name, err := d.readString()
		if err != nil {
			return nil, fmt.Errorf("nom d'un champ de compound : %w", err)
		}
		v, err := d.readPayload(t, depth+1)
		if err != nil {
			// Le chemin du champ désigne la donnée, un décalage d'octets non.
			return nil, fmt.Errorf("champ %q (%s) : %w", name, t, err)
		}
		c[name] = v
	}
}

// readPayload reads the value of a tag whose type is already known.
//
// Les types rendus sont ceux de Go les plus proches du format, sans conversion :
// un TAG_Byte reste un int8 signé, parce que Create y range des drapeaux comme
// des valeurs négatives.
func (d *decoder) readPayload(t TagType, depth int) (any, error) {
	if depth >= maxDepth {
		return nil, ErrDepthExceeded
	}
	switch t {
	case TagEnd:
		return nil, errors.New("TAG_End hors d'un compound")

	case TagByte:
		b, err := d.r.ReadByte()
		return int8(b), err

	case TagShort:
		v, err := d.readUint16()
		return int16(v), err

	case TagInt:
		return d.readInt32()

	case TagLong:
		return d.readInt64()

	case TagFloat:
		v, err := d.readUint32()
		return math.Float32frombits(v), err

	case TagDouble:
		v, err := d.readUint64()
		return math.Float64frombits(v), err

	case TagByteArray:
		n, err := d.readLen("TAG_Byte_Array", 1)
		if err != nil {
			return nil, err
		}
		b := make([]byte, n)
		if _, err := io.ReadFull(d.r, b); err != nil {
			return nil, fmt.Errorf("corps du TAG_Byte_Array : %w", err)
		}
		return b, nil

	case TagString:
		return d.readString()

	case TagList:
		return d.readList(depth)

	case TagCompound:
		return d.readCompound(depth)

	case TagIntArray:
		return readArray(d, t, d.readInt32)

	case TagLongArray:
		return readArray(d, t, d.readInt64)

	default:
		return nil, fmt.Errorf("type de tag non géré : %s", t)
	}
}

// readList reads a TAG_List: a length-prefixed run of unnamed values.
func (d *decoder) readList(depth int) (any, error) {
	et, err := d.readTagType()
	if err != nil {
		return nil, fmt.Errorf("type d'élément de la liste : %w", err)
	}
	n, err := d.readLen("TAG_List", elemBytesAny)
	if err != nil {
		return nil, err
	}

	// Une liste vide porte souvent TAG_End comme type d'élément : c'est
	// conforme, et fréquent dans les sauvegardes de Create.
	if et == TagEnd {
		if n > 0 {
			return nil, fmt.Errorf("liste de %d éléments de type TAG_End", n)
		}
		return []any{}, nil
	}

	items := make([]any, n)
	for i := range items {
		v, err := d.readPayload(et, depth+1)
		if err != nil {
			return nil, fmt.Errorf("élément %d de la liste (%s) : %w", i, et, err)
		}
		items[i] = v
	}
	return items, nil
}

// readArray reads a length-prefixed run of fixed-width integers.
//
// Sert TAG_Int_Array et TAG_Long_Array, qui ne diffèrent que par la largeur.
// La boucle est préférée à binary.Read sur tranche, qui va deux fois plus vite
// mais alloue deux fois plus et perdrait l'index de l'élément fautif.
func readArray[T int32 | int64](d *decoder, t TagType, read func() (T, error)) ([]T, error) {
	// Les deux seules instanciations sont int32 et int64, que t distingue déjà :
	// la déduire ainsi évite d'importer unsafe pour une largeur connue d'avance.
	elemSize := 4
	if t == TagLongArray {
		elemSize = 8
	}
	n, err := d.readLen(t.String(), elemSize)
	if err != nil {
		return nil, err
	}
	v := make([]T, n)
	for i := range v {
		if v[i], err = read(); err != nil {
			return nil, fmt.Errorf("élément %d du %s : %w", i, t, err)
		}
	}
	return v, nil
}

// readLen reads a 32-bit length and checks it against the guard limits.
//
// Le format autorise une longueur négative ; la refuser évite une conversion en
// int qui donnerait une allocation géante ou une panique. elemSize borne
// l'allocation réellement demandée plutôt qu'un simple décompte.
func (d *decoder) readLen(what string, elemSize int) (int, error) {
	u, err := d.readUint32()
	if err != nil {
		return 0, fmt.Errorf("longueur du %s : %w", what, err)
	}
	n := int32(u)
	if n < 0 {
		return 0, fmt.Errorf("longueur négative du %s : %d", what, n)
	}
	if int64(n)*int64(elemSize) > maxAllocBytes {
		return 0, fmt.Errorf("%s hors limite : %d éléments de %d octets dépassent %d Mio",
			what, n, elemSize, maxAllocBytes>>20)
	}
	return int(n), nil
}

// readString reads a length-prefixed UTF-8 string.
//
// NBT emploie du « Modified UTF-8 », qui ne diffère de l'UTF-8 que sur le zéro
// codé et les caractères hors plan de base. Aucun n'a été rencontré en F1 ; les
// octets sont donc rendus tels quels plutôt que transcodés à tort.
//
// Aucune garde de longueur ici : le préfixe est un uint16, donc 64 Kio au plus,
// que le format lui-même borne. Une garde explicite ne pourrait jamais se
// déclencher.
func (d *decoder) readString() (string, error) {
	n, err := d.readUint16()
	if err != nil {
		return "", fmt.Errorf("longueur de la chaîne : %w", err)
	}
	if n == 0 {
		return "", nil
	}
	// Chemin rapide : quand la chaîne est déjà entière dans le tampon — le cas
	// général, les noms de champs NBT faisant quelques octets —, la convertir
	// depuis le tampon évite le make, soit une allocation sur deux. Une grosse
	// sauvegarde contient des millions de chaînes, d'où le détour.
	if b, err := d.r.Peek(int(n)); err == nil {
		s := string(b)
		if _, err := d.r.Discard(int(n)); err != nil {
			return "", fmt.Errorf("corps de la chaîne : %w", err)
		}
		return s, nil
	}
	// Repli : chaîne à cheval sur deux remplissages, plus longue que le tampon,
	// ou flux tronqué — ReadFull tranche entre les trois.
	b := make([]byte, n)
	if _, err := io.ReadFull(d.r, b); err != nil {
		return "", fmt.Errorf("corps de la chaîne : %w", err)
	}
	return string(b), nil
}

// Lectures signées, la forme sous laquelle NBT range ses entiers.

func (d *decoder) readInt32() (int32, error) {
	v, err := d.readUint32()
	return int32(v), err
}

func (d *decoder) readInt64() (int64, error) {
	v, err := d.readUint64()
	return int64(v), err
}

// NBT est gros-boutiste partout, sans exception.

func (d *decoder) readUint16() (uint16, error) {
	b := d.buf[:2]
	if _, err := io.ReadFull(d.r, b); err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint16(b), nil
}

func (d *decoder) readUint32() (uint32, error) {
	b := d.buf[:4]
	if _, err := io.ReadFull(d.r, b); err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint32(b), nil
}

func (d *decoder) readUint64() (uint64, error) {
	b := d.buf[:8]
	if _, err := io.ReadFull(d.r, b); err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint64(b), nil
}
