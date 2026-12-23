package sync

import (
	"fmt"
	"os"

	"github.com/Jersey276/create-metro-planner/internal/analysis"
	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/reader"
	"github.com/Jersey276/create-metro-planner/internal/reader/mods"
	"github.com/Jersey276/create-metro-planner/internal/reader/navigator"
	"github.com/Jersey276/create-metro-planner/internal/reader/tracks"
	"github.com/Jersey276/create-metro-planner/internal/reader/trains"
)

// extractors is the order in which a save is read.
//
// L'ordre suit les dépendances du modèle : les voies posent les graphes et les
// gares, auxquels les trains puis Navigator se rattachent. Le World n'est pas
// contraint — chaque extracteur concatène dans sa propre tranche — mais un
// rapport de changements lisible demande un ordre stable.
var extractors = []reader.Extractor{
	tracks.Extractor{},
	trains.Extractor{},
	navigator.Extractor{},
}

// activeMods reports which mod ids carry usable data.
//
// Seul l'état actif compte : un mod déclaré mais sans donnée ne doit pas faire
// tourner son extracteur, qui ne trouverait rien et dirait pourtant avoir lu.
func activeMods(ms []model.Mod) map[string]bool {
	active := map[string]bool{}
	for _, m := range ms {
		if m.State == model.ModActive {
			active[m.ID] = true
		}
	}
	return active
}

// runnable reports whether an extractor has anything to read.
//
// Deux garde-fous, dans cet ordre. Les fichiers déclarés priment : ils disent si
// l'extracteur a un objet, là où l'état du mod ne le dit pas — Navigator vaut
// « déclaré » sur une map dont global_settings est vide et train_data peuplé, et
// s'en remettre au mod y perdrait les mesures. L'état du mod ne sert donc
// qu'aux extracteurs qui ne nomment aucun fichier.
func runnable(e reader.Extractor, s *reader.Save, active map[string]bool) bool {
	if fs, ok := e.(reader.FileSet); ok {
		for _, name := range fs.DataFiles() {
			if _, err := os.Stat(s.DataFile(name)); err != nil {
				return false
			}
		}
		return true
	}
	id := e.RequiredMod()
	return id == "" || active[id]
}

// ExtractSave reads a save into a World, running only the applicable extractors.
//
// La détection des mods précède la lecture : elle remplit World.Mods, que
// l'interface affiche, et tranche pour les extracteurs sans fichier déclaré.
func ExtractSave(savePath string) (*model.World, error) {
	s := &reader.Save{Path: savePath}
	detected, err := mods.DetectIn(s)
	if err != nil {
		return nil, fmt.Errorf("détection des mods : %w", err)
	}

	var w model.World
	w.Mods = detected
	active := activeMods(detected)

	for _, e := range extractors {
		if !runnable(e, s, active) {
			// Noté plutôt que passé sous silence : la reconstruction a besoin de
			// savoir qu'une tranche vide vient d'une lecture qui n'a pas eu lieu.
			if id := e.RequiredMod(); id != "" {
				w.Skipped = append(w.Skipped, id)
			}
			continue
		}
		if err := e.Extract(s, &w); err != nil {
			return nil, err
		}
	}
	analysis.DeriveLines(&w)
	return &w, nil
}
