package nbt

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// builder assemble du NBT octet par octet, pour éprouver le décodeur sur des cas
// que les sauvegardes réelles ne contiennent pas : flottants, valeurs limites,
// structures volontairement corrompues.
type builder struct{ b bytes.Buffer }

func (w *builder) u8(v byte)     { w.b.WriteByte(v) }
func (w *builder) tag(t TagType) { w.b.WriteByte(byte(t)) }
func (w *builder) u16(v uint16)  { w.b.Write([]byte{byte(v >> 8), byte(v)}) }
func (w *builder) u32(v uint32) {
	w.b.Write([]byte{byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)})
}
func (w *builder) str(s string)  { w.u16(uint16(len(s))); w.b.WriteString(s) }
func (w *builder) bytes() []byte { return w.b.Bytes() }
func (w *builder) u64(v uint64) {
	w.u32(uint32(v >> 32))
	w.u32(uint32(v))
}

// field writes one named tag inside a compound.
func (w *builder) field(t TagType, name string) {
	w.tag(t)
	w.str(name)
}

// root opens a root compound with the given name.
func (w *builder) root(name string) {
	w.tag(TagCompound)
	w.str(name)
}

func TestReadAllTagTypes(t *testing.T) {
	var w builder
	w.root("Racine")

	w.field(TagByte, "octet")
	w.u8(0xff) // -1 en int8 : vérifie que le signe est conservé

	w.field(TagShort, "court")
	w.u16(0x8000) // -32768

	w.field(TagInt, "entier")
	w.u32(0xffffffff) // -1

	w.field(TagLong, "long")
	w.u64(0x7fffffffffffffff) // max int64

	w.field(TagFloat, "flottant")
	w.u32(math.Float32bits(1.5))

	w.field(TagDouble, "double")
	w.u64(math.Float64bits(-2.25))

	w.field(TagByteArray, "tabOctets")
	w.u32(3)
	w.b.Write([]byte{1, 2, 3})

	w.field(TagString, "chaine")
	w.str("Gare du Nord")

	w.field(TagIntArray, "tabEntiers")
	w.u32(4)
	for _, v := range []uint32{0xb1f78010, 0x7afa4960, 0x9a18e97e, 0x34565532} {
		w.u32(v)
	}

	w.field(TagLongArray, "tabLongs")
	w.u32(2)
	w.u64(1)
	w.u64(0xffffffffffffffff) // -1

	// Liste de compounds : la forme la plus courante dans create_tracks.dat.
	w.field(TagList, "liste")
	w.tag(TagCompound)
	w.u32(2)
	for i := 0; i < 2; i++ {
		w.field(TagInt, "n")
		w.u32(uint32(i))
		w.tag(TagEnd)
	}

	w.field(TagCompound, "imbrique")
	w.field(TagString, "dedans")
	w.str("ok")
	w.tag(TagEnd)

	w.tag(TagEnd) // fin de la racine

	// La racine est nommée "Racine" : Read n'en rend pas le nom, mais doit le
	// franchir exactement, sinon tous les champs qui suivent décalent. Les
	// vérifications ci-dessous le prouvent.
	c, err := Read(bytes.NewReader(w.bytes()))
	if err != nil {
		t.Fatalf("Read : %v", err)
	}

	// Chaque type est vérifié dans le type Go que le décodeur doit produire.
	if v := c["octet"]; v != int8(-1) {
		t.Errorf("octet = %#v (%T), attendu int8(-1)", v, v)
	}
	if v := c["court"]; v != int16(-32768) {
		t.Errorf("court = %#v (%T), attendu int16(-32768)", v, v)
	}
	if v := c["entier"]; v != int32(-1) {
		t.Errorf("entier = %#v (%T), attendu int32(-1)", v, v)
	}
	if v := c["long"]; v != int64(math.MaxInt64) {
		t.Errorf("long = %#v (%T), attendu int64 max", v, v)
	}
	if v := c["flottant"]; v != float32(1.5) {
		t.Errorf("flottant = %#v (%T), attendu float32(1.5)", v, v)
	}
	if v := c["double"]; v != float64(-2.25) {
		t.Errorf("double = %#v (%T), attendu float64(-2.25)", v, v)
	}
	if v, ok := c["tabOctets"].([]byte); !ok || !bytes.Equal(v, []byte{1, 2, 3}) {
		t.Errorf("tabOctets = %#v, attendu []byte{1,2,3}", c["tabOctets"])
	}
	if v := c["chaine"]; v != "Gare du Nord" {
		t.Errorf("chaine = %#v, attendu \"Gare du Nord\"", v)
	}

	// Le tableau d'entiers doit se relire en UUID : c'est son usage réel.
	ia, ok := c["tabEntiers"].([]int32)
	if !ok || len(ia) != 4 {
		t.Fatalf("tabEntiers = %#v, attendu []int32 de 4", c["tabEntiers"])
	}
	if u, err := UUIDFromInts(ia); err != nil || u != "b1f78010-7afa-4960-9a18-e97e34565532" {
		t.Errorf("UUID relu = %q (err %v), attendu b1f78010-…", u, err)
	}

	la, ok := c["tabLongs"].([]int64)
	if !ok || len(la) != 2 || la[0] != 1 || la[1] != -1 {
		t.Errorf("tabLongs = %#v, attendu []int64{1,-1}", c["tabLongs"])
	}

	list, ok := c["liste"].([]any)
	if !ok || len(list) != 2 {
		t.Fatalf("liste = %#v, attendu 2 éléments", c["liste"])
	}
	if first, ok := list[0].(Compound); !ok || first["n"] != int32(0) {
		t.Errorf("liste[0] = %#v, attendu un compound avec n=0", list[0])
	}

	if nested, err := GetString(c, "imbrique", "dedans"); err != nil || nested != "ok" {
		t.Errorf("imbrique/dedans = %q (err %v), attendu \"ok\"", nested, err)
	}
}

