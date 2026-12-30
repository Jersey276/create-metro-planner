// Package sync rebuilds a project file's extracted tables from a save.
//
// # Ce que l'import garantit
//
// Les tables extrait_* sont vidées et reconstruites, les tables saisi_* jamais
// touchées : le rattachement passe par les UUID stables de Create, vérifiés par
// requête. L'import est atomique, donc une sauvegarde illisible laisse le fichier
// projet dans son état antérieur plutôt qu'à moitié reconstruit.
//
// Un extracteur qui n'a pas tourné, faute de son mod ou de ses fichiers, voit ses
// tables PRÉSERVÉES au lieu d'être vidées — sans quoi un fichier déplacé effacerait
// des données qui existent toujours en jeu.
//
// # Ce qu'il produit
//
// Un rapport de changements et, pour tout changement touchant une donnée saisie, un
// conflit. Tant qu'il n'est pas tranché, la donnée saisie est conservée : l'outil ne
// décide pas à la place du joueur.
//
// # Ce qu'il permet de trancher
//
// Resolve enregistre la décision du joueur sur un conflit en attente : garder la
// saisie, la supprimer, ou la rattacher à une autre entité du même type présente
// dans la sauvegarde. Candidates propose ces cibles, les probables en tête, et
// Preview annonce sans rien écrire ce qu'un rattachement reportera et ce qu'il
// abandonnera : la cible garde toujours sa propre saisie.
//
// Voir docs/architecture.md §2.4.
package sync
