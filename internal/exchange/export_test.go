package exchange

// AllowedValues expose au test externe les valeurs que la validation accepte,
// pour les confronter aux contraintes CHECK du schéma : retapées ici, elles
// pourraient diverger en silence, et la validation laisserait alors passer une
// valeur que SQLite refuse — c'est-à-dire une erreur de contrainte au milieu de
// l'écriture, au lieu d'un emplacement dans le YAML.
func AllowedValues() map[string][]string {
	return map[string][]string{
		"saisi_rule.family":              ruleFamilies,
		"saisi_rule.severity":            severities,
		"saisi_station_type.forced_type": stationTypes,
		"saisi_carriage_role.role":       carriageRoles,
	}
}

// EnteredWriteOrder expose l'ordre d'écriture au test externe, qui le confronte
// au schéma : une table saisie ajoutée plus tard et oubliée ici ne serait ni
// vidée ni réécrite, et disparaîtrait silencieusement de tout aller-retour.
func EnteredWriteOrder() []string { return enteredWriteOrder }
