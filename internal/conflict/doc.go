// Package conflict resolves the conflicts an import raises on entered data.
//
// # Ce qu'est un conflit
//
// Un conflit naît quand un import retire de la sauvegarde une entité (quai,
// ligne, train) sur laquelle le joueur avait saisi quelque chose. Une entité
// disparue sans saisie ne fait pas conflit : il n'y a rien à arbitrer, et le
// rapport de changements suffit à la signaler. Tant qu'un conflit est en
// attente, la saisie reste en base : l'outil ne décide pas à la place du joueur.
//
// # Les trois résolutions
//
// Resolve enregistre la décision du joueur. Garder (Kept) ne touche à rien.
// Supprimer (Deleted) efface la saisie de l'entité disparue. Rattacher
// (Reassigned) la reporte sur une autre entité du même type présente dans la
// sauvegarde, puis l'efface de l'entité disparue.
//
// Un rattachement est d'abord planifié : le même plan donne l'aperçu (Preview),
// sans rien écrire, puis s'applique en une seule transaction. La confirmation ne
// peut donc pas annoncer autre chose que ce qui sera fait. Les appartenances se
// cumulent ; un champ à valeur unique reste celui de la cible quand elle en a
// un ; rien de ce que la cible porte n'est effacé. Candidates propose les
// cibles, les probables en tête.
//
// # Une seule liste de tables saisies
//
// La détection, faite par sync à l'import, et la résolution parcourent la même
// liste des colonnes saisies qui désignent une entité (Entered). Une table
// saisie ajoutée plus tard y est détectée, rattachée et supprimée ensemble.
//
// # Dépendances
//
// Ce paquet ne lit que la base du projet, par store : sync l'importe pour la
// détection, ui pour les écrans, sans que l'interface ait à lire la sauvegarde.
package conflict
