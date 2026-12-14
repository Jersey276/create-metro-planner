// Package model holds the domain types shared by every other package.
//
// C'est le socle de l'architecture : il ne dépend de rien, et tous les autres
// modules convergent vers lui. `reader` le remplit, `store` le persiste,
// `analysis` le calcule, `ui` l'affiche. Changer de format de sauvegarde ou
// d'interface ne doit pas le toucher.
//
// Voir docs/architecture.md.
package model
