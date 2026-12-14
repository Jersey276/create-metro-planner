// Package world reads the region/ files, in Anvil format.
//
// La lecture est ciblée : les positions viennent de data/, ce qui évite de
// parcourir les 624 Mo de régions de la map principale pour n'en retenir que
// quelques chunks.
package world
