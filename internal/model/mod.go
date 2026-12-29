package model

// ModState is the three-level state of a mod.
//
// La liste déclarée par NeoForge ne suffit pas : deux maps peuvent déclarer les
// mêmes mods pour des contenus très différents. C'est le contenu qui tranche,
// jamais la seule présence.
type ModState string

const (
	ModAbsent ModState = "absent"
	// Déclaré mais sans donnée exploitable. État normal, pas une anomalie.
	ModDeclared ModState = "declared"
	ModActive   ModState = "active"
)

// Mod is a mod and how it was classified.
type Mod struct {
	ID      string
	Version string
	State   ModState
	// Ce qui a permis de trancher, pour que l'interface justifie un état au lieu
	// de l'asséner.
	Evidence string
}

// Les identifiants des mods dont une fonction de l'outil dépend. Ils vivent ici
// et non dans reader/mods parce qu'un identifiant de mod est une donnée du
// domaine : la sonde qui détecte un mod et l'extracteur qui en dépend désignent
// le même mod, et tous deux dépendent déjà de model.
const (
	ModCreate     = "create"
	ModNavigator  = "createrailwaysnavigator"
	ModRailways   = "railways"
	ModElectro    = "electroenergetics"
	ModNumismatic = "numismatics"
	ModInteriors  = "interiors"
)

// Used reports whether a function of the tool depends on the mod.
func (m Mod) Used() bool {
	switch m.ID {
	case ModCreate, ModNavigator, ModRailways, ModElectro, ModNumismatic, ModInteriors:
		return true
	}
	return false
}
