// Package sync rebuilds a project file's extracted tables from a save.
//
// # Ce que l'import garantit
//
// Les tables extrait_* sont vidées et reconstruites à chaque import ; les tables
// saisi_* ne sont jamais touchées. C'est possible parce qu'aucune clé étrangère
// ne va de saisi_* vers extrait_* : le rattachement passe par les UUID stables
// de Create, vérifiés par requête.
//
// Un import est atomique : il se joue dans une transaction, et une sauvegarde
// illisible laisse le fichier projet dans son état antérieur plutôt qu'à moitié
// reconstruit.
//
// # Ce qu'il produit
//
// Un rapport de changements — ajouts, modifications, suppressions — et, pour
// tout changement qui touche une donnée saisie, un conflit à résoudre. Tant
// qu'un conflit n'est pas tranché, la donnée saisie est conservée : l'outil ne
// décide pas à la place du joueur.
package sync
