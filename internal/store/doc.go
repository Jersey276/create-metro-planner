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
// Voir docs/modele-donnees.md et docs/schema/schema.sql.
package store
