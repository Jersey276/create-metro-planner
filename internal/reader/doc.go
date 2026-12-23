// Package reader extracts a Minecraft save into the domain model.
//
// C'est le seul module qui connaît les noms de champs NBT de Create, de Navigator
// et des autres mods. Comme nbt, il n'expose aucune fonction d'écriture, et ses
// sous-paquets suivent la même règle.
//
// Voir docs/architecture.md §2.3.
package reader

import "github.com/Jersey276/create-metro-planner/internal/model"

// Extractor reads one aspect of a save into the model.
//
// Chaque extracteur déclare le mod dont il dépend, afin que l'orchestrateur ne
// l'appelle pas quand ce mod est inactif. RequiredMod vide signifie « Create
// seul », donc toujours disponible.
type Extractor interface {
	// RequiredMod is the mod id this extractor needs, or "" if none.
	RequiredMod() string
	// Extract fills dst from the save. Il ne modifie jamais la sauvegarde.
	Extract(s *Save, dst *model.World) error
}

// FileSet is an extractor that names the save files it cannot do without.
//
// L'état du mod ne suffit pas à décider si un extracteur a un objet : Navigator
// est « déclaré » sur une map dont global_settings est vide, alors que son
// train_data porte des mesures. C'est donc la présence des FICHIERS qui commande,
// et eux seuls savent lesquels.
type FileSet interface {
	// DataFiles lists the names, inside data/, that Extract opens.
	DataFiles() []string
}
