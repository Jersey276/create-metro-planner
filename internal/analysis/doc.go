// Package analysis holds every computation, with no input/output at all.
//
// Des fonctions pures, donc testables sur des modèles construits en mémoire,
// sans sauvegarde ni base de données. C'est ce module qui portera les calculs
// les plus délicats des lots 6 et 7.
//
// Il couvre notamment la déduction des lignes depuis les horaires quand
// Navigator ne les fournit pas (écart E-04), et la priorité de la mesure
// Navigator sur l'estimation géométrique (écart E-05).
package analysis
