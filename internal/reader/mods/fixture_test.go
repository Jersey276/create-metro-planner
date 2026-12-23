package mods

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/reader"
)

// Fabrication de sauvegardes NBT minimales. Les maps de testdata/ couvrent le
// cas nominal ; ces fixtures couvrent ce qu'elles ne contiennent pas — une map
// sans voies, une liste de mods abîmée. Les écrire à la main évite de figer
// dans testdata/ des sauvegardes qui n'existent pas en jeu.
//
// Les tags sont écrits directement plutôt que par un encodeur : le paquet nbt
// est un décodeur seul (règle de lecture seule), et lui ajouter une écriture
// pour les besoins d'un test ouvrirait la porte à une écriture réelle.

const (
	tagEnd      = 0x00
	tagInt      = 0x03
	tagString   = 0x08
	tagList     = 0x09
	tagCompound = 0x0a
)

// named writes a tag header: type then name.
func named(b *bytes.Buffer, typ byte, name string) {
	b.WriteByte(typ)
	writeString(b, name)
}

func writeString(b *bytes.Buffer, s string) {
	_ = binary.Write(b, binary.BigEndian, uint16(len(s)))
	b.WriteString(s)
}

func writeInt(b *bytes.Buffer, name string, v int32) {
	named(b, tagInt, name)
	_ = binary.Write(b, binary.BigEndian, v)
}

// writeGzipped compresses payload the way Minecraft writes its save files.
func writeGzipped(t *testing.T, path string, payload []byte) {
	t.Helper()
	var out bytes.Buffer
	zw := gzip.NewWriter(&out)
	if _, err := zw.Write(payload); err != nil {
		t.Fatalf("compression : %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("fermeture gzip : %v", err)
	}
	if err := os.WriteFile(path, out.Bytes(), 0o644); err != nil {
		t.Fatalf("écriture de %s : %v", path, err)
	}
}

// writeEmptyTracks writes a valid create_tracks.dat holding no rail graph.
//
// C'est l'état d'une map où Create est installé mais où aucune voie n'a été
// posée : le fichier existe et se décode, il est simplement vide. Il porte
// l'enveloppe des .dat de data/ (racine DataVersion + compound « data »).
func writeEmptyTracks(t *testing.T, path string) {
	t.Helper()
	var b bytes.Buffer
	named(&b, tagCompound, "") // racine
	writeInt(&b, "DataVersion", 3955)
	named(&b, tagCompound, "data")
	// RailGraphs et SignalBlocks présents mais vides. Une liste vide porte le
	// type TAG_End, comme Minecraft l'écrit.
	for _, name := range []string{"RailGraphs", "SignalBlocks", "DimensionPalette"} {
		named(&b, tagList, name)
		b.WriteByte(tagEnd)
		_ = binary.Write(&b, binary.BigEndian, int32(0))
	}
	b.WriteByte(tagEnd) // fin de « data »
	b.WriteByte(tagEnd) // fin de la racine
	writeGzipped(t, path, b.Bytes())
}

// modEntry is one entry of fml/LoadingModList.
type modEntry struct{ id, version string }

// writeLevelDat writes a level.dat declaring the given mods.
//
// La racine porte « Data » et « fml », sans l'enveloppe « data » minuscule des
// fichiers de data/ : c'est ce qui impose ReadNBTFile plutôt que ReadDatFile.
func writeLevelDat(t *testing.T, path string, mods []modEntry) {
	t.Helper()
	var b bytes.Buffer
	named(&b, tagCompound, "") // racine
	named(&b, tagCompound, "Data")
	writeInt(&b, "DataVersion", 3955)
	b.WriteByte(tagEnd)

	named(&b, tagCompound, "fml")
	named(&b, tagList, "LoadingModList")
	if len(mods) == 0 {
		b.WriteByte(tagEnd)
		_ = binary.Write(&b, binary.BigEndian, int32(0))
	} else {
		b.WriteByte(tagCompound)
		_ = binary.Write(&b, binary.BigEndian, int32(len(mods)))
		for _, m := range mods {
			// Dans une liste, les éléments n'ont pas de nom : seul le contenu
			// du compound est écrit.
			named(&b, tagString, "ModId")
			writeString(&b, m.id)
			named(&b, tagString, "ModVersion")
			writeString(&b, m.version)
			b.WriteByte(tagEnd)
		}
	}
	b.WriteByte(tagEnd) // fin de « fml »
	b.WriteByte(tagEnd) // fin de la racine
	writeGzipped(t, path, b.Bytes())
}

// tempSave returns a scratch save directory with its data/ already created.
//
// Les cinq tests de sondes ouvraient tous sur les mêmes trois lignes de
// cérémonie, ce qui noyait le cas vérifié.
func tempSave(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// probed wraps a save directory the way Detect does, so a test can call a probe.
//
// Les sondes prennent un reader.Save et non un chemin, pour partager le décodage
// de create_tracks.dat avec l'extraction. Les tests passent donc par la même
// porte que Detect plutôt que par une variante à eux.
func probed(dir string) *reader.Save {
	return &reader.Save{Path: dir}
}
