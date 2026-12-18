package model

// ModState is the three-level state of a mod (décision D-03).
//
// La liste déclarée par NeoForge ne suffit pas : les deux maps de test déclarent
// les mêmes 28 mods pour des contenus très différents. C'est le contenu qui
// tranche, jamais la seule présence.
type ModState string

const (
	// ModAbsent : non déclaré dans level.dat.
	ModAbsent ModState = "absent"
	// ModDeclared : déclaré, mais sans donnée exploitable. État normal, pas une
	// anomalie — un mod installé et inutilisé est un cas courant.
	ModDeclared ModState = "declared"
	// ModActive : déclaré ET porteur de données exploitables.
	ModActive ModState = "active"
)

// Mod is a mod and how it was classified.
type Mod struct {
	ID      string
	Version string
	State   ModState
	// Evidence explique ce qui a permis de trancher, pour que l'interface
	// justifie un état au lieu de l'asséner.
	Evidence string
}

// Les identifiants des mods dont une fonction de l'outil dépend. Ils vivent
// dans model et non dans reader/mods parce qu'un identifiant de mod est une
// donnée du domaine : la sonde qui détecte un mod et l'extracteur qui déclare
// en dépendre désignent le même mod, et chacun dépend déjà de model, là où une
// dépendance d'un extracteur vers le paquet des sondes irait à contresens.
//
// Les identifiants sont ceux relevés dans fml/LoadingModList des deux maps le
// 16/12/2026. Attention : l'issue annonçait « CEE* » pour Electro Energetics,
// la sauvegarde dit electroenergetics.
const (
	ModCreate     = "create"
	ModNavigator  = "createrailwaysnavigator"
	ModRailways   = "railways"
	ModElectro    = "electroenergetics"
	ModNumismatic = "numismatics"
	ModInteriors  = "interiors"
)
