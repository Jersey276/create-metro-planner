// Package anvil reads the chunks of a Minecraft region file.
//
// Anvil est un format de CONTENEUR : table d'index, secteurs, compression par
// chunk. Le NBT qu'il contient relève de nbt, qui ignore tout d'Anvil, et les noms
// de champs de Create relèvent de reader.
//
// # Lecture ciblée
//
// Les positions viennent déjà de create_tracks.dat : ouvrir un fichier de région
// revient à demander des chunks précis, jamais à parcourir les centaines de
// méga-octets d'une map réelle.
//
// # Lecture seule
//
// Comme nbt et reader, ce paquet n'expose aucune fonction d'écriture.
//
// Voir docs/architecture.md §2.2.
package anvil
