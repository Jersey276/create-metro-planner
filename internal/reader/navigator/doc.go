// Package navigator reads Create Railways Navigator data: station groups,
// aliases and the times measured in game.
//
// Deux fichiers aux rôles distincts : global_settings porte les groupes de gares
// (StationTags) et les lignes (TrainLines), train_data les temps mesurés et le
// journal des départs. Les sections sont des compounds INDEXÉS PAR UUID, non des
// listes.
//
// Deux pièges pour l'appelant :
//
//   - Line.Category reste vide, et seul le NOM des catégories est lu
//     (World.Categories) : le lien avec une ligne passe par les instructions
//     travel_section des horaires Create, DepartureLog l'indexant par GARE.
//   - Une ligne Navigator n'a aucune desserte ; elle se lit dans les horaires
//     Create. Ce paquet pose les lignes sans leurs arrêts.
//
// Navigator enrichit mais ne conditionne pas : une map sans le mod garde ses lignes,
// déduites des horaires, avec l'origine « schedule ».
//
// Voir docs/exploration-maps.md §4.
package navigator
