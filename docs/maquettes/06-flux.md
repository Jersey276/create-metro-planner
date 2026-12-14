# 06 — Flux et optimiseur (lot 6)

Toutes les sorties de ce lot sont des **recommandations** que le joueur applique en
jeu. L'interface ne doit jamais laisser croire qu'elle a modifié quoi que ce soit.

## Occupation du réseau

```
┌─────────────────────────────────────────────────────────────────┐
│ Flux — réseau Métro                                        [✕] │
├─────────────────────────────────────────────────────────────────┤
│  Ligne   Rames  Intervalle  Capacité/h  Occupation              │
│  ─────────────────────────────────────────────────────────────  │
│  ■ A       4      1:03        183       ████████░░  78 %        │
│  ■ C       3      1:24        137       ██████░░░░  61 %        │
│  ■ B       2      2:10         66       ███░░░░░░░  32 %        │
│  ■ D       2      2:45         52       ██░░░░░░░░  24 %        │
│  ─────────────────────────────────────────────────────────────  │
│                                                                 │
│  ⚠ 2 goulets d'étranglement   [Voir]                            │
└─────────────────────────────────────────────────────────────────┘
```

**Capacité/h** = capacité par trajet × trajets par heure, la métrique du plan.

## Goulets d'étranglement

```
│  ⚠ Canton 1042 — entre Hermes et Beaumarché                     │
│    Partagé par ■ A, ■ C, ■ D · 9 passages/h · libération 38 s   │
│    C'est ce canton qui fixe l'intervalle minimal de la ligne A. │
│    [Voir sur la carte]                                          │
```

La phrase d'explication compte autant que le chiffre : un canton signalé sans dire
*pourquoi* il contraint oblige à refaire le raisonnement.

## Optimiseur de ligne

```
┌─────────────────────────────────────────────────────────────────┐
│ Optimiser la ligne A                                       [✕] │
├─────────────────────────────────────────────────────────────────┤
│  Situation actuelle         4 rames · intervalle 1:03           │
│  Maximum théorique          6 rames · intervalle 0:42           │
│                             = tour complet ÷ intervalle minimal │
│                                                                 │
│  RECOMMANDATIONS                                                │
│  ─────────────────────────────────────────────────────────────  │
│  1. Ajouter 2 rames                            gain : +91 pl./h │
│  2. Ajouter un signal en x=412 y=72 z=-88      gain : −6 s      │
│     Le canton 1042 est trop long : le scinder libère la voie    │
│     plus tôt.                                                   │
│  3. Réduire l'arrêt de Patrick Park à 15 s     gain : −5 s      │
│  ─────────────────────────────────────────────────────────────  │
│                                                                 │
│  Ces actions sont à réaliser en jeu. L'outil ne modifie pas la  │
│  map.                                                            │
│                                                   [Copier]      │
└─────────────────────────────────────────────────────────────────┘
```

Deux choix :

- **Les coordonnées des signaux à ajouter sont données telles quelles**, avec `[Copier]`,
  parce que le joueur va les saisir en jeu.
- **Chaque recommandation porte son gain** : sans cela, impossible d'arbitrer entre
  poser un signal et ajouter une rame.
