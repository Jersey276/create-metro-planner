// Package anvil reads the chunks of a Minecraft region file.
//
// # Pourquoi un paquet à part
//
// Anvil est un format de CONTENEUR : une table d'index, des secteurs, une
// compression par chunk. Le NBT qu'il contient relève de nbt, qui ignore tout
// d'Anvil, et les noms de champs de Create relèvent de reader. Les trois se
// testent séparément.
//
// # Lecture ciblée
//
// Une map de taille réelle pèse plusieurs centaines de méga-octets de region/,
// et l'outil n'a besoin que des chunks où quelque chose est posé. Les positions
// viennent déjà de create_tracks.dat : ouvrir un fichier de région revient donc
// à demander des chunks précis, jamais à tout parcourir.
//
// # Lecture seule
//
// Comme nbt et reader, ce paquet n'expose aucune fonction d'écriture.
package anvil
