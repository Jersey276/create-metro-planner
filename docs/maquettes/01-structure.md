# 01 — Structure et navigation

## Écran complet

```
┌──────────────────────────────────────────────────────────────────────────┐
│ Create Metro Planner    Projet : [Midway ▾]  [Importer]   [ ] Mode tech. │
├────────────────────────┬─────────────────────────────────────────────────┤
│ RECHERCHE              │                                                 │
│ [.....................]│              ╭───────────╮                      │
│                        │        ──────┤  Hermes   ├──────────            │
│ ▾ LIGNES          (10) │              ╰─────┬─────╯          ╲           │
│   ■ A          15 ✓    │                    │                 ╲          │
│   ■ C          14 ✓    │                    │                  ◉ Kaling. │
│   ■ B          12 ✓    │           ◉────────┴────────◉        ╱          │
│   ■ D          12 ✓    │        Beaumarché         Patrick   ╱           │
│   □ —      10  hist. ⚠ │                                    ◉            │
│   [+ Nouvelle ligne]   │                                                 │
│                        │                                                 │
│ ▸ TRAINS          (38) │                                                 │
│ ▸ RÉSEAUX          (3) │                                                 │
│ ▸ GARES          (113) │                                                 │
│                        │  ┌────────────────────────────────────────────┐ │
│ ────────────────────── │  │ ◉ schématique   ○ géographique    [⤢] [−+]│ │
│ FILTRES                │  └────────────────────────────────────────────┘ │
│ [x] Lignes actives     │                                                 │
│ [ ] Lignes historiques │                                                 │
│ Réseau : [Tous ▾]      │                                                 │
└────────────────────────┴─────────────────────────────────────────────────┘
```

**Bandeau** — le projet courant, l'import et l'interrupteur du mode technique. Il est
toujours là : ces trois éléments valent pour tous les écrans.

**Panneau latéral** — navigation *et* filtrage, les deux étant la même chose ici :
sélectionner une ligne la met en valeur sur la carte. Les sections se replient pour
garder l'ensemble lisible avec 113 gares et 38 trains.

**Carte** — permanente. Les deux vues se commutent en bas, sans changer d'écran.

## Volet détail

Il s'ouvre par-dessus la carte quand on demande un tableau dense — horaires d'une
ligne, liste des cantons, wagons d'un train. C'est ce qui rend cette structure
compatible avec les tableaux des lots 2 et 4.

```
┌──────────────────────────────────────────────────────────────────────────┐
│ Create Metro Planner    Projet : [Midway ▾]  [Importer]   [ ] Mode tech. │
├────────────────────────┬─────────────────────────────────────────────────┤
│ RECHERCHE              │ ■ Ligne A — horaire                        [✕] │
│ [.....................]├─────────────────────────────────────────────────┤
│                        │  #   Gare                Arrêt   Parcours       │
│ ▾ LIGNES          (10) │  ─────────────────────────────────────────────  │
│   ■ A ◂ sélectionnée   │  1   Hermes — quai DB     20 s   —              │
│   ■ C          14 ✓    │  2   Beaumarché           20 s   54 s  mesuré   │
│   ■ B          12 ✓    │  3   Patrick Park S        —     48 s  mesuré   │
│   ■ D          12 ✓    │        ↑ point de passage                       │
│   □ —      10  hist. ⚠ │  4   Kalington — quai C   20 s   61 s  estimé ⚠ │
│                        │  …                                              │
│ ▸ TRAINS          (38) │  ─────────────────────────────────────────────  │
│ ▸ RÉSEAUX          (3) │  Tour complet : 2 min 27     Cyclique : oui     │
│ ▸ GARES          (113) │                                                 │
└────────────────────────┴─────────────────────────────────────────────────┘
```

Le volet se referme par `[✕]` et la carte réapparaît, la sélection conservée.

## Ce que l'interface doit rendre visible en permanence

Trois informations ne doivent jamais exiger un clic pour être vues, parce qu'elles
changent l'interprétation de tout le reste :

| Information | Où | Pourquoi |
| --- | --- | --- |
| **Origine** d'une ligne | Pastille + colonne | Une ligne déduite d'un horaire n'a ni nom ni couleur d'origine (E-04) |
| **Statut** d'une ligne | `hist.` et ⚠ | Le journal conserve des lignes supprimées (D-05) |
| **Mesuré ou estimé** | Colonne Parcours | Un temps mesuré en jeu et une estimation géométrique n'ont pas la même valeur (E-05) |

## Mods inactifs

Une fonction dont le mod n'est pas actif **n'est pas masquée** : elle est affichée
désactivée, avec la raison. Masquer laisserait croire que l'outil ne sait pas faire ;
afficher un résultat vide laisserait croire qu'il n'y a rien à montrer.

```
│ ▸ TARIFS                         ⊘ Numismatics déclaré, aucune donnée    │
```

Les trois états de la décision D-03 se lisent ainsi :

- **absent** — la section n'apparaît pas du tout ;
- **déclaré sans données** — grisé, avec la mention ci-dessus ;
- **actif** — normal.
