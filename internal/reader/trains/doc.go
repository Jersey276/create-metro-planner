// Package trains extracts Create trains and their carriages.
//
// Les trains vivent dans le même create_tracks.dat que les voies, sous la clé
// Trains. Leur horaire est relevé tel quel, entrée par entrée : en déduire les
// lignes est le travail d'analysis.DeriveLines, qui a besoin des gares et des
// lignes de Navigator.
//
// # Capacité et conduite
//
// Chaque wagon porte sa structure de blocs dans Entity/Contraption. L'extracteur
// y compte les places, une par bloc-siège (sièges Create et banquettes Create:
// Interiors, les blocs Copycats+ étant ignorés), et les emplacements de stockage
// des conteneurs que Create emporte sur un train. Il y lit aussi les commandes de
// conduite (FrontControls, BackControls) et le blaze burner conducteur
// (FrontBlazeConductor, BackBlazeConductor), qui fait la conduite automatique du
// train.
//
// Le rôle des wagons n'est pas lu ici : c'est une déduction, faite par
// analysis.DeduceRoles à partir de ces relevés.
//
// Voir docs/architecture.md §2.3.
package trains
