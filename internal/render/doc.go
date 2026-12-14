// Package render produces the output files and the map layout.
//
// Les fichiers vont dans un dossier de sortie distinct de la map, jamais dans la
// sauvegarde : PNG d'aperçu, datapack et resource pack du Tableau Minecraft.
//
// Il porte aussi la mise en plan qui alimente la carte interactive de ui (écart
// E-07) : la schématisation en segments à 0°, 45° ou 90° et le placement des
// lignes parallèles. Cette géométrie est calculée ici, et non en JavaScript,
// parce qu'elle est testable et surtout partagée entre le PNG, le Tableau
// Minecraft et la vue à l'écran, qui doivent montrer le même plan.
package render
