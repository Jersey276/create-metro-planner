// Package store owns the SQLite project file: one per map.
//
// SQLite est utilisé en Go pur (modernc.org/sqlite) pour respecter l'interdiction
// du cgo et garder la compilation croisée simple.
//
// # Invariant à préserver
//
// Aucune table saisi_* ne porte de clé étrangère vers une table extrait_*. Avec
// ON DELETE CASCADE, un réimport détruirait les données saisies ; avec RESTRICT,
// il ne pourrait plus régénérer les tables extraites. Le rattachement est donc
// vérifié par requête, et une donnée orpheline devient un conflit plutôt que de
// disparaître en silence.
//
// Voir docs/modele-donnees.md et schema.sql, embarqué dans ce paquet. Il y vit
// parce qu'une directive d'embarquement ne peut pas remonter hors du dossier de
// son paquet, et que l'exécutable doit porter son schéma.
package store
