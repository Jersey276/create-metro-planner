package model

// World is everything extracted from one save.
//
// C'est le point de convergence de l'architecture : reader le remplit, store le
// persiste, analysis le calcule, ui l'affiche.
type World struct {
	Mods []Mod
	// Dimensions est une tranche et non une map[int]string : l'index d'une
	// dimension EST sa position dans la palette du fichier, et une map laissait
	// croire que les deux pouvaient diverger. Le type Dimension porte les deux
	// ensemble, ce qui rend l'invariant visible plutôt que conventionnel.
	Dimensions   []Dimension
	Graphs       []RailGraph
	Stations     []Station
	Groups       []StationGroup
	Edges        []TrackEdge
	Points       []TrackPoint
	Signals      []Signal
	SignalBlocks []SignalBlock
	Lines        []Line
	Trains       []Train
	// Les temps mesurés par Navigator (écart E-05). Vides sans le mod, auquel
	// cas le lot 2 estimera les durées depuis la longueur des voies.
	Measured []MeasuredTime
	Services []TrainService
}

// ModState returns the state of a mod, or ModAbsent when it is not listed.
func (w *World) ModState(id string) ModState {
	for _, m := range w.Mods {
		if m.ID == id {
			return m.State
		}
	}
	return ModAbsent
}

// IsModActive reports whether a mod is declared AND carries usable data.
// C'est le seul critère qui autorise une fonction dépendante d'un mod à
// s'activer (décision D-03) : la présence seule ne suffit pas.
func (w *World) IsModActive(id string) bool {
	return w.ModState(id) == ModActive
}
