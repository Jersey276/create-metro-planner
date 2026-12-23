package sync

import (
	"database/sql"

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
