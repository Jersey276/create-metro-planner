# 02 — Lignes et horaires (lot 2)

C'est le lot prioritaire du plan, donc l'écran le plus important.

## Liste des lignes

Elle vit dans le panneau latéral, et sert en même temps de filtre pour la carte.

```
│ ▾ LIGNES                   (10) │
│   ■ A              15 arrêts ✓  │
│   ■ C              14 arrêts ✓  │
│   ■ B              12 arrêts ✓  │
│   ■ D              12 arrêts ✓  │
│   ■ E              10 arrêts ✓  │
│   ■ G               4 arrêts ✓  │
│   ◧ F (sens 1)      4 arrêts ✓  │
│   ◧ F (sens 2)      3 arrêts ✓  │
│   □ sans nom       10  hist. ⚠  │
│   □ sans nom       10  hist. ⚠  │
│   [+ Nouvelle ligne]            │
```

- `■` couleur connue, lue ou saisie · `□` aucune couleur · `◧` plusieurs lignes au même nom
- `✓` origine Navigator · pas de marque : déduite d'un horaire
- `hist.` ligne absente des horaires mais présente au journal (D-05)

Le dédoublement de F apparaît tel quel : l'outil montre l'état réel de la map, il ne
corrige pas en silence ce que le joueur n'a pas encore refondu.

## Fiche d'une ligne

```
┌─────────────────────────────────────────────────────────────────┐
│ ■ Ligne A                                                  [✕] │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  Nom affiché  [Line A.............]  ← lu de Navigator          │
│  Couleur      [■ #FF0000]            ← lue de Navigator         │
│  Réseau       [Métro ▾]                                         │
│                                                                 │
│  Origine      Navigator          Statut   active                │
│  Identifiant  3e646a4f-…         (jointure des données saisies) │
│                                                                 │
│  15 arrêts · 4 trains · tour complet 4 min 12 · cyclique        │
│                                                                 │
│  [Voir l'horaire]  [Voir sur la carte]  [Trains de la ligne]    │
└─────────────────────────────────────────────────────────────────┘
```

**Nom et couleur sont lus quand Navigator les porte, saisis sinon**, et l'interface dit
de quelle origine ils viennent (lacunes L-01 et L-03, révisées le 15/12/2026). Pour une
ligne déduite des horaires Create ou saisie à la main, les champs restent à remplir et
la mention devient « saisi, absent de la map ». Sans cette distinction, le joueur ne
saurait pas ce qu'il peut écraser.

## Horaire — volet détail

```
│ ■ Ligne A — horaire                                        [✕] │
├─────────────────────────────────────────────────────────────────┤
│  #   Gare                   Arrêt    Parcours      Cumul        │
│  ─────────────────────────────────────────────────────────────  │
│  1   Hermes — quai DB        20 s    —             0:00         │
│  2   Beaumarché              20 s    54 s  mesuré  0:54         │
│  3   Patrick Park S           —      48 s  mesuré  1:42         │
│       ↑ point de passage, traversé sans arrêt                   │
│  4   Kalington — quai C      20 s    61 s  estimé ⚠ 2:43        │
│  5   Hermes — quai DB        —       49 s  mesuré  3:32         │
│  ─────────────────────────────────────────────────────────────  │
│  Tour complet : 4 min 12 · Cyclique : oui                       │
│                                                                 │
│  ⚠ 1 temps estimé : Navigator n'a pas encore mesuré ce trajet   │
└─────────────────────────────────────────────────────────────────┘
```

Trois choix d'affichage, chacun motivé :

1. **`mesuré` / `estimé` sur chaque ligne**, pas seulement en pied de tableau. Un temps
   observé en jeu et une estimation géométrique ne se valent pas (écart E-05), et le
   joueur doit savoir lequel il regarde avant d'en tirer une conclusion.
2. **Le point de passage est annoté sous la ligne**, pas signalé par une colonne de
   plus : c'est une exception, pas un attribut à comparer. Il est traversé sans arrêt,
   donc sans temps d'arrêt — cohérent avec l'attribut porté par le couple
   (ligne, station). Le critère de lecture est l'instruction
   `railways:waypoint_destination` (relevé du 14/12/2026).
3. **Le cumul** est affiché parce que c'est ce qu'on cherche en pratique : savoir quand
   un train passe quelque part, pas additionner de tête.

## Incohérences

Le lot 2 prévoit de détecter gare introuvable et horaire qui boucle mal. Elles
s'affichent dans l'horaire, à leur place, et non dans une liste séparée :

```
│  7   « Vieux Terminus »       20 s    —            ⚠ gare introuvable │
│       L'horaire cite une gare absente de la map. [Rattacher…]         │
```

La destination brute est conservée (c'est ce que porte le modèle), ce qui permet de
proposer un rattachement au lieu de perdre l'arrêt.

## Horaires par gare

Le plan demande « horaires affichés par ligne **et par gare** ». La fiche d'une gare
porte donc la vue symétrique :

```
│ Hermes — quai DB                                           [✕] │
├─────────────────────────────────────────────────────────────────┤
│  Ligne    Direction            Arrêt    Passages/h              │
│  ─────────────────────────────────────────────────────────────  │
│  ■ A      Kalington             20 s    4                       │
│  ■ C      Beaumarché            20 s    3                       │
│  ■ D      Patrick Park          20 s    2                       │
│  ─────────────────────────────────────────────────────────────  │
│  3 lignes · 9 passages par heure                                │
```