// gzipped compresses raw the way Minecraft writes its save files.
func gzipped(t *testing.T, raw []byte) []byte {
	t.Helper()
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	if _, err := zw.Write(raw); err != nil {
		t.Fatalf("écriture gzip : %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("fermeture gzip : %v", err)
	}
	return gz.Bytes()
}

// sampleRoot builds the smallest valid NBT: a root holding one string.
func sampleRoot() []byte {
	var w builder
	w.root("")
	w.field(TagString, "x")
	w.str("compressé")
	w.tag(TagEnd)
	return w.bytes()
}

func TestReadGzip(t *testing.T) {
	c, err := Read(bytes.NewReader(gzipped(t, sampleRoot())))
	if err != nil {
		t.Fatalf("Read sur flux gzip : %v", err)
	}
	if v := c["x"]; v != "compressé" {
		t.Errorf("x = %#v, attendu \"compressé\"", v)
	}
}

// Une sauvegarde dont le gzip est corrompu doit échouer, et non rendre un
// contenu partiel : l'outil conclurait « voie absente » sur une map amputée.
// C'est le pire mode de défaillance pour un outil de relevé.
func TestReadRejectsCorruptGzip(t *testing.T) {
	good := gzipped(t, sampleRoot())

	// Le trailer gzip fait 8 octets : CRC32 puis taille décompressée.
	corrupt := append([]byte(nil), good...)
	corrupt[len(corrupt)-8] ^= 0xFF
	corrupt[len(corrupt)-7] ^= 0xFF

	cases := map[string][]byte{
		"CRC faussé":      corrupt,
		"trailer tronqué": good[:len(good)-8],
		"trailer amputé":  good[:len(good)-3],
		"corps tronqué":   good[:len(good)/2],
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			c, err := Read(bytes.NewReader(in))
			if err == nil {
				t.Fatalf("aucune erreur, contenu rendu = %#v", c)
			}
		})
	}
}

