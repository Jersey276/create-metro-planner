# 04 — Réseaux et règles (lot 3)

## Liste des réseaux

```
│ ▾ RÉSEAUX                   (3) │
│   ● Métro        6 lignes  ⚠ 2  │
│   ● Intercité    3 lignes       │
│   ● Fret         1 ligne   ⚠ 1  │
│   [+ Nouveau réseau]            │
```

Le compteur `⚠ n` donne le nombre de règles non respectées. C'est l'information que
l'on cherche en ouvrant cet écran.

## Fiche d'un réseau

```
┌─────────────────────────────────────────────────────────────────┐
│ ● Métro                                                    [✕] │
├─────────────────────────────────────────────────────────────────┤
│  Nom     [Métro...............]   Couleur  [● #0055A4]          │
│                                                                 │
│  6 lignes · 48 gares · 22 trains                                │
│                                                                 │
│  RÈGLES                                          [+ Ajouter]    │
│  ─────────────────────────────────────────────────────────────  │
│  Stations                                                       │
│   [x] Longueur de quai minimale      32 blocs   avertissement   │
│   [x] Train plus long que le quai               erreur      ⚠ 2 │
│  Rails                                                          │
│   [x] Écartement imposé              standard   erreur          │
│   [ ] Électrification requise        3e rail    avertissement   │
│  Correspondances                                                │
│   [x] Temps de correspondance min.   60 s       info            │
│  ─────────────────────────────────────────────────────────────  │
│                                                                 │
│  [Voir les 2 signalements]                                      │
└─────────────────────────────────────────────────────────────────┘
```

Les règles sont groupées par les **trois familles du plan** — stations, rails,
correspondances — et chacune porte son niveau de signalement. Une règle se désactive
sans se supprimer, car on veut souvent la réactiver plus tard.

## Signalements

```
┌─────────────────────────────────────────────────────────────────┐
│ Métro — signalements                                       [✕] │
├─────────────────────────────────────────────────────────────────┤
│  ⚠ ERREUR   Train plus long que le quai                         │
│    Rame longue (64 blocs) · Beaumarché quai A (48 blocs)         │
│    [Voir le train]  [Voir la gare]  [Voir sur la carte]          │
│                                                                 │
│  ⚠ ERREUR   Train plus long que le quai                         │
│    Rame longue (64 blocs) · Patrick Park S (52 blocs)            │
│    [Voir le train]  [Voir la gare]  [Voir sur la carte]          │
│  ─────────────────────────────────────────────────────────────  │
│  Un signalement n'est jamais bloquant : la décision reste au     │
│  joueur, l'outil ne fait que constater.                         │
└─────────────────────────────────────────────────────────────────┘
```

La phrase de pied n'est pas décorative : le plan insiste sur ce point, et une interface
qui affiche « ERREUR » sans le préciser pousse à corriger ce qui est peut-être
volontaire.

Chaque signalement mène **à l'objet concerné**, dans les trois vues utiles. Un
signalement sans chemin vers sa cause oblige à le rechercher à la main.

## Gares partagées

Une gare peut appartenir à plusieurs réseaux (gare nationale ou intermodale), et
plusieurs réseaux peuvent partager les mêmes voies. La fiche d'une gare le montre :

```
│ Hermes — quai DB                                                │
│  Réseaux : ● Métro  ● Intercité                                 │
```
