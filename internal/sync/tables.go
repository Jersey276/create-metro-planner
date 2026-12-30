package sync

import "github.com/Jersey276/create-metro-planner/internal/model"

// extractedTables lists the extrait_* tables, parents before children.
//
// L'ordre suit les clés étrangères : remplir dans cet ordre, vider dans l'ordre
// inverse. SQLite refuserait une gare dont le graphe n'existe pas encore, et
// refuserait de supprimer un graphe dont une gare dépend encore — ON DELETE
// CASCADE ne vaut que pour les lignes supprimées, pas pour un DELETE qui court
// déjà sur la table parente.
//
// Deux tables restent vides à l'issue du lot 1, et c'est délibéré :
// extrait_track_point faute de points nommés dans les deux maps et
// extrait_composition parce que les compositions n'existent qu'au lot 2. Elles
// sont quand même vidées, pour qu'un import n'hérite jamais de l'état d'un autre.
var extractedTables = []string{
	"extrait_mod",
	"extrait_dimension",
	"extrait_rail_graph",
	"extrait_station",
	"extrait_station_group",
	"extrait_station_group_member",
	"extrait_track_point",
	"extrait_track_edge",
	"extrait_signal",
	"extrait_signal_block",
	"extrait_line",
	"extrait_line_stop",
	"extrait_composition",
	"extrait_train",
	"extrait_carriage",
	"extrait_train_line",
	"extrait_measured_time",
	"extrait_train_service",
	"extrait_inconsistency",
}

// tableOwner names, for the tables an optional extractor alone fills, the mod
// that extractor requires.
//
// Sert à ne pas vider ce que personne n'a relu : un extracteur sauté laisse ses
// tables en place, faute de quoi un fichier déplacé effacerait du fichier projet
// des données qui existent toujours en jeu. Les tables absentes de cette carte
// n'ont pas de propriétaire exclusif — elles viennent de create_tracks.dat, dont
// l'absence fait échouer l'import au lieu de le vider.
//
// extrait_line n'y figure pas : ses lignes viennent aussi des horaires Create,
// toujours relus. Ce que Navigator seul y apporte est rechargé par loadPreviousLines.
var tableOwner = map[string]string{
	"extrait_station_group":        model.ModNavigator,
	"extrait_station_group_member": model.ModNavigator,
	"extrait_measured_time":        model.ModNavigator,
	"extrait_train_service":        model.ModNavigator,
}

// preserved lists the tables this read must leave untouched.
func preserved(w *model.World) map[string]bool {
	if len(w.Skipped) == 0 {
		return nil
	}
	out := map[string]bool{}
	for table, mod := range tableOwner {
		if w.WasSkipped(mod) {
			out[table] = true
		}
	}
	return out
}

// cascadeFromTrains lists the preserved tables that a train wipe would take out.
//
// Les deux rattachent leurs lignes à extrait_train par un ON DELETE CASCADE, et
// l'extracteur de trains, lui, tourne toujours : vider sa table emporte donc ces
// lignes même quand elles sont censées être préservées. Les laisser en place ne
// suffit pas, il faut les remettre après que les trains ont été réécrits.
var cascadeFromTrains = []string{
	"extrait_measured_time",
	"extrait_train_service",
}
