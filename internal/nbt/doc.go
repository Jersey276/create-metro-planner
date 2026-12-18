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
// serait un risque inutile. Les 13 types de tags standard suffisent, et les
// trois formes de conteneur se reconnaissent à leur en-tête : gzip pour les
// fichiers de data/, zlib pour les chunks de region/, nu pour les fichiers de
// Navigator.
//
// Voir docs/architecture.md et docs/exploration-maps.md.
package nbt