// La garde doit courir avant le make, sinon elle ne protège de rien : une
// longueur forgée réserverait la mémoire puis échouerait sur la lecture. Mesuré
// le 15/12/2026, avant correction : 12 octets d'entrée allouaient 1 Gio.
func TestForgedLengthAllocatesNothing(t *testing.T) {
	var w builder
	w.root("")
	w.field(TagList, "x")
	w.tag(TagCompound)
	w.u32(1 << 26) // 67 millions d'interfaces, soit 1 Gio

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	if _, err := Read(bytes.NewReader(w.bytes())); err == nil {
		t.Fatal("aucune erreur sur une longueur forgée")
	}
	runtime.ReadMemStats(&after)

	// Une marge large : seul l'ordre de grandeur importe, et le ramasse-miettes
	// peut s'activer entre les deux relevés.
	const tolerance = 1 << 20 // 1 Mio
	if grown := after.TotalAlloc - before.TotalAlloc; grown > tolerance {
		t.Errorf("%d Kio alloués pour une entrée de %d octets, attendu presque rien",
			grown>>10, len(w.bytes()))
	}
}

// Des octets après le TAG_End de la racine signalent un fichier concaténé ou
// mal écrit. Sur les cinq fichiers des deux maps, la racine finit exactement
// avec le flux.
func TestReadRejectsTrailingBytes(t *testing.T) {
	in := append(sampleRoot(), 0x00, 0x42)
	if c, err := Read(bytes.NewReader(in)); err == nil {
		t.Fatalf("aucune erreur, contenu rendu = %#v", c)
	}
}

// Une liste vide typée TAG_End est conforme et fréquente : ControllingConductors
// est dans ce cas sur les 215 wagons des deux maps (relevé le 15/12/2026).
func TestReadEmptyListOfEnd(t *testing.T) {
	var w builder
	w.root("")
	w.field(TagList, "vide")
	w.tag(TagEnd)
	w.u32(0)
	w.tag(TagEnd)

	c, err := Read(bytes.NewReader(w.bytes()))
	if err != nil {
		t.Fatalf("Read : %v", err)
	}
	v, ok := c["vide"].([]any)
	if !ok {
		t.Fatalf("vide = %#v, attendu []any", c["vide"])
	}
	if len(v) != 0 {
		t.Errorf("vide a %d éléments, attendu 0", len(v))
	}
}

func TestReadRejectsMalformed(t *testing.T) {
	cases := []struct {
		name  string
		build func(*builder)
		want  string
	}{
		{
			name: "racine qui n'est pas un compound",
			build: func(w *builder) {
				w.tag(TagString)
				w.str("x")
			},
			want: "attendu TAG_Compound",
		},
		{
			name: "type de tag inconnu",
			build: func(w *builder) {
				w.root("")
				w.u8(99)
			},
			want: "type de tag inconnu",
		},
		{
			name: "longueur négative",
			build: func(w *builder) {
				w.root("")
				w.field(TagByteArray, "x")
				w.u32(0xffffffff)
			},
			want: "longueur négative",
		},
		{
			// Un TAG_Int_Array pèse 4 octets par élément : la garde porte sur
			// les octets, pas sur le décompte.
			name: "longueur hors limite",
			build: func(w *builder) {
				w.root("")
				w.field(TagIntArray, "x")
				w.u32(uint32(maxAllocBytes/4) + 1)
			},
			want: "hors limite",
		},
		{
			// Une liste réserve 16 octets par élément : la même longueur qui
			// passe pour un tableau d'octets doit être refusée ici. C'est le
			// cas que la borne unique en éléments laissait passer, avec 12
			// octets d'entrée réservant 1 Gio.
			name: "liste hors limite malgré un décompte modeste",
			build: func(w *builder) {
				w.root("")
				w.field(TagList, "x")
				w.tag(TagCompound)
				w.u32(uint32(maxAllocBytes/16) + 1)
			},
			want: "hors limite",
		},
		{
			name: "liste non vide de TAG_End",
			build: func(w *builder) {
				w.root("")
				w.field(TagList, "x")
				w.tag(TagEnd)
				w.u32(3)
			},
			want: "type TAG_End",
		},
		{
			name: "compound tronqué",
			build: func(w *builder) {
				w.root("")
				w.field(TagInt, "x")
				// la valeur manque
			},
			want: "champ \"x\"",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var w builder
			tc.build(&w)
			_, err := Read(bytes.NewReader(w.bytes()))
			if err == nil {
				t.Fatalf("aucune erreur, attendu une mentionnant %q", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("erreur = %q, attendu qu'elle mentionne %q", err, tc.want)
			}
		})
	}
}

