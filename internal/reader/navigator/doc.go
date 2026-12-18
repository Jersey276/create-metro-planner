// Package navigator reads Create Railways Navigator data: station groups,
// aliases and the times measured in game.
//
// # Ce que Navigator porte, et ce qu'il ne porte pas
//
// Deux fichiers, aux rôles distincts :
//
//   - createrailwaysnavigator_global_settings.nbt : les groupes de gares
//     (StationTags) et les lignes (TrainLines). Chacun est un compound INDEXÉ
//     PAR UUID, et non une liste.
//   - createrailwaysnavigator_train_data.nbt : les temps mesurés en jeu
//     (Trains/*/Stops) et le journal des départs par gare (DepartureLog).
//
// TrainCategories n'est pas lu : rien n'y rattache une catégorie à une ligne,
// le rattachement passant par DepartureLog/<gare>/Categories, indexé par GARE.
// La correspondance n'est pas dérivable de ces deux fichiers, et Line.Category
// reste donc vide.
//
// Une ligne Navigator porte son nom et sa couleur, et aucune desserte. Celle-ci
// se lit dans les horaires Create : ce paquet pose les lignes sans leurs arrêts.
//
// # Navigator enrichit, il ne conditionne pas
//
// L'extracteur déclare dépendre de Navigator, car sans le mod les deux fichiers
// n'existent pas. Mais une map sans Navigator reste exploitable : ses lignes se
// déduisent des horaires Create, avec l'origine « schedule ». Le cas témoin est
// une map au mod déclaré, aux fichiers présents et aux sections toutes vides.
//
// # Lecture seule
//
// Comme tout le paquet reader, rien n'est jamais écrit dans la sauvegarde.
package navigator
