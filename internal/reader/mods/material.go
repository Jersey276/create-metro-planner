package mods

import (
	"fmt"
	"sort"
	"strings"
)

// railwaysPrefix is the namespace Steam 'n' Rails gives its track materials.
const railwaysPrefix = "railways:"

// isRailwaysMaterial reports whether a track material comes from Steam 'n' Rails.
//
// Le test porte sur l'espace de noms et non sur une liste de matériaux connus :
// une liste close classerait « déclaré » une map n'utilisant qu'un matériau
// ajouté par une version plus récente du mod, c'est-à-dire exactement le cas où
// l'outil doit s'activer.
func isRailwaysMaterial(material string) bool {
	return strings.HasPrefix(material, railwaysPrefix)
}

// describeCounts renders a count per material, in a stable order.
//
// L'ordre est trié pour la même raison que celui de Detect : la justification
// finit dans la table extrait_mod et dans l'interface, où un ordre variable
// ferait croire à un changement de la map d'un import à l'autre.
func describeCounts(counts map[string]int) string {
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s (%d)", k, counts[k]))
	}
	return strings.Join(parts, ", ")
}
