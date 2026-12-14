# Maquettes de l'interface

Livrable de la fonctionnalité **F5** du [lot 0](../lots/lot-0.md) · 14/12/2026

Niveau de détail : **structure et navigation, pas de finition graphique**. Ces
maquettes fixent ce que chaque écran contient et comment on y circule, pas son
apparence définitive.

Technologie : interface web locale (décision **D-02**).

## Structure retenue

**Carte au centre, panneau latéral** — choisi par Tristan le 14/12/2026, parmi trois
structures proposées. L'outil sert à planifier un réseau dans l'espace : la carte est
donc permanente plutôt que reléguée à un onglet.

| Zone | Rôle |
| --- | --- |
| Bandeau | Projet courant, import, interrupteur du mode technique |
| Panneau latéral | Navigation et **filtrage** : lignes, trains, réseaux, gares |
| Carte | Toujours visible, deux vues (schématique et géographique) |
| **Volet détail** | S'ouvre par-dessus la carte pour les tableaux denses |

### Le volet détail résout le défaut de cette structure

Une structure centrée carte a un inconvénient réel, signalé avant le choix : les
tableaux denses y sont à l'étroit. Or l'outil en comporte deux — les horaires d'une
ligne (lot 2) et les 3 334 cantons en mode technique (lot 4).

Le volet détail s'ouvre **en pleine largeur par-dessus la carte**, sur demande, et se
referme. Les tableaux denses y disposent donc de toute la place, sans sacrifier la
permanence de la carte. C'est ce qui rend la structure retenue tenable pour les lots 2
et 4.

## Index des maquettes

| Écran | Fichier | Lot concerné |
| --- | --- | --- |
| Vue d'ensemble et navigation | [`01-structure.md`](01-structure.md) | — |
| Lignes et horaires | [`02-lignes.md`](02-lignes.md) | 2 |
| Trains et compositions | [`03-trains.md`](03-trains.md) | 2 |
| Réseaux et règles | [`04-reseaux.md`](04-reseaux.md) | 3 |
| Carte : deux vues | [`05-carte.md`](05-carte.md) | 4 et 5 |
| Flux et optimiseur | [`06-flux.md`](06-flux.md) | 6 |
| Import et rapport de changements | [`07-import.md`](07-import.md) | 1 |
| Mode technique | [`08-mode-technique.md`](08-mode-technique.md) | 4 |

## Conventions de lecture

Les maquettes sont en texte, pour rester lisibles dans un diff et ne pas figer une
apparence trop tôt.

```
[bouton]        un bouton
[champ....]     une saisie
▾               une liste déroulante
■ □             couleur de ligne : pleine = saisie, vide = absente
⚠               un signalement
▸ ▾             un panneau replié ou déplié
```
