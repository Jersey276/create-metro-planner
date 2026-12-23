// Package world joins the save's data/ records to the blocks placed in region/.
//
// Le format de région relève de anvil ; ce paquet sait seulement quel bloc de
// Create porte quel identifiant.
//
// # Pourquoi une marge
//
// Les positions de create_tracks.dat désignent parfois le tronçon et non le bloc
// posé à côté : la jointure ouvre donc les chunks voisins, et non le seul chunk de
// la position annoncée.
//
// Voir docs/exploration-maps.md.
package world
