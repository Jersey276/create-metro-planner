// Package nbt decodes Minecraft's NBT format and the Anvil region format.
//
// # Lecture seule
//
// Ce paquet n'expose AUCUNE fonction d'écriture, et ce n'est pas une omission :
// c'est la traduction structurelle de la règle absolue du projet — l'outil ne
// modifie jamais la map. La garantie ne repose donc pas sur la discipline du
// développeur, mais sur le fait qu'il n'existe aucune API pour écrire. Ajouter
// un encodeur ici serait une régression, pas une fonctionnalité.
//
// Tout ce que l'outil produit va dans un dossier de sortie, par le paquet render.
//
// # Portée
//
// Le décodage est écrit à la main plutôt que délégué à une dépendance : les
// formats sont simples et stables, et dépendre d'un format Minecraft versionné
// serait un risque inutile. Confirmé en F1 — gzip et les 13 types de tags
// standard suffisent sur les deux maps, aucun format propriétaire rencontré.
//
// Voir docs/architecture.md et docs/exploration-maps.md.
package nbt
