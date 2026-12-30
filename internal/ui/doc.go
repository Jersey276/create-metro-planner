// Package ui serves the interface's pages and JSON API, as an http.Handler.
//
// Rien n'écoute sur le réseau : la fenêtre de l'application (paquet window)
// appelle le handler en mémoire.
//
// # Règle de dépendance
//
// Ce paquet ne lit que la base du projet (store, conflict, analysis), jamais la
// sauvegarde : il n'importe ni nbt ni reader, même indirectement par sync.
// TestUIDoesNotReadSaves l'impose.
//
// L'import, qu'il faut pourtant lancer depuis l'interface, lui est donc fourni
// par la commande sous la forme de l'interface Saves : trouver les sauvegardes,
// en détecter les mods, les importer dans un fichier projet. La résolution des
// conflits, qui ne lit que la base, est appelée directement dans conflict.
//
// # Projets
//
// Un projet est un fichier par map, nommé d'après le dossier de la sauvegarde,
// dans un dossier de projets (store.Folder). Un seul est ouvert à la fois ; un
// import tient le projet jusqu'à sa fin, et un second import est refusé.
//
// # API
//
// Une API JSON sous /api/, sans mise en forme côté Go ; la page, sans cadriciel,
// est embarquée depuis web/.
//
// Voir docs/architecture.md §2.7.
package ui
