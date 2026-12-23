package reader

import (
	"path/filepath"
	"sync"

	"github.com/Jersey276/create-metro-planner/internal/nbt"
)

// TrackFile is the save file holding graphs, stations, trains and schedules.
const TrackFile = "create_tracks.dat"

// Save is a Minecraft save opened for reading.
//
// Le zéro est utilisable : seul Path doit être renseigné, le reste se remplit à
// la première demande.
type Save struct {
	// Path est le dossier de la sauvegarde. Il n'est jamais écrit.
	Path string

	// Décoder create_tracks.dat est coûteux et l'arborescence NBT pèse bien plus
	// que le fichier. Plusieurs extracteurs le lisent, d'où un décodage unique
	// partagé plutôt qu'un par extracteur.
	once  sync.Once
	root  nbt.Compound
	rdErr error
}

// DataFile is the path of a file in the save's data/ directory.
func (s *Save) DataFile(name string) string {
	return filepath.Join(s.Path, "data", name)
}

// Tracks decodes create_tracks.dat once and serves it to every caller.
//
// Le compound rendu est partagé : les appelants le lisent, aucun ne le modifie.
func (s *Save) Tracks() (nbt.Compound, error) {
	s.once.Do(func() {
		s.root, s.rdErr = nbt.ReadDatFile(s.DataFile(TrackFile))
	})
	return s.root, s.rdErr
}
