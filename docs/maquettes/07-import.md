# 07 — Import et rapport de changements (lot 1)

## Choisir une map

```
┌─────────────────────────────────────────────────────────────────┐
│ Importer une map                                           [✕] │
├─────────────────────────────────────────────────────────────────┤
│  Sauvegarde  [C:\...\.minecraft\saves\Midway........] [Parcourir]│
│                                                                 │
│  ✓ Sauvegarde Create reconnue · Minecraft 1.21.1 · 28 mods      │
│                                                                 │
│  MODS DÉTECTÉS                                                  │
│  ─────────────────────────────────────────────────────────────  │
│  ● Create 6.0.10                          actif                 │
│  ● Railways Navigator                     actif — 10 lignes     │
│  ● Steam 'n' Rails                        actif — 4 matériaux   │
│  ● Electro Energetics                     actif — 4 140 appar.  │
│  ○ Numismatics                            déclaré, aucun tarif  │
│  ● Interiors                              actif                 │
│  ─────────────────────────────────────────────────────────────  │
│                                                                 │
│  La map est ouverte en lecture seule. Aucun fichier n'est       │
│  modifié.                                                        │
│                                        [Annuler]  [Importer]    │
└─────────────────────────────────────────────────────────────────┘
```

Les mods sont affichés **avec ce qui a permis de trancher** (« 10 lignes »,
« aucun tarif ») et non par un simple voyant. C'est la décision D-03 : un mod déclaré
sans données est un état normal, et l'afficher ainsi évite de le prendre pour une
lecture ratée.

## Pendant l'import

```
│  Import en cours…                                               │
│  ████████████████░░░░░░░░  Lecture des blocs (3 de 7 régions)   │
│                                                                 │
│  ✓ Réseau de voies      22 graphes · 113 gares                  │
│  ✓ Lignes               10 actives · 2 historiques              │
│  ✓ Trains               38 · 190 wagons                         │
│  ▸ Blocs du monde       régions utiles seulement                │
```

« Régions utiles seulement » est affiché parce que la lecture est **ciblée** : sans
cette mention, un import rapide sur une map de 624 Mo paraîtrait incomplet.

## Rapport de changements

```
┌─────────────────────────────────────────────────────────────────┐
│ Import terminé — 14/12/2026 10:42                          [✕] │
├─────────────────────────────────────────────────────────────────┤
│  CHANGEMENTS                                                    │
│  ─────────────────────────────────────────────────────────────  │
│  + 3 gares ajoutées                                   [Détail]  │
│  ~ 1 ligne modifiée (parcours)                        [Détail]  │
│  − 1 gare supprimée                                   [Détail]  │
│                                                                 │
│  ⚠ 2 CONFLITS À RÉSOUDRE                                        │
│  ─────────────────────────────────────────────────────────────  │
│  La gare « Vieux Terminus » a disparu de la map, mais elle      │
│  porte un type forcé (technique) que vous aviez saisi.          │
│       ○ Garder la donnée    ● Rattacher à…  [Nouveau Term. ▾]   │
│       ○ Supprimer                                               │
│                                                                 │
│  La ligne D a changé de parcours. Son nom « D » et sa couleur   │
│  sont conservés : ils sont rattachés à l'identifiant.           │
│       ● Garder    ○ Supprimer                                   │
│  ─────────────────────────────────────────────────────────────  │
│  Tant qu'un conflit n'est pas résolu, la donnée saisie est      │
│  conservée.                                                      │
│                                          [Résoudre plus tard]   │
└─────────────────────────────────────────────────────────────────┘
```

Trois principes appliqués ici :

1. **Le conflit explique ce qui est en jeu** (« un type forcé que vous aviez saisi »),
   pas seulement ce qui a changé. C'est ce qui permet de choisir.
2. **Les trois résolutions du modèle** sont offertes telles quelles : garder,
   rattacher, supprimer.
3. **« Résoudre plus tard » est possible.** Le modèle conserve la donnée tant que le
   conflit est `pending` : forcer une décision immédiate ferait trancher à l'aveugle.

## Export des données saisies (décision D-04)

```
┌─────────────────────────────────────────────────────────────────┐
│ Données saisies                                            [✕] │
├─────────────────────────────────────────────────────────────────┤
│  [Exporter en YAML]     noms et couleurs, réseaux, règles,      │
│                         types de stations, compositions          │
│                                                                 │
│  [Réimporter un fichier…]                                       │
│                                                                 │
│  Dernier export : 14/12/2026 10:50 · projet-midway.yaml         │
└─────────────────────────────────────────────────────────────────┘
```

En cas de fichier invalide, les anomalies sont listées **avec leur emplacement** :

```
│  ⚠ Le fichier n'a pas été appliqué — 2 anomalies                │
│    lines[3].color    « bleu » n'est pas une couleur #RRGGBB     │
│    networks[1].name  déjà utilisé par un autre réseau            │
```
