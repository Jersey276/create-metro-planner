// Package ui serves the local web interface.
//
// Technologie fixée par la décision D-02 : serveur HTTP sur 127.0.0.1,
// ressources embarquées par embed.FS, navigateur du système comme afficheur.
// Sans cadriciel JavaScript ni étape de construction front — le dépôt reste un
// projet Go pur.
//
// # Règle de dépendance
//
// Ce paquet ne lit que store et analysis, jamais la sauvegarde : il n'importe ni
// nbt ni reader. C'est ce qui le rend remplaçable sans toucher au reste.
package ui
