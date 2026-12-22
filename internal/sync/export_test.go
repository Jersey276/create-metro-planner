package sync

// ActiveMods expose activeMods au test externe : le tri des états est une règle
// du domaine (D-13), pas un détail d'implémentation, et l'éprouver par une vraie
// sauvegarde demanderait une map par état.
var ActiveMods = activeMods
