# Données de test

Extrait **figé** des deux maps, constitué le 14/12/2026 (écart E-02 du lot 0). Il sert
de jeu de test reproductible, là où les maps en jeu continuent d'évoluer.

**Total : 3,3 Mo.**

## Contenu

```
testdata/
  elderland/              map de test — 1,7 Mo
    level.dat
    data/
      create_tracks.dat                              2 graphes, 9 gares, 3 trains,
                                                     61 cantons, 1 point de passage
      createrailwaysnavigator_global_settings.nbt    aucun groupe de gares
      createrailwaysnavigator_train_data.nbt         1 train suivi
    region/
      r.0.0.mca     118 chunks    6 gares
      r.0.2.mca      35 chunks    2 gares
      r.-1.0.mca      9 chunks    1 gare
  midway/                 map principale — 1,6 Mo
    level.dat
    data/
      create_tracks.dat                              113 gares, 10 lignes actives,
                                                     38 trains, 3 334 cantons
      createrailwaysnavigator_global_settings.nbt    27 groupes de gares
      createrailwaysnavigator_train_data.nbt         temps mesurés en jeu
      electroenergetics_infrastructure.dat           4 140 appareils, 4 611 nœuds
```

## Ce que chaque extrait couvre

| Besoin de test | Map |
| --- | --- |
| Lecture des **blocs du monde** (`region/`, format Anvil) | `elderland` |
| **Point de passage** (`railways:waypoint_destination`) | `elderland` |
| Déduction d'une ligne **sans Navigator** | `elderland` |
| Mod **déclaré sans données** (Electro Energetics absent) | `elderland` |
| Lecture **à l'échelle** : 113 gares, 3 334 cantons | `midway` |
| **Lignes Navigator**, groupes de gares, temps mesurés | `midway` |
| Mod **actif** avec données (Electro Energetics) | `midway` |

## Pourquoi Midway n'a pas de `region/`

Ses 113 gares se répartissent sur **32 régions**, pour 624 Mo au total. Même élaguées,
elles pèseraient 15 à 40 Mo — un poids que le dépôt porterait définitivement, pour
chaque clone.

`Elderland` couvre déjà la lecture des blocs avec ses trois régions. Décision prise le
14/12/2026 : `data/` seul pour Midway.

## Comment les régions ont été réduites

Les régions d'`Elderland` pèsent 359 Mo, et un `.mca` ne se compresse pas — il est déjà
compressé chunk par chunk (mesuré : gzip -9 ne gagne que 0,7 %).

Les trois régions retenues ont été élaguées avec
[`tools/prune-region`](../tools/prune-region/) : **29 Mo → 1,6 Mo**, en ne gardant que
les chunks contenant un bloc Create, plus un chunk de marge.

**Vérifié sans perte** — décomptes avant et après élagage :

| Bloc | Avant | Après |
| --- | --- | --- |
| `create:track_station` | 9 | **9** |
| `create:track_signal` | 20 | **20** |
| `create:track` | 97 | **97** |

## Règle

Ces fichiers sont **lus et jamais écrits**.

`internal/reader/readonly_test.go` prend l'empreinte SHA-256 de chaque fichier des deux
extraits avant et après extraction : toute écriture accidentelle fait échouer la CI.
Vérifié le 14/12/2026 en introduisant une écriture volontaire — le test échoue bien.

`internal/reader/testdata_test.go` vérifie que l'extrait est complet, pour qu'un
fichier manquant se signale ici plutôt que par un test sans rapport dans un lot
ultérieur.

## Reconstituer l'extrait

Les maps sources sont celles de Tristan, non versionnées. Pour refaire l'extrait à
partir d'une sauvegarde plus récente, voir
[`tools/prune-region/README.md`](../tools/prune-region/README.md).

Pour `Elderland`, retenir une version du **14/12/2026 ou postérieure** : les versions
antérieures ne contiennent pas de point de passage.
