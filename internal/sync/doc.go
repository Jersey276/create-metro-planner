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
// # Ce qu'il laisse à trancher
//
// La résolution des conflits vit dans le paquet conflict, qui ne lit que la base
// du projet. La détection parcourt sa liste des tables saisies (conflict.Entered) :
// ce qui lève un conflit est aussi ce qu'un rattachement reporte ou qu'une
// suppression efface.
//
// Voir docs/architecture.md §2.4.
package sync
