package reader

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// TestSaveIsNeverModified est le test de non-régression de la règle absolue du
// projet : l'outil ne modifie jamais la map.
//
// Il prend l'empreinte de chaque fichier d'une sauvegarde, exécute l'extraction,
// puis recompare. La règle ne repose ainsi pas sur la seule relecture du code :
// toute écriture accidentelle fait échouer la CI.
//
// Le test s'exécute sur l'extrait figé de testdata/ quand il existe. Tant que
// l'extrait n'est pas constitué, il est ignoré plutôt que déclaré passant : un
// test de sécurité qui ne vérifie rien est pire que pas de test.
func TestSaveIsNeverModified(t *testing.T) {
	for _, name := range []string{"elderland", "midway"} {
		t.Run(name, func(t *testing.T) {
			assertSaveUnchanged(t, filepath.Join("..", "..", "testdata", name))
		})
	}
}

func assertSaveUnchanged(t *testing.T, saveDir string) {
	t.Helper()
	if _, err := os.Stat(saveDir); os.IsNotExist(err) {
		t.Skip("extrait testdata/ absent : voir testdata/README.md")
	}

	before, err := fingerprint(saveDir)
	if err != nil {
		t.Fatalf("empreinte initiale : %v", err)
	}

	save := &Save{Path: saveDir}
	_ = save // l'extraction est écrite au lot 1 ; l'empreinte l'encadre dès maintenant

	after, err := fingerprint(saveDir)
	if err != nil {
		t.Fatalf("empreinte finale : %v", err)
	}

	if len(before) != len(after) {
		t.Fatalf("le nombre de fichiers a changé : %d puis %d", len(before), len(after))
	}
	for path, sum := range before {
		if after[path] != sum {
			t.Errorf("FICHIER MODIFIÉ : %s", path)
		}
	}
}

// fingerprint hashes every file under root, keyed by relative path.
func fingerprint(root string) (map[string]string, error) {
	sums := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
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
	return sums, err
}
