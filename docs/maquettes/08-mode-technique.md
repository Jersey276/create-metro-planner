# 08 — Mode technique (lot 4)

Le plan le décrit comme un **« onglet-interrupteur qui change les options disponibles
dans toutes les vues »**. C'est donc un interrupteur global dans le bandeau, pas un
écran séparé.

```
│ Create Metro Planner    Projet : [Midway ▾]  [Importer]  [x] Mode tech. │
```

## Effet sur chaque vue

| Vue | Hors mode technique | En mode technique |
| --- | --- | --- |
| Panneau latéral | Lignes, trains, réseaux, gares | **+ Cantons, Signaux, Aiguillages** |
| Lignes | Arrêts et temps | **+ longueur utile des quais, cantons traversés** |
| Trains | Capacité, composition | **+ détail du comptage, champs `CEE*` lus** |
| Gares | Commerciales seulement | **+ retournement, point de passage, technique** |
| Carte | Couches électrification, relief | **+ couches cantons, signaux** |
| Flux | Occupation par ligne | **+ occupation canton par canton** |

Le changement est **réversible et sans perte** : c'est un filtre d'affichage, jamais
une modification des données.

## Stations masquées hors mode technique

Les types viennent d'un préfixe dans le nom, réglable par projet et forçable station
par station.

```
┌─────────────────────────────────────────────────────────────────┐
│ Types de stations                                          [✕] │
├─────────────────────────────────────────────────────────────────┤
│  Type              Préfixe   Visible hors mode tech.  Nombre    │
│  ─────────────────────────────────────────────────────────────  │
│  Commerciale       (aucun)   oui                        94      │
│  Retournement      [R]       non, mais comptée           8      │
│  Point de passage  [P]       non                         2      │
│  Technique         [T]       non                         8      │
│  ─────────────────────────────────────────────────────────────  │
│  Les préfixes sont réglables. Une station peut être forcée      │
│  à la main : ce forçage survit aux imports.                     │
└─────────────────────────────────────────────────────────────────┘
```

« non, **mais comptée** » pour le retournement : elle reste dans les temps de parcours
tout en étant masquée. C'est précisément le genre de subtilité qu'une interface doit
afficher, sous peine de faire douter des temps calculés.

## Cantons — pagination (point I-02)

Le seul tableau volumineux de l'outil : **3 334 cantons** sur Midway. Il s'ouvre dans
le volet détail, qui dispose de toute la largeur.

```
┌─────────────────────────────────────────────────────────────────┐
│ Cantons                                                    [✕] │
├─────────────────────────────────────────────────────────────────┤
│  Filtrer  [............]  Ligne [Toutes ▾]  [x] Partagés seuls  │
│  ─────────────────────────────────────────────────────────────  │
│  Canton    Longueur   Lignes        Signaux   Occupation        │
│  ─────────────────────────────────────────────────────────────  │
│  1042      120 bl.    ■A ■C ■D         2      ████████░░ 78 % ⚠ │
│  1043       84 bl.    ■A ■C            1      ██████░░░░ 61 %   │
│  1044       52 bl.    ■A               1      ███░░░░░░░ 32 %   │
│  …                                                              │
│  ─────────────────────────────────────────────────────────────  │
│  1 à 50 sur 3 334          [‹ Préc.]  [Suiv. ›]                 │
└─────────────────────────────────────────────────────────────────┘
```

**Filtrage d'abord, pagination ensuite.** Parcourir 67 pages n'a pas de sens : ce qu'on
cherche, ce sont les cantons partagés ou saturés. Le filtre « Partagés seuls » est donc
plus utile que la navigation page à page, qui reste disponible en dernier recours.

Le tri par occupation met en tête ce qui contraint le réseau, ce qui rejoint
directement l'optimiseur du lot 6.

## Infrastructure sur la carte

En mode technique, la vue géographique gagne deux couches :

```
│ Couches : [x] Électrification [x] Cantons [x] Signaux [x] Relief │
│                                                                  │
│        ╫──────┼──────╫──────┼──────╫                             │
│        ▲      ▲      ▲                                           │
│     signal  limite signal                                        │
│            de canton                                             │
```

## Équipements des stations

Le plan prévoit de les chercher dans une zone réglable autour de chaque station, mais
F1 a montré que **les escalators et les points de vente ne sont pas forcément rattachés
à une gare** : ils peuvent être posés n'importe où (lacune L-10). La recherche par
proximité produirait donc des faux positifs.

La maquette prévoit la place, et affiche la réserve plutôt que de la masquer :

```
│  ÉQUIPEMENTS — Hermes                                           │
│  ─────────────────────────────────────────────────────────────  │
│  Afficheurs de quai        12   rattachés par le filtre Navigator│
│  Escalators                 4   ⚠ rattachés par proximité (25 bl.)│
│  Points de vente            2   ⚠ rattachés par proximité        │
│                                                                 │
│  ⚠ Le rattachement par proximité peut inclure des équipements    │
│    n'appartenant pas à la gare. Critère à trancher au lot 4.    │
```

Les afficheurs, eux, portent un champ `Filter` qui nomme la gare : leur rattachement
est **certain**, et la maquette distingue les deux cas au lieu de les présenter
pareillement.
