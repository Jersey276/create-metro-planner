package sync

import (
	"database/sql"
	"sort"

	"github.com/Jersey276/create-metro-planner/internal/model"
)

// ActiveMods expose activeMods au test externe : le tri des états est une règle
// du domaine (D-13), pas un détail d'implémentation, et l'éprouver par une vraie
// sauvegarde demanderait une map par état.
var ActiveMods = activeMods

// ExtractedTables expose la liste au test externe, qui la confronte au schéma
// appliqué — l'ordre est une règle du schéma, pas un détail de ce paquet.
func ExtractedTables() []string { return extractedTables }

// RebuildExtracted expose la reconstruction au test externe : les arrêts de
// ligne sont absents des deux maps de test (écart E-04), et seul un monde
// construit à la main permet d'éprouver leur écriture avant le lot 2.
func RebuildExtracted(tx *sql.Tx, w *model.World) error { return rebuildExtracted(tx, w) }

// FillerTables expose les tables des remplisseurs, que le test confronte à la
// liste de vidage : deux énumérations des mêmes tables divergeraient en silence,
// un remplisseur sans entrée dans extractedTables écrivant dans une table que
// personne ne vide.
func FillerTables() []string {
	out := make([]string, 0, len(fillers))
	for _, f := range fillers {
		out = append(out, f.table)
	}
	return out
}

// PreservedTables expose les tables qu'un extracteur sauté laisse en place.
func PreservedTables(skipped ...string) []string {
	w := model.World{Skipped: skipped}
	keep := preserved(&w)
	out := make([]string, 0, len(keep))
	for table := range keep {
		out = append(out, table)
	}
	sort.Strings(out)
	return out
}

// CascadeFromTrains expose les tables que le vidage des trains emporte.
func CascadeFromTrains() []string { return cascadeFromTrains }

// EnteredRefs expose, par type d'entité, les colonnes saisies qui la désignent :
// le test de suppression vérifie qu'il les a toutes remplies, et donc toutes vidées.
func EnteredRefs() map[string][][2]string {
	out := map[string][][2]string{}
	for _, e := range entered {
		for _, r := range e.refs {
			out[e.kind] = append(out[e.kind], [2]string{r.table, r.column})
		}
	}
	return out
}
