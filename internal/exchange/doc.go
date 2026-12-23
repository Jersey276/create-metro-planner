// Package exchange reads and writes the player's entered data as YAML.
//
// Le fichier d'échange n'est pas une copie des tables : il est fait pour être lu
// et corrigé à la main, et sa forme suit ce qu'un joueur a en tête plutôt que le
// découpage relationnel. Deux conséquences.
//
// Les identifiants numériques n'y figurent pas. Un réseau se désigne par son nom,
// qui est unique en base ; ses règles et ses gares sont imbriquées sous lui, au
// lieu de porter un network_id qu'il faudrait tenir à jour soi-même. Les clés
// techniques sont reconstruites au réimport.
//
// Les UUID, eux, restent : ils désignent des objets de la sauvegarde, que l'outil
// ne nomme pas et ne peut pas inventer. Un commentaire YAML à côté donne le nom
// lisible, puisque le format en accepte — c'est la raison du choix de YAML.
//
// SQLite demeure la source de vérité. Le réimport est toujours explicite, jamais
// déclenché par une lecture, et n'applique rien tant que le fichier entier n'est
// pas validé.
package exchange
