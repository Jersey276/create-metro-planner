// Package trains extracts Create trains and their carriages.
//
// Les trains vivent dans le même create_tracks.dat que les voies, sous la clé
// Trains. Leur horaire est relevé tel quel, entrée par entrée : en déduire les
// lignes est le travail d'analysis.DeriveLines, qui a besoin des gares et des
// lignes de Navigator.
//
// # Hors périmètre : la capacité
//
// Les places, les emplacements de stockage et les rôles de wagon demandent de
// parcourir Entity/Contraption bloc par bloc : la contraption n'est jamais chargée
// ici, et ces champs restent vides jusqu'au lot 2.
//
// Voir docs/architecture.md §2.3.
package trains
