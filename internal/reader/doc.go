// Package reader extracts a Minecraft save into the domain model.
//
// C'est le seul module qui connaît les noms de champs NBT de Create, de
// Navigator et des autres mods. Les changer ne doit toucher que lui.
//
// # Lecture seule
//
// Comme nbt, ce paquet n'expose aucune fonction d'écriture : la sauvegarde est
// ouverte en lecture et rien d'autre. Les sous-paquets suivent la même règle.
//
// # Mods en greffons
//
// Chaque extracteur dépendant d'un mod est isolé derrière une interface et n'est
// appelé que si le mod est actif — c'est-à-dire déclaré ET porteur de données.
// Une exception importante : les lignes ne dépendent pas de Navigator, elles se
// déduisent des horaires Create.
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
