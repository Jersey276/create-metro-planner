// Package navigator reads Create Railways Navigator data: station groups,
// aliases and the times measured in game (écart E-05).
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
// TrainCategories n'est pas lu. La section existe — Midway déclare deux
// catégories, « DeltaSub » et « UTN » —, mais rien n'y rattache une catégorie à
// une ligne : le rattachement passe par DepartureLog/<gare>/Categories, indexé
// par GARE. La correspondance ligne → catégorie n'est donc pas dérivable de ces
// deux fichiers, et Line.Category reste vide jusqu'au lot 2.
//
// Une ligne Navigator porte son nom et sa couleur, et rien d'autre : relevé du
// 18/12/2026, les clés d'une entrée de TrainLines sont Color, Id, Name, Owner,
// LastEditor et LastEditedTimestamp. Aucune desserte. Celle-ci se lit dans les
// horaires Create, ce qui relève du lot 2 (écart E-04) : ce paquet pose donc les
// lignes sans leurs arrêts, à charge pour le lot 2 de les compléter.
//
// # Navigator enrichit, il ne conditionne pas
//
// L'extracteur déclare dépendre de Navigator, car sans le mod les deux fichiers
// n'existent pas. Mais une map sans Navigator reste exploitable : ses lignes se
// déduisent des horaires Create, avec l'origine « schedule » (écart E-04).
// Elderland en est le cas témoin — mod déclaré, fichiers présents, toutes les
// sections vides.
//
// # Lecture seule
//
// Comme tout le paquet reader, rien n'est jamais écrit dans la sauvegarde.
package navigator
