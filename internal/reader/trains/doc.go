// Package trains extracts Create trains and their carriages.
//
// Les trains vivent dans le même create_tracks.dat que les voies, sous la clé
// Trains. Les lire dans un extracteur séparé de tracks suit le découpage du lot
// (F4a les voies, F4b les trains) et évite qu'un seul paquet porte les deux.
//
// # Lecture seule
//
// Comme tout internal/reader, ce paquet n'expose aucune écriture.
//
// # Hors périmètre : la capacité
//
// Les places, les emplacements de stockage et les rôles de wagon demandent de
// parcourir Entity/Contraption bloc par bloc — 55 037 blocs sur Midway. C'est le
// travail du lot 2, et la contraption n'est jamais chargée ici.
package trains
