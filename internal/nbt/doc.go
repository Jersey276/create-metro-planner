// Package nbt decodes Minecraft's NBT format and the Anvil region format.
//
// # Lecture seule
//
// Ce paquet n'expose AUCUNE fonction d'écriture, et ce n'est pas une omission :
// l'outil ne modifie jamais la map, et la garantie tient à l'absence d'API pour
// écrire plutôt qu'à la discipline du développeur. Ajouter un encodeur ici serait
// une régression, pas une fonctionnalité.
//
// # Portée
//
// Les 13 types de tags standard, et trois formes de conteneur reconnues à leur
// en-tête : gzip pour les fichiers de data/, zlib pour les chunks de region/, nu
// pour ceux de Navigator. Un flux tronqué ou forgé fait échouer la lecture, qui
// ne rend jamais un contenu partiel.
//
// Voir docs/architecture.md §2.2.
package nbt
