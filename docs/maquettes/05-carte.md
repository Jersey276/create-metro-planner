# 05 — Carte interactive, deux vues (lots 4 et 5)

Écart **E-07**. La carte est permanente dans la structure retenue : elle n'est pas un
onglet qu'on ouvre, c'est le fond de l'écran.

## Vue schématique

Pour lire le réseau : lignes, correspondances, dessertes. La géométrie est **déformée**
— segments à 0°, 45° ou 90°, lignes parallèles côte à côte sur les tronçons partagés.

```
┌──────────────────────────────────────────────────────────────────┐
│                                                                  │
│                       ╭──────────╮                               │
│              ━━━━━━━━━┫  Hermes  ┣━━━━━━━━━━━━━━┓                │
│              ┃        ╰────┬─────╯              ┃                │
│              ┃             ┃                     ╲               │
│              ┃             ┃                      ◉ Kalington    │
│              ◉━━━━━━━━━━━━━◉━━━━━━━━━━━◉          ╱              │
│         Beaumarché     Patrick     Admin Off.    ╱               │
│                           ┃                     ◉                │
│                           ┃                 Roverside            │
│                           ◉ Earlington                           │
│                                                                  │
│  ◉ gare   ⬤ correspondance   ━ ligne                             │
├──────────────────────────────────────────────────────────────────┤
│ ◉ schématique   ○ géographique          [⤢ plein écran]  [− +]   │
└──────────────────────────────────────────────────────────────────┘
```

Interactions : **survol** d'un tronçon → ses lignes et sa longueur ; **clic** sur une
gare → sa fiche ; zoom et déplacement.

## Vue géographique

Aux **vraies coordonnées**. Elle porte ce qui n'a de sens qu'en place réelle, et que la
vue schématique ne peut pas montrer puisqu'elle déforme la géométrie.

```
┌──────────────────────────────────────────────────────────────────┐
│                                                      N ↑         │
│         ·  ·  ╭╌╌╌╌╌╌╌╌╮                                         │
│       ╱       ╎ Hermes ╎      ══════════════╗                    │
│      ╱    ════╎  y=72  ╎══════              ║                    │
│     ╱         ╰╌╌╌╌╌╌╌╌╯          ░░░░░░░░░░╫░░░░                │
│    ◉ Roverside                               ║    ◉ Kalington    │
│    y=64                 ◉ Patrick            ║      y=96         │
│                          y=63     ──────────╯                    │
│                                                                  │
│  ══ viaduc    ── au sol    ░░ souterrain    ╌╌ gare              │
│  Électrifié : trait épais                                        │
├──────────────────────────────────────────────────────────────────┤
│ ○ schématique   ◉ géographique          [⤢ plein écran]  [− +]   │
│ Couches : [x] Électrification [ ] Cantons [ ] Signaux [x] Relief │
└──────────────────────────────────────────────────────────────────┘
```

Les **couches** sont propres à cette vue : électrification, cantons, signaux, relief.
Elles s'empilent, ce qui évite un sélecteur de « mode de carte » supplémentaire.

Hors mode technique, seules les couches intelligibles au joueur sont proposées ;
cantons et signaux n'apparaissent qu'en mode technique.

## Pourquoi deux vues et pas une option

| | Schématique | Géographique |
| --- | --- | --- |
| Géométrie | déformée volontairement | positions réelles |
| Lecture du réseau | **bonne** | médiocre : les lignes se superposent |
| Altitude, pentes, viaducs | **impossible** | bonne |
| Électrification par tronçon | approximative | exacte |
| Sert à produire | PNG et Tableau Minecraft (lot 5) | rien, c'est un outil d'analyse |

La vue schématique déforme la géométrie **par construction** : elle ne peut donc pas
porter des données qui dépendent des positions réelles. C'est ce qui rend la seconde
vue nécessaire, et non optionnelle comme le plan le laissait entendre initialement.

## Sélection

Sélectionner une ligne dans le panneau latéral la met en valeur et **atténue** les
autres, au lieu de les masquer : on perd sinon le contexte des correspondances.

```
│              ━━━━━━━━━┫  Hermes  ┣━━━━━━━━━━━━━━┓     ← ligne A  │
│              ┊        ╰────┬─────╯              ┊     ← atténuées│
```

## Export (lot 5)

Les fichiers sont produits depuis la vue schématique, puisque c'est elle qui porte la
mise en plan :

```
┌─────────────────────────────────────────────────────────────────┐
│ Exporter le plan                                           [✕] │
├─────────────────────────────────────────────────────────────────┤
│  Sélection   Réseau [Métro ▾]   Lignes [6 sur 10 ▾]             │
│  Stations    [x] Commerciales  [ ] Techniques  [ ] Retournement  │
│                                                                 │
│  ○ PNG d'aperçu          grand format, noms et légende          │
│  ● Tableau Minecraft     taille [auto (4×5) ▾]   [32 px ▾]      │
│                                                                 │
│  Produit un datapack et un resource pack à installer, puis une  │
│  commande /give. Écrit dans le dossier de sortie, jamais dans   │
│  la map.                                                        │
│                                                                 │
│                                   [Annuler]  [Exporter]         │
└─────────────────────────────────────────────────────────────────┘
```

La dernière phrase est là délibérément : c'est le seul écran qui écrit des fichiers, et
le joueur doit voir qu'ils ne vont pas dans sa sauvegarde.
