// Package ui serves the local web interface.
//
// # Règle de dépendance
//
// Ce paquet ne lit que store et analysis, jamais la sauvegarde : il n'importe ni
// nbt ni reader. TestUIDoesNotReadSaves l'impose.
//
// Voir docs/architecture.md §2.7 et docs/choix-interface.md.
package ui
