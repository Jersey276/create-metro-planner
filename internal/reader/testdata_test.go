package reader

import (
	"os"
	"path/filepath"
	"testing"
)

// TestExtractIsComplete vérifie que l'extrait figé contient les fichiers dont
// les tests des lots suivants auront besoin.
//
// Sans ce test, un extrait tronqué — une région oubliée, un fichier de mod
// absent — se traduirait plus tard par des tests qui échouent pour une raison
// sans rapport avec le code qu'ils vérifient.
func TestExtractIsComplete(t *testing.T) {
	cases := []struct {
		save  string
		files []string
	}{
		{
			// Elderland porte les régions : c'est l'extrait qui sert à tester la
			// lecture des blocs du monde.
			save: "elderland",
			files: []string{
				"level.dat",
				"data/create_tracks.dat",
				"data/createrailwaysnavigator_global_settings.nbt",
				"data/createrailwaysnavigator_train_data.nbt",
				"region/r.0.0.mca",
				"region/r.0.2.mca",
				"region/r.-1.0.mca",
			},
		},
		{
			// Midway sert à tester la lecture à l'échelle et la détection des
			// mods. Elle n'a volontairement pas de région : 624 Mo pour 32
			// régions utiles, là où Elderland couvre déjà les blocs.
			save: "midway",
			files: []string{
				"level.dat",
				"data/create_tracks.dat",
				"data/createrailwaysnavigator_global_settings.nbt",
				"data/createrailwaysnavigator_train_data.nbt",
				"data/electroenergetics_infrastructure.dat",
			},
		},
	}

	for _, c := range cases {
		t.Run(c.save, func(t *testing.T) {
			root := filepath.Join("..", "..", "testdata", c.save)
			if _, err := os.Stat(root); os.IsNotExist(err) {
				t.Skip("extrait testdata/ absent : voir testdata/README.md")
			}
			for _, f := range c.files {
				info, err := os.Stat(filepath.Join(root, f))
				if err != nil {
					t.Errorf("fichier manquant : %s", f)
					continue
				}
				if info.Size() == 0 {
					t.Errorf("fichier vide : %s", f)
				}
			}
		})
	}
}