// Un NBT imbriqué à l'infini doit rendre une erreur plutôt que de faire déborder
// la pile.
func TestReadRejectsDeepNesting(t *testing.T) {
	var w builder
	w.root("")
	for i := 0; i <= maxDepth; i++ {
		w.field(TagCompound, "n")
	}
	// Volontairement non refermé : l'erreur de profondeur doit survenir avant.

	_, err := Read(bytes.NewReader(w.bytes()))
	if err == nil {
		t.Fatal("aucune erreur sur une imbrication excessive")
	}
	if !errors.Is(err, ErrDepthExceeded) {
		t.Errorf("erreur = %v, attendu ErrDepthExceeded", err)
	}
}

// readString a deux chemins : conversion directe depuis le tampon du
// bufio.Reader quand la chaîne y tient, et repli par ReadFull sinon. Les deux
// doivent rendre exactement les mêmes octets, y compris aux tailles qui
// encadrent le tampon de 4 Kio.
func TestReadStringAcrossBufferBoundary(t *testing.T) {
	for _, n := range []int{1, 4095, 4096, 4097, 8192, 60000} {
		var w builder
		w.root("")
		w.field(TagString, "s")
		w.u16(uint16(n))
		w.b.WriteString(strings.Repeat("a", n))
		w.tag(TagEnd)

		c, err := Read(bytes.NewReader(w.bytes()))
		if err != nil {
			t.Fatalf("n=%d : %v", n, err)
		}
		s, ok := c["s"].(string)
		if !ok {
			t.Fatalf("n=%d : s = %T, attendu une chaîne", n, c["s"])
		}
		if len(s) != n || strings.Trim(s, "a") != "" {
			t.Errorf("n=%d : %d octets rendus, contenu altéré", n, len(s))
		}
	}
}

// Une chaîne annonçant plus d'octets que le flux n'en porte doit rendre une
// erreur, jamais une chaîne tronquée en silence : le chemin rapide ne doit pas
// avaler le cas du fichier coupé.
func TestReadRejectsTruncatedString(t *testing.T) {
	var w builder
	w.root("")
	w.field(TagString, "s")
	w.u16(100)
	w.b.WriteString("trop court")
	w.tag(TagEnd)

	if c, err := Read(bytes.NewReader(w.bytes())); err == nil {
		t.Fatalf("aucune erreur, s = %#v", c["s"])
	}
}

func TestReadFileRejectsMissing(t *testing.T) {
	if _, err := ReadDatFile("ce-fichier-nexiste-pas.dat"); err == nil {
		t.Error("ReadDatFile : aucune erreur pour un fichier absent")
	}
	if _, err := ReadNBTFile("ce-fichier-nexiste-pas.nbt"); err == nil {
		t.Error("ReadNBTFile : aucune erreur pour un fichier absent")
	}
}

// ReadDatFile exige l'enveloppe « data » : un .dat sans elle est soit tronqué,
// soit pas un .dat. La signaler vaut mieux que de rendre la racine telle quelle,
// car l'appelant conclurait ensuite « champ absent » sur chaque champ attendu.
func TestReadDatFileRejectsMissingEnvelope(t *testing.T) {
	var w builder
	w.root("")
	w.field(TagString, "RailGraphs") // un champ de contenu, mais pas d'enveloppe
	w.str("pas une enveloppe")
	w.tag(TagEnd)

	path := filepath.Join(t.TempDir(), "sans-enveloppe.dat")
	if err := os.WriteFile(path, w.bytes(), 0o600); err != nil {
		t.Fatalf("écriture du fichier d'essai : %v", err)
	}

	_, err := ReadDatFile(path)
	if err == nil {
		t.Fatal("aucune erreur sur un .dat sans enveloppe data")
	}
	if !strings.Contains(err.Error(), "data") {
		t.Errorf("erreur = %q, attendu qu'elle mentionne l'enveloppe « data »", err)
	}
}

// zlibbed compresses raw the way Minecraft stores a region chunk.
func zlibbed(t *testing.T, raw []byte, level int) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw, err := zlib.NewWriterLevel(&buf, level)
	if err != nil {
		t.Fatalf("niveau zlib %d : %v", level, err)
	}
	if _, err := zw.Write(raw); err != nil {
		t.Fatalf("écriture zlib : %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("fermeture zlib : %v", err)
	}
	return buf.Bytes()
}

