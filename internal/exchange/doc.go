// Package exchange reads and writes the player's entered data as YAML.
//
// Le fichier d'échange est fait pour être lu et corrigé à la main : sa forme suit
// ce qu'un joueur a en tête, pas le découpage relationnel. Un réseau s'y désigne
// par son nom, et ce qui en dépend est imbriqué sous lui ; les clés techniques sont
// reconstruites au réimport. Les UUID, eux, restent — ils désignent des objets de
// la sauvegarde, qu'un commentaire YAML voisin rend lisibles.
//
// SQLite demeure la source de vérité. Le réimport est toujours explicite, jamais
// déclenché par une lecture, et n'applique rien tant que le fichier entier n'est pas
// validé.
//
// Voir docs/architecture.md §2.4 et docs/modele-donnees.md.
package exchange
