package navigator

import (
	"fmt"
	"path/filepath"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/nbt"
	"github.com/Jersey276/create-metro-planner/internal/reader"
)

// Les deux fichiers de Navigator et leurs clés. Chaque section de premier
// niveau est un compound indexé par UUID et non une liste : la clé EST
// l'identifiant.
const (
	settingsFile  = "createrailwaysnavigator_global_settings.nbt"
	trainDataFile = "createrailwaysnavigator_train_data.nbt"

	keyTrains      = "Trains"
	keyStationTags = "StationTags"
	keyTrainLines  = "TrainLines"
	keyCategories  = "TrainCategories"
	keyStationData = "StationData"
	keyDepartures  = "DepartureLog"
)

// Extractor reads the Navigator data of a save into the model.
type Extractor struct{}

// RequiredMod returns the Navigator mod id.
func (Extractor) RequiredMod() string { return model.ModNavigator }

// DataFiles names the two Navigator files, which Extract reads separately.
//
// Les deux ne vont pas de pair : une map peut porter un global_settings vide et
// un train_data peuplé, sans aucune ligne mais avec des arrêts mesurés.
// L'orchestrateur se règle donc sur ces fichiers et non sur l'état du mod, qui
// vaut « déclaré » précisément là où les mesures existent.
func (Extractor) DataFiles() []string {
	return []string{settingsFile, trainDataFile}
}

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
// Raccourci pour les appelants qui n'ont qu'un extracteur à lancer, les tests
// surtout.
func Read(savePath string) (*model.World, error) {
	var w model.World
	if err := (Extractor{}).Extract(&reader.Save{Path: savePath}, &w); err != nil {
		return nil, err
	}
	return &w, nil
}

// parse fills dst from the two decoded files.
//
// Le résultat est monté à part puis versé d'un bloc : un fichier à moitié lu
// ne doit rien laisser derrière lui.
func parse(settings, trainData nbt.Compound, dst *model.World) error {
	groups, err := parseGroups(settings)
	if err != nil {
		return err
	}
	lines, err := parseLines(settings, trainData)
	if err != nil {
		return err
	}
	categories, err := parseCategories(settings)
	if err != nil {
		return err
	}
	measured, services, err := parseMeasured(trainData)
	if err != nil {
		return err
	}

	dst.Groups = append(dst.Groups, groups...)
	dst.Lines = append(dst.Lines, lines...)
	dst.Categories = append(dst.Categories, categories...)
	dst.Measured = append(dst.Measured, measured...)
	dst.Services = append(dst.Services, services...)
	return nil
}