// Les chunks de region/ sont en zlib, là où les fichiers de data/ sont en gzip.
// Tous les niveaux sont éprouvés parce que le second octet de l'en-tête en
// dépend : le figer sur la valeur d'un relevé casserait sur une map écrite par
// une autre version.
func TestReadZlib(t *testing.T) {
	for _, lvl := range []int{zlib.NoCompression, zlib.BestSpeed, 5, zlib.BestCompression, zlib.DefaultCompression} {
		t.Run(fmt.Sprintf("niveau %d", lvl), func(t *testing.T) {
			c, err := Read(bytes.NewReader(zlibbed(t, sampleRoot(), lvl)))
			if err != nil {
				t.Fatalf("Read sur flux zlib : %v", err)
			}
			if v := c["x"]; v != "compressé" {
				t.Errorf("x = %#v, attendu \"compressé\"", v)
			}
		})
	}
}

// Même exigence que pour gzip : un chunk corrompu doit échouer et non rendre un
// contenu partiel, qui ferait conclure « bloc absent » sur une région amputée.
func TestReadRejectsCorruptZlib(t *testing.T) {
	good := zlibbed(t, sampleRoot(), zlib.DefaultCompression)

	// Le trailer zlib fait 4 octets : l'Adler-32 du contenu décompressé.
	corrupt := append([]byte(nil), good...)
	corrupt[len(corrupt)-4] ^= 0xFF
	corrupt[len(corrupt)-3] ^= 0xFF

	cases := map[string][]byte{
		"Adler-32 faussé": corrupt,
		"trailer tronqué": good[:len(good)-4],
		"trailer amputé":  good[:len(good)-2],
		"corps tronqué":   good[:len(good)/2],
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			c, err := Read(bytes.NewReader(in))
			if err == nil {
				t.Fatalf("aucune erreur, contenu rendu = %#v", c)
			}
		})
	}
}

// La détection ne doit pas prendre du NBT nu pour du zlib, ni l'inverse. Le
// premier octet d'un NBT est 0x0a, dont le quartet bas vaut 10 et non 8 : c'est
// ce qui rend les deux formats distinguables sans ambiguïté.
func TestZlibHeaderDetection(t *testing.T) {
	cases := []struct {
		name string
		b    []byte
		want bool
	}{
		{"niveau par défaut", []byte{0x78, 0x9c}, true},
		{"compression maximale", []byte{0x78, 0xda}, true},
		{"sans compression", []byte{0x78, 0x01}, true},
		{"niveau intermédiaire", []byte{0x78, 0x5e}, true},
		{"NBT nu (TAG_Compound)", []byte{0x0a, 0x00}, false},
		{"gzip", []byte{0x1f, 0x8b}, false},
		{"deflate mais somme fausse", []byte{0x78, 0x9d}, false},
		// 0x0a 0x0d a une somme juste ET ouvre un NBT valide : c'est le cas qui
		// montre que la somme seule ne suffirait pas à départager les deux
		// formats, et que le test de la méthode porte le travail.
		{"somme juste mais pas deflate", []byte{0x0a, 0x0d}, false},
		{"trop court", []byte{0x78}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := isZlib(c.b); got != c.want {
				t.Errorf("isZlib(%x) = %v, attendu %v", c.b, got, c.want)
			}
		})
	}

	// Le cas « somme juste mais pas deflate » doit vraiment avoir une somme
	// juste, sinon le test passerait pour la mauvaise raison.
	if b := []byte{0x0a, 0x0d}; (int(b[0])<<8|int(b[1]))%31 != 0 {
		t.Errorf("le cas témoin est mal construit : %x n'est pas un multiple de 31", b)
	}
}

// Un NBT nu reste lisible : certains outils en produisent, et les fichiers de
// Navigator ne sont pas compressés non plus.
func TestReadUncompressedStillWorks(t *testing.T) {
	c, err := Read(bytes.NewReader(sampleRoot()))
	if err != nil {
		t.Fatalf("Read sur flux nu : %v", err)
	}
	if v := c["x"]; v != "compressé" {
		t.Errorf("x = %#v, attendu \"compressé\"", v)
	}
}
