package sync

// extractedTables lists the extrait_* tables, parents before children.
//
// L'ordre suit les clés étrangères : remplir dans cet ordre, vider dans l'ordre
// inverse. SQLite refuserait une gare dont le graphe n'existe pas encore, et
// refuserait de supprimer un graphe dont une gare dépend encore — ON DELETE
// CASCADE ne vaut que pour les lignes supprimées, pas pour un DELETE qui court
// déjà sur la table parente.
//
// Deux tables restent vides à l'issue du lot 1, et c'est délibéré :
// extrait_track_point faute de points nommés dans les deux maps (écart E-09) et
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
	"extrait_measured_time",
	"extrait_train_service",
}
