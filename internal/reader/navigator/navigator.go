package navigator

import (
	"fmt"
	"path/filepath"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/nbt"
	"github.com/Jersey276/create-metro-planner/internal/reader"
)

// Les deux fichiers de Navigator, et les clés relevées sur les deux maps le
// 18/12/2026. Chaque section de premier niveau est un compound indexé par UUID,
// et non une liste : la clé du compound EST l'identifiant.
const (
	settingsFile  = "createrailwaysnavigator_global_settings.nbt"
	trainDataFile = "createrailwaysnavigator_train_data.nbt"

	keyTrains      = "Trains"
	keyStationTags = "StationTags"
	keyTrainLines  = "TrainLines"
	keyStationData = "StationData"
	keyDepartures  = "DepartureLog"
)

// modNavigator is the mod id this extractor needs.
//
// La chaîne est écrite ici plutôt que prise dans mods.ModNavigator : ce paquet
// de constantes vit sur la branche de F2, pas encore fusionnée, et une
// dépendance entre branches de fonctionnalité compliquerait les deux PR. À
// remplacer par la constante à la fusion du lot.
const modNavigator = "createrailwaysnavigator"

// Extractor reads the Navigator data of a save into the model.
//
// Il implémente reader.Extractor et concatène dans model.World (décision D-20).
type Extractor struct{}

// RequiredMod returns the Navigator mod id.
//
// Sans le mod, les deux fichiers n'existent pas — il n'y a rien à lire, et c'est
// un cas normal, pas une erreur. L'orchestrateur n'appelle donc pas cet
// extracteur. Les lignes d'une telle map se déduisent des horaires Create au lot
// 2, avec l'origine « schedule » (écart E-04).
func (Extractor) RequiredMod() string { return modNavigator }

// Extract fills dst with the Navigator data. La sauvegarde n'est jamais écrite.
//
// Les deux fichiers sont lus séparément et versés d'un bloc à la fin : un
// fichier illisible ne doit rien laisser derrière lui dans dst.
func (Extractor) Extract(s *reader.Save, dst *model.World) error {
	settings, err := nbt.ReadNBTFile(filepath.Join(s.Path, "data", settingsFile))
	if err != nil {
		return fmt.Errorf("navigator: %w", err)
	}
	trainData, err := nbt.ReadNBTFile(filepath.Join(s.Path, "data", trainDataFile))
	if err != nil {
		return fmt.Errorf("navigator: %w", err)
	}
	return parse(settings, trainData, dst)
}

// Read extracts the Navigator data of a save into a fresh World.
//
// Raccourci pour les appelants qui n'ont qu'un extracteur à lancer — les tests,
// surtout. L'orchestrateur, lui, passe par Extractor.
func Read(savePath string) (*model.World, error) {
	var w model.World
	if err := (Extractor{}).Extract(&reader.Save{Path: savePath}, &w); err != nil {
		return nil, err
	}
	return &w, nil
}

// parse fills dst from the two decoded files.
//
// Le résultat est monté à part puis versé d'un bloc, comme dans tracks et
// trains : un fichier à moitié lu ne doit rien laisser derrière lui.
func parse(settings, trainData nbt.Compound, dst *model.World) error {
	groups, err := parseGroups(settings)
	if err != nil {
		return err
	}
	lines, err := parseLines(settings, trainData)
	if err != nil {
		return err
	}
	measured, services, err := parseMeasured(trainData)
	if err != nil {
		return err
	}

	// Concaténer et non affecter : plusieurs extracteurs remplissent le même
	// World, et une affectation écraserait ce qu'un autre y a déjà mis.
	dst.Groups = append(dst.Groups, groups...)
	dst.Lines = append(dst.Lines, lines...)
	dst.Measured = append(dst.Measured, measured...)
	dst.Services = append(dst.Services, services...)
	return nil
}
