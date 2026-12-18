// Package world joins the save's data/ records to the blocks placed in region/.
//
// Le format de région relève de anvil ; ce paquet sait seulement quel bloc de
// Create porte quel identifiant, et comment le rapprocher d'une gare ou d'un
// signal déjà extrait de create_tracks.dat.
//
// # Pourquoi une marge
//
// Les positions de create_tracks.dat désignent parfois le tronçon et non le bloc
// posé à côté : la jointure ouvre donc les chunks voisins, et non le seul chunk
// de la position annoncée. Les écarts mesurés sont dans docs/exploration-maps.md.
package world
