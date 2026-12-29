// Package window shows the interface in an application window.
//
// La fenêtre affiche les pages servies par un http.Handler, appelé en mémoire :
// aucun port n'est ouvert, aucun navigateur n'est lancé.
//
// # Une implémentation par système, sans cgo
//
// Sous Windows, Wails pilote WebView2 en Go pur. Il ne fonctionne que compilé
// avec les étiquettes desktop et production ; sans elles, Run le dit au lieu
// d'échouer dans Wails.
//
// Sous Linux, GTK 3 et WebKit2GTK 4.1 sont chargés à l'exécution par purego,
// et les requêtes de la page passent par un schéma d'URI « app » que WebKit
// confie à un callback Go. Si ces bibliothèques manquent, Run rend
// ErrWebKitMissing, qui donne la commande d'installation.
//
// Voir l'écart E-18 du lot 2.
package window
