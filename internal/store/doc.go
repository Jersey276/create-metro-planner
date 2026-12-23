// Package store owns the SQLite project file: one per map.
//
// # Invariant à préserver
//
// Aucune table saisi_* ne porte de clé étrangère vers une table extrait_*. Avec
// ON DELETE CASCADE un réimport détruirait les données saisies ; avec RESTRICT il
// ne pourrait plus régénérer les tables extraites. Le rattachement passe donc par
// requête, et TestNoForeignKeyFromSaisiToExtrait l'impose.
//
// schema.sql vit dans ce paquet parce qu'une directive d'embarquement ne remonte
// pas hors du dossier de son paquet.
//
// Voir docs/architecture.md §2.4 et docs/modele-donnees.md.
package store
