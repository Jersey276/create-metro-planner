# Exploration des données des maps

Relevé initial du **12/12/2026** (lot 0 — F1), sur les deux sauvegardes de
`%APPDATA%/.minecraft/saves/`, complété au fil du lot 1 : la **§11** recueille les
mesures qui fondent le code des extracteurs.
Lecture seule : aucun fichier de map n'a été modifié.

Ce document décrit **la structure** des données. Les décomptes qui l'accompagnent sont
un état daté du réseau et peuvent changer d'une partie à l'autre : ils servent à
étayer les conclusions, pas de valeurs de référence. Les cas de recette chiffrés
seront figés sur l'extrait `testdata/` (écart E-02).

> **État connu au moment du relevé** : la ligne D de Midway vient d'être refondue en
> une ligne unique. La ligne **F** et les deux lignes de **tram** sont encore
> dédoublées par sens et doivent être regroupées. Les décomptes ci-dessous reflètent
> cet état intermédiaire.

---

## 1. Rôle des deux maps

| | `Elderland` | `Midway` |
| --- | --- | --- |
| Rôle | **map de test** | **map principale** |
| `create_tracks.dat` | 37 Ko | 1,45 Mo |
| Graphes de voies | — | 22 |
| Cantons (`SignalBlocks`) | 61 | 3 334 |
| Trains (`create_tracks.dat`) | 3 | 38 |
| Quais au journal des départs | 2 | 76 |
| Lignes Navigator actives | **0** | 10 |
| Groupes de gares (`StationTags`) | 0 | 27 |
| `electroenergetics_infrastructure.dat` | **absent** | 127 Ko |

Elderland n'a **aucune ligne Navigator** : son train circule sur son seul horaire
Create. C'est le cas de test naturel du « train non rattaché » prévu au lot 2, et
le cas de référence d'une map exploitable sans Navigator.

> Écart **E-01** : le plan annonçait « une map à 1 ligne, puis une map à 5 lignes ».
> La répartition réelle est Elderland (test) / Midway (principale), et Midway compte
> une dizaine de lignes, pas cinq.

---

## 2. Format des fichiers

Tous les fichiers de `data/` sont du **NBT compressé gzip** (signature `1f 8b`),
racine `TAG_Compound` anonyme. Les 13 types de tags standard suffisent : aucun
format propriétaire n'a été rencontré.

Les **identifiants stables** sont des `TAG_Int_Array` de 4 entiers signés,
big-endian, à décoder en UUID. Ce sont eux qui servent de clé de rattachement
pour les données saisies (lot 1), jamais les noms.

| Fichier | Contenu utile |
| --- | --- |
| `data/create_tracks.dat` | `RailGraphs` (voies, **gares**, aiguillages), `SignalBlocks`, `Trains`, `DimensionPalette` |
| `data/createrailwaysnavigator_train_data.nbt` | `DepartureLog`, `Trains` (temps mesurés), `RetiredTrains` |
| `data/createrailwaysnavigator_global_settings.nbt` | `StationTags` (**groupes de gares**), `TrainLines` (**nom et couleur des lignes** : 10 sur Midway, 0 sur Elderland), `TrainCategories`, listes noires |
| `data/electroenergetics_infrastructure.dat` | `Devices`, `Nodes`, `Catenary` (Midway seulement) |
| `level.dat` | `fml/LoadingModList` : liste des mods et versions |
| `region/` | blocs du monde, au format **Anvil** (`.mca`) : 178 fichiers et 624 Mo sur Midway, 72 fichiers et 359 Mo sur Elderland |

Les fichiers `region/` ne sont pas du NBT simple : chaque fichier contient une table
d'index de 4 096 octets puis 1 024 emplacements de chunk, chacun compressé
séparément (gzip, zlib ou brut, selon un octet de schéma). Leur volume impose de
cibler les régions utiles plutôt que de tout parcourir.

---

## 3. Réseau de voies

`create_tracks.dat` → `RailGraphs` : une liste de graphes indépendants (22 sur Midway),
chacun avec un `Id` (UUID), une `Color` et une liste de `Nodes`.

Chaque nœud porte :

- `Location/Pos` — `TAG_Int_Array` de 3 entiers : coordonnées X, Y, Z du bloc.
- `Location/D` — index de dimension, à résoudre via `DimensionPalette`.
- `EdgeData/Material` — **le type de voie**, et donc l'écartement.
- `EdgeData/Signals/PassiveGroup` — rattachement à un groupe de signaux.
- `To` — index du nœud relié, ce qui fait du graphe une liste d'adjacence.

**Matériaux relevés sur Midway** — c'est ici que Steam 'n' Rails se manifeste :

| Matériau | Occurrences | Origine |
| --- | --- | --- |
| `create:andesite` | 2 081 | Create |
| `railways:blackstone_wide` | 20 | Steam 'n' Rails (voie large) |
| `railways:tieless` | 10 | Steam 'n' Rails |
| `railways:monorail` | 10 | Steam 'n' Rails (monorail) |

L'écartement n'est donc **pas** un champ distinct : il est porté par le matériau de
voie. La correspondance matériau → écartement devra être tabulée au lot 1.

La position des nœuds et la topologie (`To`) fournissent la longueur des tronçons
nécessaire aux lots 5 et 6, par distance entre positions successives.

---

### 3.1 Gares

Les gares ne sont **pas** dans les blocs du monde mais dans
`create_tracks.dat → RailGraphs[].Points`, aux côtés des autres points
d'infrastructure du graphe :

| Clé de `Points` | Contenu |
| --- | --- |
| `create:station` | les gares |
| `railways:switch` | aiguillages Steam 'n' Rails |
| `railways:buffer` | heurtoirs |
| `railways:coupler` | attelages |
| `createrailwaysnavigator:penalty_anchor` | pénalités d'itinéraire Navigator |

Chaque gare porte :

- `Name` — le nom affiché, par exemple `Kalington - platform C`.
- `Id` — l'UUID stable, clé de rattachement des données saisies.
- `BlockEntityPos` — position du bloc de gare dans le monde, lien vers `region/`.
- `Edge` — les deux extrémités du tronçon de voie, et `Position` le point exact dessus.
- `Assembling`, `Ports`, `BlockEntityDimension`.

Le bloc correspondant dans `region/` a l'identifiant **`create:track_station`** (129
sur Midway) et porte `Id`, `Owner`, `TargetTrack`, `DoorControl` et ses coordonnées,
mais **aucun nom** : le nom n'existe que dans `create_tracks.dat`. Les deux sources
se rejoignent par l'`Id`.

### 3.2 Groupes de gares

`createrailwaysnavigator_global_settings.nbt → StationTags` (27 sur Midway) regroupe
les quais d'une même gare :

```
TagName/Name  = "Admin Office"        ← nom de la gare
StationData[] = [ { Name = "Admin Office A", Platform = "A" },
                  { Name = "Admin Office B", Platform = "B" } ]
Id, Owner, LastEditor, LastEditedTimestamp
```

C'est la donnée dont le plan a besoin pour les correspondances : elle relie plusieurs
quais à une gare unique et fournit un **libellé de quai** (`Platform`) distinct du nom
complet. Un libellé `Tram` y apparaît pour les quais de tram.

---

## 4. Lignes et rattachement des trains

C'est le point le plus important de l'exploration, et il contredit une hypothèse
du plan.

### 4.1 `TrainLines` porte nom et couleur sur Midway, et rien sur Elderland

Le compound `createrailwaysnavigator_global_settings.nbt → TrainLines` porte la
**définition** des lignes. Sur Midway, il contient **10 entrées**, une par ligne
active, chacune avec son `Name` et sa `Color` :

| UUID (préfixe) | `Name` | `Color` |
| --- | --- | --- |
| `3e646a4f` | Line A | `#FF0000` |
| `752557d2` | Line B | `#2A7230` |
| `75eb331f` | Line C | `#55B9E6` |
| `b1f78010` | D | `#FFD800` |
| `3f433d5c` | Line E | `#FF9C01` |
| `78910616` | Line G | `#5E330D` |
| `c4e564de` | F - Horacio Mall | `#FA05DC` |
| `1a426cfb` | F - C.C. Hospital | `#FA05DC` |
| `b6faf0e6` | Green Line - Park C | `#2A7230` |
| `ffff404c` | Green Line - Eng | `#2A7230` |

Chaque entrée porte aussi `Id`, `Owner` et `LastEditor`. **Les dix lignes portent
toutes un nom et une couleur.** Plusieurs partagent la même teinte — `#2A7230` pour
Line B et les deux Green Line, `#FA05DC` pour les deux F : les lignes jumelles d'un
même service sont de la même couleur en jeu. `Color` est un `TAG_Int` signé dont les
24 bits de poids faible portent le RVB (`0xffff0000` → `#FF0000`).
`TrainCategories` porte 2 entrées (`DeltaSub`, `UTN`).

> *Rectifié le 15/12/2026, en écrivant la recette de F1 : un premier relevé du même
> jour annonçait trois lignes sans couleur. Le décodeur du lot 1, qui lit tous les
> champs, montre que les dix en ont une.*

Sur Elderland, `TrainLines` est **vide** : le mod est déclaré mais n'a aucune donnée,
ce qui est exactement l'état « déclaré sans données » de la décision D-03.

Ce qui n'est **pas** dans `TrainLines` : la **desserte**. Elle se lit dans les horaires
(§4.2).

> **Corrigé le 15/12/2026.** Ce paragraphe affirmait que `TrainLines` était vide sur
> les deux maps, et les lacunes L-01 et L-03 en déduisaient que nom et couleur devaient
> être saisis par le joueur. Mesure refaite sur l'extrait figé : l'affirmation était
> fausse pour Midway. Le relevé initial n'avait pas lu ce compound.

### 4.2 Le rattachement est dans les horaires Create

Le lien train → ligne est porté par une **instruction d'horaire** de Navigator,
dans `create_tracks.dat` :

```
Instruction
  Id   = "createrailwaysnavigator:travel_section"
  Data
    TrainLine              (IntArray, 4)  ← UUID de la ligne
    TrainCategory          (IntArray, 4)  ← UUID de la catégorie
    Usable                 (Byte)
    IncludePreviousStation (Byte)
```

Relevé sur Midway : 68 instructions `travel_section`, réparties sur 30 horaires
rattachés à une ligne.

**Conséquence** : une ligne est identifiée par son UUID et par l'ensemble des
horaires qui la référencent. Son **nom affichable n'est pas dans les horaires** : pour
une ligne Navigator, il est dans `TrainLines` (§4.1) ; pour une ligne seulement déduite
d'un horaire cyclique, il n'existe nulle part et reste à saisir. Les noms usuels
(A, B, C…) apparaissent aussi comme noms de **trains**, via `create:rename`, ce qui
n'en fait pas une source fiable pour la ligne.

### 4.3 Deux sources, deux vérités

| Source | Répond à | Midway |
| --- | --- | --- |
| Horaires (`travel_section`) | quelles lignes sont desservies **maintenant** | 10 UUID |
| Journal des départs (`DepartureLog`) | quelles lignes ont **déjà** circulé | 11 UUID |

L'union fait 12 UUID. Les écarts s'expliquent entièrement :

- Les deux anciens UUID de la ligne D (`107d1a27`, `8c7e99e8`) ne sont **plus dans
  aucun horaire** mais subsistent au journal : ce sont des **lignes historiques**,
  trace de la refonte.
- L'UUID de la D refondue (`b1f78010`) est dans les horaires mais **pas encore** au
  journal : ligne **active** dont aucun départ n'a encore été enregistré.

**Les horaires sont la source de vérité.** Le journal des départs est un historique
qui contient des lignes supprimées, et ne peut servir seul à établir la liste des
lignes. Cette distinction actif/historique justifie le rapport de changements du lot 1.

### 4.4 État des lignes de Midway au 12/12/2026

| Ligne | UUID | Occurrences en horaire |
| --- | --- | --- |
| A | `3e646a4f` | 18 |
| B | `752557d2` | 12 |
| C | `75eb331f` | 24 |
| D (refondue) | `b1f78010` | 6 |
| E | `3f433d5c` | 2 |
| G | `78910616` | 2 |
| F — sens 1 | `c4e564de` | 1 |
| F — sens 2 | `1a426cfb` | 1 |
| Tram 1 | `b6faf0e6` | 1 |
| Tram 2 | `ffff404c` | 1 |

La ligne D refondue dessert ses 12 quais dans un **horaire cyclique unique**
couvrant les deux sens (`Beaumarche B4 → … → Kalington E → … → Kalington D → …
→ Beaumarche B3`). C'est le modèle cible : **une ligne = un UUID**, les deux sens
dans le même horaire.

F et les deux trams sont encore dédoublés par sens, et doivent être regroupés de la
même façon. Le modèle de données n'a donc **pas** à gérer le rapprochement
automatique de deux sens : c'est un état transitoire que le joueur résout en jeu.

---

## 5. Horaires

`create_tracks.dat → Trains[].Runtime.Schedule` :

- `Cyclic` (Byte) — parcours en boucle ou non.
- `Entries` — liste d'entrées, chacune avec une `Instruction` et des `Conditions`.

**Instructions relevées sur Midway** :

| `Id` | Nombre | Rôle |
| --- | --- | --- |
| `create:destination` | 376 | gare desservie (`Data/Text`) |
| `create:rename` | 28 | renomme le train en cours de route |
| `createrailwaysnavigator:travel_section` | 68 | rattachement à une ligne |
| `createrailwaysnavigator:reset_timings` | 8 | remise à zéro des temps |

**Conditions** : `create:delay` (376), avec `TimeUnit` et `Value` — c'est le **temps
d'arrêt** à chaque gare.

La desserte ordonnée, les temps d'arrêt et la nature cyclique du parcours sont donc
tous disponibles **sans Navigator**. Exemple complet d'Elderland, map sans aucune
ligne Navigator :

```
[0] create:destination "Earlington 2"           + create:delay 20
[1] create:rename      "Earlington"
[2] create:destination "Elderland Roverside 1"  + create:delay 20
[3] create:rename      "Elderland"
Cyclic = 1
```

**Aucune instruction Steam 'n' Rails (`railways:*`) n'a été trouvée dans les
horaires.** Les seuls espaces de noms rencontrés sont `create:`,
`createrailwaysnavigator:` et `minecraft:`.

### Points de passage — relevé du 14/12/2026

Un point de passage a été créé en jeu sur `Elderland` à la demande, ce qui lève la
lacune **L-02**. Le relevé **corrige l'hypothèse faite le 12/12**.

**Le mécanisme n'est pas celui que j'avais supposé.** Il existe une instruction dédiée
de Steam 'n' Rails, `railways:waypoint_destination`, là où j'avais conclu à un attribut
de `create:destination`. L'écart **E-06** doit donc être corrigé.

```
Schedule
  Cyclic = 1
  Entries (5 éléments)
    [0] Instruction  Id = "railways:waypoint_destination"
                     Data/Text = "Passage du tunnel"
                     ← aucune condition : pas de create:delay
    [1] Instruction  Id = "create:destination"   Data/Text = "Earlington 2"
        Conditions   create:delay  TimeUnit=1  Value=20
    [2] Instruction  Id = "create:rename"        Data/Text = "Earlington"
    [3] Instruction  Id = "create:destination"   Data/Text = "Elderland Roverside 1"
        Conditions   create:delay  TimeUnit=1  Value=20
    [4] Instruction  Id = "create:rename"        Data/Text = "Elderland"
```

**Trois faits établis** :

1. **L'instruction est `railways:waypoint_destination`**, du mod Steam 'n' Rails. Sa
   forme est identique à `create:destination` — `Data` ne portant qu'un `Text` — seul
   l'`Id` change. La lecture est donc simple : c'est l'`Id` de l'instruction qui
   distingue un point de passage d'un arrêt.
2. **Aucune condition `create:delay`** n'accompagne l'instruction, ce qui est cohérent :
   un point de passage est traversé sans arrêt, donc sans temps d'arrêt. Mais c'est une
   **conséquence**, pas le critère : le critère est l'`Id`.
3. **Dans le graphe, c'est une gare ordinaire.** Le point de passage figure sous
   `RailGraphs[].Points["create:station"]`, avec exactement les **mêmes 8 champs**
   qu'une gare normale (`Assembling`, `BlockEntityDimension`, `BlockEntityPos`, `Edge`,
   `Id`, `Name`, `Ports`, `Position`). Aucun attribut ne le distingue, et
   `railways:waypoint_destination` **n'apparaît nulle part ailleurs que dans
   l'horaire** — vérifié sur tout le fichier.

**Ce que cela confirme malgré la correction** : l'attribut porte bien sur le couple
(ligne, station) et non sur la station. Une même station peut être un arrêt pour une
ligne et un point de passage pour une autre, puisque rien dans le graphe ne la marque —
c'est l'horaire qui décide, comme le plan le dit au lot 4. La conclusion du modèle de
données reste donc valable ; seul le moyen de lecture change.

**Conséquence pour le lot 2** : `is_waypoint` se lit sur l'`Id` de l'instruction
d'horaire, pas sur l'absence de `delay` ni sur un champ de `Data`. Et **Steam 'n' Rails
devient nécessaire** pour qu'un point de passage existe : sur une map sans ce mod, il
n'y en a pas, ce qui est un cas normal et non une lacune de lecture.

#### Observation annexe : `BlockEntityPos` nul sur Elderland

Sur `Elderland`, **seul le point de passage porte un `BlockEntityPos` renseigné**
(`[60 73 194]`) ; les 8 autres gares ont `[0 0 0]`. Sur `Midway`, les **113 gares ont
toutes** une position renseignée.

Je constate le fait sans pouvoir l'expliquer depuis le seul fichier. L'hypothèse la
plus plausible est que la position n'est écrite que lorsque le bloc de gare a été
chargé depuis le dernier démarrage, le point de passage étant le seul objet
nouvellement placé. **À confirmer au lot 1** : la lecture ciblée de `region/` repose
sur `BlockEntityPos`, et un repli est donc nécessaire quand il vaut `[0 0 0]` — le
champ `Edge` donne alors la position sur la voie, à défaut du bloc.

Certaines destinations sont des noms **sans numéro de quai** (`Hermes`, `Beaumarché`)
à côté de quais précis (`Hermes - Platform DB`). Ce sont vraisemblablement des
groupes de gares, utilisables comme destination. À confirmer au lot 1.

---

## 6. Temps mesurés par Navigator

`createrailwaysnavigator_train_data.nbt → Trains[]` contient, par train suivi, des
**temps réellement observés en jeu** :

| Champ | Signification |
| --- | --- |
| `Stops[n].Station` | nom du quai |
| `Stops[n].Dwell` | temps d'arrêt mesuré (ticks) |
| `Stops[n].Leg.Reference` | temps de parcours jusqu'à l'arrêt (ticks), avec `History` |
| `Stops[n].Scheduled` | arrivée, départ, départ minimum |
| `Stops[n].Visits` | nombre de passages |
| `TotalDuration` | durée du tour complet |
| `ServiceState` | `IN_SERVICE`, etc. |
| `DelayOffset` | retard courant |

Sur Elderland, relevé **sur la map en jeu le 12/12**, avant l'ajout du point de
passage : `TotalDuration = 2950` ticks (≈ 2 min 27), `Dwell = 402` ticks (≈ 20 s),
`Leg.Reference` de 1076 et 1069 ticks. ⚠️ L'extrait figé de `testdata/` est postérieur
et porte d'autres valeurs : ne pas y chercher ces chiffres.

**Valeur sentinelle : `-1`.** Un temps non encore mesuré vaut `-1`, et non zéro ni un
champ absent. Relevé sur l'extrait figé le 15/12/2026 :

| | `Leg.Reference` | dont `-1` | `TotalDuration` | dont `-1` |
| --- | --- | --- | --- | --- |
| Midway | 1 128 | **17** | 30 | **3** |
| Elderland | 9 | **2** | — | — |

`TotalDuration` est un `TAG_Long`, `Leg.Reference` un `TAG_Int`. **Conséquence pour le
lot 2** : le repli vers l'estimation géométrique doit se déclencher sur `== -1`. Un
repli conditionné à l'absence du champ ne se déclencherait jamais.

**Portée** : le plan prévoit au lot 2 des temps de parcours « estimés à partir de la
longueur des voies et de la vitesse des trains », et au lot 6 un optimiseur fondé sur
des durées calculées. Or Navigator **mesure** déjà ces temps, accélérations, arrêts
aux signaux et ralentissements compris. Des valeurs observées sont plus fiables
qu'une estimation géométrique. À arbitrer au lot 2 : mesure quand elle existe,
estimation en repli.

Les clés de `Stops` ne sont pas contiguës (`0`, `2`) : ce sont les index dans
l'horaire Create, pas un rang d'arrêt.

---

## 7. Trains et wagons

`create_tracks.dat → Trains[]` (38 sur Midway) :

| Champ | Usage |
| --- | --- |
| `Id`, `Graph`, `Owner` | UUID du train, du graphe, du propriétaire |
| `Name` | nom du train |
| `Carriages` | liste des wagons |
| `CarriageSpacing` | **`TAG_Int_Array` de N−1 écarts** pour N wagons — voir §11 |
| `Speed`, `TargetSpeed`, `Throttle` | vitesse courante, visée, régime |
| `Backwards`, `DoubleEnded` | sens, train réversible |
| `Fuel`, `IsHandcar` | énergie, draisine |
| `Runtime` | horaire et état (voir §5) |
| `SignalBlocks`, `ReservedSignalBlocks` | cantons occupés et réservés |
| `IconType`, `MapColorIndex` | présentation |

Par wagon (`Carriages[]`) :

- `FrontConductor` / `BackConductor` — présence d'un conducteur.
- `ControllingConductors` — commandes de conduite, utile au rôle « locomotive » et
  « voiture pilote » du lot 2.
- `FirstBogey` / `SecondBogey` — `Type`, `BogeyData`, `Points`.
- `Spacing`, `LeadingBufferDistance`, `TrailingBufferDistance` — longueurs.
- `Passengers` — occupants.
- `Entity/Contraption` — **la structure de blocs du wagon**.

**Point d'attention** : le nombre de places est **déjà compté par Create**. Chaque
wagon porte une liste `Entity/Contraption/Seats` — **207 listes et 3 217 places sur
Midway**, 8 listes et 98 places sur Elderland. Le relever est une longueur de liste,
pas un parcours.

Le parcours de `Contraption/Blocks` bloc par bloc reste nécessaire pour deux choses :
les **conteneurs** (`storage_slots`), et la distinction entre sièges Create et
banquettes Interiors si on veut la détailler.

> *Corrigé le 15/12/2026 : ce paragraphe annonçait un parcours bloc par bloc comme « le
> travail le plus lourd du lot 2 », en ignorant la liste `Seats`.*

> *Complété le 30/12/2026 (F3 du lot 2)* : la liste `Seats` n'est pas fiable — elle est
> vide sur un train entier de Midway, qui porte pourtant 102 banquettes. Les places se
> comptent sur les blocs-sièges (D-84) ; voir §11.13.

### Champs ajoutés par Electro Energetics

Electro Energetics n'écrit pas seulement son propre fichier : il **ajoute des champs
dans les trains de Create**.

- Au niveau du train : `CEEAccumulators`, `CEEAccumulatorCharge`,
  `CEECreativeSource`, `CEETrainSoundType`.
- Au niveau du wagon : `CEEHasElectricMotor`, `CEEPantographs`.

Ces champs sont présents **même sur Elderland**, où le fichier
`electroenergetics_infrastructure.dat` n'existe pas (valeurs à zéro, listes vides).
La détection « train électrique ou non » du lot 2 doit donc s'appuyer sur le
**contenu** de ces champs, pas sur leur présence.

---

## 7 bis. Blocs du monde (`region/`)

Inventaire complet des block entities de Midway (178 fichiers, 624 Mo), limité aux
mods utiles :

| Identifiant | Nombre | Usage |
| --- | --- | --- |
| `createrailwaysnavigator:advanced_display_block_entity` | 1 917 | afficheurs de quai |
| `create:track` | 567 | tronçons de voie |
| `create:track_signal` | 264 | signaux |
| `numismatics:vendor` | 136 | **points de vente (lot 7)** |
| `create:track_station` | 129 | blocs de gare |
| `electroenergetics:bulb` | 58 | éclairage |
| `railways:casing_collision` | 32 | Steam 'n' Rails |
| `electroenergetics:electric_motor` | 31 | moteurs électriques |
| `escalated:walkway` | 2 291 | **escalators / tapis roulants** |

Deux résultats répondent à des questions ouvertes du plan :

- **Escalators** : le mod est **`escalated`**, avec 2 291 blocs `escalated:walkway`.
  Il n'est pas listé dans le `CLAUDE.md`. Pour d'autres usages, ce sont les **tapis
  roulants de Create** (`create:belt`, 2 542 blocs) qui jouent ce rôle — l'inventaire
  ne permet donc pas de distinguer un tapis de circulation des voyageurs d'un
  convoyeur industriel. Les portiques restent à identifier.
- **Points de vente Numismatics** : 136 blocs `numismatics:vendor`.

> **Réserve sur le rattachement à une gare** : ni les escalators ni les points de
> vente ne sont nécessairement liés à une station. Ils peuvent être posés n'importe
> où dans le monde, dans une zone qui n'appartient à aucune gare. Une recherche par
> proximité, telle que le plan la décrit (« une zone réglable autour de chaque
> station »), produirait donc des faux positifs. La question de savoir si ces
> équipements sont gérés, et comment les rattacher, est **renvoyée au lot dédié**
> (lot 4 pour les équipements, lot 7 pour les points de vente).

### Format Anvil et lecture ciblée (F6, 18/12/2026)

Mesures sur `testdata/elderland/region/` (3 fichiers, 162 chunks) :

| Mesure | Résultat |
| --- | --- |
| Schéma de compression | **zlib (2) sur les 162 chunks** ; aucun gzip, aucun brut |
| Octets magiques | `78 9c` sur 162/162 ; le NBT nu commence par `0a 00 00` |
| Taille compressée | min 3 689 o, médiane ~7 100 o, max 18 148 o |
| Taille décompressée | min 34 209 o, médiane 57 787 o, **max 130 536 o** |
| Décodage par `nbt.Read` | 162/162 |
| Chunks par fichier | `r.-1.0.mca` 9, `r.0.0.mca` 118, `r.0.2.mca` 35 |
| Clé inattendue | `Railways_DataVersion`, sur 153 chunks |

La taille décompressée maximale, 127,5 Kio, est **très loin** de la borne de
64 Mio que le décodeur NBT s'impose : la lire d'un bloc ne pose pas de problème
de mémoire, et il n'y avait pas lieu de relever cette borne pour `region/`.

En-têtes zlib selon le niveau de compression, qui justifient la détection
**structurelle** plutôt qu'un test sur `78 9c` :

| Niveau | En-tête |
| --- | --- |
| −2 | `78 01` |
| −1 et 6 | `78 9c` |
| 2 à 5 | `78 5e` |
| 7 à 9 | `78 da` |

Tous vérifient `CMF & 0x0f == 8` (deflate) et `(CMF<<8 | FLG) % 31 == 0`. Le NBT
nu y échappe : son premier octet `0x0a` a pour quartet bas 10, pas 8.

### Écart entre la position annoncée et le bloc posé

Les positions de `create_tracks.dat` ne sont **pas** celles du bloc posé. Les
UUID concordent tous, les coordonnées non : jusqu'à **20 blocs d'écart, soit un
chunk**, et **5 gares sur 9** tombent hors du chunk de leur position annoncée.
La cause est le repli sur la position du tronçon quand `BlockEntityPos` manque.

| Rayon de marge | Chunks ouverts | Gares retrouvées |
| --- | --- | --- |
| 0 | 9 | 4 / 9 |
| **1** | **64** | **9 / 9** |
| 2 | 158 | 9 / 9 |

Le rayon 1 suffit ; au-delà, le coût croît en (2r+1)² sans rien trouver de plus.

### Ce que `region/` ne contient pas, sur la map de test

Elderland n'a **que Create actif** : ni électrification, ni escalators, ni points
de vente. Les seuls block entities hors voie y sont `create:elevator_contact` (4)
et `minecraft:redstone_wire` (30). Les relevés d'équipements de la §7 bis
viennent donc tous de Midway.

Le champ `Id` d'un `create:track_station` est un **`TAG_Int_Array` de 4 entiers**,
pas une chaîne : le lire comme une chaîne rendrait silencieusement la chaîne
vide, et la jointure se ferait sur une clé que toutes les gares partagent.

### Afficheurs de quai

`createrailwaysnavigator:advanced_display_block_entity` porte :

- `DisplayId` — le type d'affichage, par exemple `createrailwaysnavigator:platform/focus`.
- `Filter` — le nom de la gare filtrée, par exemple `Patrick Park S`.
- `Platform` — le libellé du quai (`C`, `South`, `Departure`).
- `DisplaySettings` — dont **`ShowLineColor`**, `TrainNameWidth`, `TimeDisplay`.
- `XSize`, `YSize`, `Material`, `IsController`.

`ShowLineColor` prouve que Navigator connaît une couleur de ligne, mais le bloc ne la
stocke pas : il la résout à l'affichage. **Aucun afficheur ne porte de nom de ligne.**

### Électrification

`electroenergetics_infrastructure.dat` (Midway) contient 4 140 `Devices` et 4 611
`Nodes`, chacun avec `ID` et `Pos`. **`Catenary` est vide** : l'électrification de
cette map passe par connecteurs et 3e rail, pas par caténaire. Les nœuds portent
`ConnectedNodes`, ce qui en fait un graphe exploitable pour délimiter les tronçons
électrifiés (lot 4).

---

## 8. Détection des mods (F2)

### 8.1 `level.dat` liste bien les mods

`level.dat → fml/LoadingModList` donne 28 entrées avec `ModId` et `ModVersion`.

### 8.2 Mais la liste ne suffit pas

**Les deux maps déclarent exactement les mêmes 28 mods**, dont :

| `ModId` | Version | Elderland | Midway |
| --- | --- | --- | --- |
| `create` | 6.0.10 | déclaré | déclaré |
| `createrailwaysnavigator` | 1.21.1-beta-0.10.0-C6 | déclaré, **0 ligne** | déclaré, 10 lignes |
| `railways` | 0.2.0-beta | déclaré | déclaré, voies `railways:*` |
| `electroenergetics` | 1.21.1-1.0.0-74 | déclaré, **fichier absent** | déclaré, 127 Ko |
| `numismatics` | 1.0.19 | déclaré | déclaré |
| `interiors` | 0.6.1 | déclaré | déclaré |
| `copycats` | 3.0.4 | déclaré | déclaré |
| `aeronautics` | 1.1.3 | déclaré | déclaré |
| `create_parallel_tracks` | 1.0-SNAPSHOT | déclaré | déclaré |

Deux cas démontrent l'insuffisance de la liste seule :

- **Electro Energetics** est déclaré sur Elderland, mais son fichier de données
  n'existe pas. Activer l'électrification sur cette base donnerait des vues vides.
- **Navigator** est déclaré sur Elderland, mais sans aucune ligne.

La détection retenue est donc **présence + données utiles** (décision D-03) : un mod
n'est « actif » que s'il est déclaré **et** qu'il contient des données exploitables.
Trois états à distinguer : absent, déclaré sans données, actif.

> `create_parallel_tracks` n'est pas au plan. Mod non documenté à ce stade, à
> qualifier avant le lot 1.

---

## 9. Lacunes et questions ouvertes

| # | Lacune | Portée |
| --- | --- | --- |
| L-01 | **Révisée le 15/12/2026.** La lacune affirmait que le nom affichable d'une ligne n'existait nulle part et concluait à la saisie manuelle obligatoire. Mesure refaite sur l'extrait figé : `TrainLines` porte `Name` et `Color` pour les 10 lignes de Midway (§4.1), le relevé initial n'avait pas lu ce compound. **Ce qui reste vrai** : ni les gares, ni les groupes de gares (`StationTags`), ni les afficheurs de quai (`Filter`, `Platform`, `DisplaySettings`) ne portent de référence de ligne ; et une ligne sans entrée Navigator — déduite d'un horaire ou saisie — n'a toujours ni nom ni couleur dans la sauvegarde. | Lot 2 et lot 5. Nom et couleur **lus** de `TrainLines` quand Navigator les porte, **saisis** sinon. Dans les deux cas, rattachés à l'UUID. |
| L-02 | **Levée le 14/12/2026.** Un point de passage a été créé en jeu sur `Elderland` : l'instruction est `railways:waypoint_destination` (Steam 'n' Rails), sans condition `create:delay`, et le point reste une `create:station` ordinaire dans le graphe. Mon hypothèse du 12/12 — une station déclarée dans l'horaire sans instruction dédiée — était **fausse** : elle était tirée d'une absence, aucune des deux maps n'en utilisant alors. Détail en §5. | **Résolue** |
| L-03 | **Révisée le 15/12/2026.** La couleur d'une ligne existe dans `TrainLines/Color` pour les lignes Navigator — les 10 lignes de Midway en ont une (§4.1). **Ce qui reste vrai** : `RailGraphs[].Color` est une couleur de graphe de voies et non de ligne, `ShowLineColor` des afficheurs n'est qu'un drapeau d'affichage, et une ligne hors Navigator n'a aucune couleur. | Lot 5. Même traitement que L-01 : lue quand elle existe, saisie sinon. |
| L-04 | `region/` **exploré** : gares, afficheurs, signaux, vendeurs et escalators inventoriés (§7 bis). Restent à relever la **mesure des quais**, les **équipements autour des gares** et le **relief** (altitude, souterrain / sol / viaduc), qui demandent de lire les blocs et non seulement les block entities. | Lots 4 et 5. |
| L-05 | Correspondance **matériau de voie → écartement** à tabuler. | Lot 3 (règles d'écartement). |
| L-06 | Les **vitesses réglables** (`Speed`, `TargetSpeed`, `Throttle`) sont relevées mais leur plage et leur unité ne sont pas établies. | Lot 6 (optimiseur). |
| L-07 | Les destinations sans numéro de quai (`Hermes`, `Beaumarché`) correspondent très probablement aux `StationTags` (§3.2), qui portent exactement ces noms. À confirmer par recoupement systématique. | Lot 1 (résolution des destinations). |
| L-08 | `create_parallel_tracks` : rôle inconnu, aucun block entity à son nom dans l'inventaire. | À qualifier avant le lot 1. |
| L-09 | **`escalated`** (2 291 blocs `escalated:walkway`) fournit les escalators ; les **tapis roulants de Create** (`create:belt`) servent aux autres cas, sans être distinguables d'un convoyeur industriel. Le mod `escalated` n'est pas listé dans le `CLAUDE.md`. Les **portiques** restent non identifiés. | Lot 4. |
| L-10 | **Escalators et points de vente ne sont pas forcément rattachés à une gare** : ils peuvent se trouver dans des zones sans station. La recherche par proximité prévue au plan produirait des faux positifs. Décider s'ils sont gérés, et selon quel critère de rattachement. | Lots 4 et 7, au démarrage de chacun. |

---

## 10. Conclusions pour les lots suivants

1. **L'outil peut fonctionner sans Navigator.** Les horaires Create portent la
   desserte ordonnée, les temps d'arrêt et la nature cyclique du parcours. Une ligne
   est déductible d'un horaire cyclique. D'où la **source de lignes à trois origines**
   (Navigator / horaires Create / saisie manuelle), chaque ligne du modèle portant son
   origine. Navigator devient un enrichissement, pas un prérequis.
2. **Le rattachement train → ligne se lit dans les horaires**, via `travel_section`,
   et non dans `TrainLines`, qui ne porte que le nom et la couleur. Une map sans
   Navigator reste donc exploitable.
3. **Les horaires sont la source de vérité** pour la liste des lignes ; le journal des
   départs est un historique contenant des lignes supprimées.
4. **Navigator fournit des temps mesurés**, préférables aux estimations géométriques
   aux lots 2 et 6.
5. **La détection des mods exige présence + données utiles** : les deux maps déclarent
   les mêmes 28 mods pour des contenus très différents.
6. **Les places sont pré-comptées par Create** dans `Contraption/Seats` — 3 217 sur
   Midway. Seuls le stockage et le détail sièges / banquettes demandent de parcourir
   les blocs.
7. **Une ligne = un UUID, deux sens dans un horaire cyclique** est le modèle cible,
   confirmé par la ligne D refondue. Pas de rapprochement automatique de sens à
   implémenter.
8. **Un point de passage est un attribut de l'arrêt dans l'horaire**, pas un type de
   station ni une instruction dédiée. Le modèle le rattache au couple
   (ligne, station). Aucune des deux maps n'en contient encore : la forme des données
   se relèvera sur la map de test, sans bloquer la spécification.
9. **Navigator nomme et colore ses lignes ; les autres sources, non** (L-01, L-03,
   révisées le 15/12/2026 — voir §4.1, qui liste les 10 lignes de Midway avec leur
   `Name` et leur `Color`). Une ligne déduite des horaires Create n'a ni l'un ni
   l'autre, et une ligne historique du journal des départs n'a gardé que son UUID.
   Le nom et la couleur **affichés** restent donc de la **saisie manuelle**, rattachée
   à l'UUID, la valeur relevée servant de repli. Gares, groupes de gares et afficheurs
   de quai sont, eux, dépourvus de toute référence de ligne.
10. **Les gares sont dans `create_tracks.dat`**, pas dans les blocs du monde : le bloc
    `create:track_station` ne porte pas de nom, seulement un `Id` qui fait la jointure.
11. **Les groupes de gares de Navigator sont exploitables** (`StationTags`) et
    fournissent nom de gare et libellé de quai — la donnée attendue pour les
    correspondances.
12. **Deux questions ouvertes du plan sont résolues** : les escalators viennent du mod
    **`escalated`** (les tapis roulants Create servant aux autres cas), et les points
    de vente Numismatics sont 136 blocs `numismatics:vendor`. Mais **ces deux
    équipements ne sont pas nécessairement rattachés à une gare** : leur prise en
    charge et leur critère de rattachement sont renvoyés aux lots 4 et 7 (L-10).

---

## 11. Relevés qui fondent le code des extracteurs

Ces mesures justifient des choix précis dans `internal/reader` et `internal/nbt`.
Elles vivent ici et non dans les commentaires du code, qui ne peuvent pas être
tenus à jour quand les maps changent. **Chaque chiffre est daté : il dit ce
qu'était la map ce jour-là, pas une propriété du format.**

### 11.1 Positions en demi-blocs

Create range les positions de nœuds **en demi-blocs** : son constructeur fait
`Math.round(x * 2)` sur X et Z et `floor(y) * 2` sur Y, et `getLocation()`
reconvertit en divisant par 2 — `TrackNodeLocation.java`, branche `mc1.21.1/dev`.

Vérifié le 17/12/2026 sur les deux maps : le rapport entre le `BlockEntityPos`
d'une gare et la position de son nœud vaut 2,00 sur les trois axes, et 5 938 des
6 135 nœuds de Midway ont une coordonnée impaire — donc un demi-bloc.

Sans cette conversion, toute longueur sortait au double : le réseau de Midway à
185 479 blocs au lieu de ~92 740, et le plus court tronçon à 1,00 bloc, ce qu'une
voie de Create ne peut pas mesurer.

`BlockEntityPos` est en revanche un `BlockPos` Minecraft, **déjà en blocs** : le
convertir aussi diviserait par deux des positions correctes.

### 11.2 Dédoublonnage des tronçons

Un graphe Create est bidirectionnel : le tronçon A↔B figure dans les connexions
de A **et** dans celles de B. Mesuré le 16/12/2026 : les 12 346 connexions de
Midway forment 6 173 paires aller-retour et zéro connexion simple ; idem sur
Elderland (1 062 → 531).

Conséquence pour la sonde Steam 'n' Rails : compter les rencontres de matériaux
annoncerait le double (126 voies `tieless` là où la map en a 63). Les trois
matériaux `railways:` tombent pile sur la moitié du nombre de tronçons
dédoublonnés — 126→63, 20→10, 10→5, mesuré le 17/12/2026.

### 11.3 Longueur d'un train

`CarriageSpacing` est un **`TAG_Int_Array` de N−1 écarts** pour N wagons, et non
une liste vide comme un premier relevé l'avait conclu : `nbt.ListOrEmpty` rend
son défaut **en silence** sur un `TAG_Int_Array`. L'invariant N−1 tient sur les
41 trains des deux maps, vérifié le 17/12/2026.

La longueur d'un train est donc **la somme des empattements plus celle des
écarts**. Sans les écarts, un train de 6 wagons de Midway sort à 56 blocs là où
il en mesure 71. Sur Midway les écarts valent 3 (160 fois), 4 (5 fois) et 5
(4 fois) — d'où une moyenne et non la première valeur.

À ne pas confondre avec le `Spacing` d'un wagon, qui est son **empattement**,
l'écart entre ses deux bogies : de 5 à 10 sur Midway, les 207 wagons ayant tous
leurs deux bogies.

### 11.4 Champs dont le nom diffère de ce qu'annonçaient les issues

Relevé les 16 et 17/12/2026 sur les deux maps :

| Attendu par l'issue | Réel dans la sauvegarde |
| --- | --- |
| `GraphId` | `Graph` |
| `FrontControls` / `BackControls` | `FrontConductor` / `BackConductor` |
| `FrontBlazeConductor` / `BackBlazeConductor` | ~~n'existent dans aucune des deux maps~~ : ils existent dans `Entity/Contraption`, pas dans `Carriages[]` (corrigé le 30/12/2026, §11.13) |
| `CEE*` (Electro Energetics) | `electroenergetics` |

Les comptes que l'issue #8 attribuait à `FrontBlazeConductor` (35 et 35 sur
Midway) sont en fait ceux de `FrontConductor` et `BackConductor`, pour 68 wagons
ayant au moins un côté armé.

> *Corrigé le 30/12/2026 (F3 du lot 2)* : `FrontControls` / `BackControls` existent bien,
> dans `Entity/Contraption`, et ne disent pas la même chose que `FrontConductor` /
> `BackConductor` de `Carriages[]`. Ces derniers coïncident wagon par wagon avec
> `FrontBlazeConductor` / `BackBlazeConductor` de la contraption : ils signalent le blaze
> burner conducteur, pas les commandes. Voir §11.13.

### 11.5 Signaux

Un signal Create est **bidirectionnel**, et les deux sens peuvent porter un type
différent : relevé le 16/12/2026 sur Midway, 183 `ENTRY_SIGNAL` et 44
`CROSS_SIGNAL` en sens 1, 184 et 43 en sens 2. N'en garder qu'un perdrait la
moitié de la signalisation.

Les blocs physiques sont dans `Tiles1` et `Tiles2`, un par sens, chacun un
compound `{Pos, Power}`. Relevé le 17/12/2026 sur Midway : 227 signaux portent
264 tuiles — 190 à un bloc, 37 à deux. `Pos` diffère de la position sur la voie
de 4 à 12 blocs, le signal étant posé à côté du rail qu'il protège.

Les 18 signaux d'Elderland ont tous une tuile présente **mais à l'origine**,
exactement le défaut d'écriture qui frappe les `BlockEntityPos` de ses gares
(P-01). Sur Midway, 218 des 227 portent une position réelle.

### 11.6 Le piège de `[0 0 0]`

Sur Elderland, une seule gare sur neuf porte un `BlockEntityPos` renseigné ; les
huit autres ont `[0 0 0]`. Sur Midway, les 113 en ont un. Cause non établie —
hypothèse du chunk non chargé à la sauvegarde.

`[0 0 0]` étant une position **parfaitement valide** en Minecraft, le repli ne
peut pas se contenter de la rejeter : une gare réellement posée à l'origine
serait déplacée vers son tronçon. Le repli n'intervient donc que si la position
du tronçon, elle, dit autre chose.

### 11.7 Clés exclusives du groupe de signal

La clé est `SignalGroup` sur 11 304 des 12 346 tronçons de Midway, tandis que
`PassiveGroup` n'apparaît que 590 fois — et **jamais les deux sur le même
tronçon** (relevé du 16/12/2026, contre ce qu'annonçait l'issue). L'exclusivité
justifie un repli ordonné plutôt qu'une rustine ; elle est gardée par
`TestSignalGroupPrefersActiveGroup`.

### 11.8 Volumes qui dimensionnent le décodeur NBT

Mesuré le 15/12/2026 : le plus gros tableau de Midway fait 13 336 entrées
(53 Ko) et la plus longue liste 3 334. Le plafond de 64 Mio porte sur les
**octets alloués** et non sur le nombre d'éléments, un élément de liste pesant
16 octets (une interface) là où un `TAG_Byte_Array` en pèse 1 : un plafond unique
en éléments laissait 12 octets d'entrée réserver 1 Gio.

Midway contient environ deux millions de chaînes, d'où le chemin rapide qui
convertit depuis le tampon au lieu d'allouer.

Vérifications de corruption gzip, mesurées le 15/12/2026 : deux octets de CRC
retournés, ou le trailer ôté, rendaient `err = nil` et un contenu complet — d'où
le `Peek` qui force la lecture jusqu'au trailer.

### 11.9 Transaction et pragmas SQLite

Mesuré le 16/12/2026 : appliquer le schéma hors transaction prend 213 ms contre
12,5 ms avec, SQLite n'ayant plus qu'une écriture synchrone à faire au lieu
de 48.

`foreign_keys` doit être demandé **dans le DSN** et non par un `PRAGMA` après
coup : `database/sql` tient un pool, et un `PRAGMA` exécuté une fois ne vaut que
pour la connexion qui l'a reçu. Sans ce réglage, trois connexions sur quatre ont
`foreign_keys = 0`, et les 27 clés étrangères du schéma ne protègent plus rien
dès que deux requêtes sont en vol.

### 11.10 Volumes Navigator

Relevé le 18/12/2026 :

| | Elderland | Midway |
| --- | --- | --- |
| Groupes de gares | 0 | 27 |
| Quais dans les groupes | 0 | 82 |
| Lignes | 0 | 12 (10 actives + 2 historiques) |
| Arrêts mesurés | 3 | 376 |
| Services de train | 1 | 30 |

Points structurants :

- Les sections sont des **compounds indexés par UUID**, pas des `TAG_List` comme
  celles de `create_tracks.dat`. Le champ `Id` interne concorde avec la clé sur
  les 27 groupes et les 31 trains, zéro écart.
- `Leg/Reference` vaut **−1** tant que le trajet n'a jamais été chronométré : 19
  des 379 arrêts. `TotalDuration` de même, sur 4 des 31 trains.
- L'équivalence « jamais mesuré ⇔ zéro visite » est **fausse** : un arrêt
  d'Elderland porte `visits=1` avec `Reference=-1`.
- Les clés de `Stops` sont des **index d'horaire non contigus**, sur les 30
  trains de Midway, index maximum 18 pour au plus 15 arrêts.
- Midway compte **38 trains** dans `create_tracks.dat` pour **30** dans
  `train_data.nbt` : un train peut exister côté Create sans exister côté
  Navigator.
- Les noms ne sont **jamais** entre guillemets, sur 10 lignes, 27 groupes et
  82 quais — contrairement aux noms de trains de Create.
- L'alpha de `Color` vaut `0xFF` sur les 10 lignes : il est masqué, pas rendu.

### 11.11 Wagons et contraptions

Les places et emplacements de stockage demandent de parcourir `Entity/Contraption`
bloc par bloc — 55 037 blocs sur Midway. Depuis F3 du lot 2, l'extracteur de trains
le fait, palette qualifiée une fois par wagon (§11.13).

Électrification, relevé du 17/12/2026 sur Midway : 29 trains ont un moteur et 28
ont aussi un capteur de courant ; les 2 qui n'ont qu'un moteur restent
électriques, sans type de captage. Seul le patin apparaît (112 entrées de
`CEEPantographs`), le pantographe n'étant posé sur aucune des deux maps — d'où
une table de correspondance plutôt qu'un test sur une seule valeur.

Coût du décodage de `create_tracks.dat`, mesuré le 23/12/2026 sur Midway : **352
ms et 269 Mio** pour un fichier de 1 412 Kio, soit une arborescence NBT qui pèse
190 fois le fichier. C'est ce qui a motivé le décodage unique partagé par
`reader.Save` : trois extracteurs le lisaient, et l'import complet coûtait 739 ms
et 551 Mio. Après partage, détection des mods comprise : **446 ms et 282 Mio**.
Le gain n'est pas venu du premier correctif seul — `reader/mods` gardait un
second cache, qui laissait la mémoire à 552 Mio alors que le temps s'était déjà
amélioré.

Volumes qui justifient les requêtes préparées de la reconstruction, relevés le
23/12/2026 sur Midway : 6 173 tronçons, 3 334 cantons, 376 temps mesurés et 227
signaux. Sur Elderland, la même reconstruction porte sur 531 tronçons et 61
cantons, et l'import complet tient en 24 ms.

Cas qui fonde le choix de régler l'orchestrateur sur les fichiers et non sur
l'état du mod : sur Elderland, Navigator vaut « déclaré » parce que
`global_settings` ne porte aucune ligne, alors que `train_data` contient **3
arrêts mesurés et 1 service**. Se fier à l'état du mod les perdait.

### 11.12 Horaires et sections (lot 2, F1)

Relevé le 23/12/2026 sur l'extrait figé, au démarrage de F1.

| Mesure | Elderland | Midway |
| --- | --- | --- |
| Trains avec horaire | 1 sur 3 | 30 sur 38 |
| Horaires cycliques | 1 | 30 |
| Sections (`travel_section`) | 0 | 68, pour 10 lignes |
| Horaires distincts par ligne | — | **1**, jusqu'à 9 trains sur la ligne A |
| Horaires portant deux lignes | — | 2 (la F et le tram, dédoublés par sens) |
| `IncludePreviousStation` à 1 | — | 41 sections sur 68 |
| `Usable` à 0 | — | 8 sections, dont celle de « C-reverse » |
| Destinations | 3, dont 1 point de passage | 376 |
| Destinations sans gare au nom exact | 0 | 0, et aucun joker |

Les trains sans horaire sont exactement les trains non rattachés : 2 sur Elderland,
8 sur Midway.

**Les sections ne commencent pas l'horaire.** La ligne A ouvre sur 7 arrêts avant sa
première section ; la D sur 4. Un horaire étant cyclique, ces arrêts appartiennent à
la dernière section, que le train termine avant de reprendre au début.

**Temps d'arrêt.** `create:delay` porte `Value` et `TimeUnit`, ordinal de
l'énumération de Create : 0 ticks, 1 secondes, 2 minutes. Sur les deux maps : 295
délais en secondes (256 de 30 s, 39 de 20 s) et 83 en minutes (42 d'une minute, 41
de deux). Les délais en minutes tombent aux terminus.

**Noms de gare en double.** Midway compte 113 gares pour 91 noms : 9 noms désignent
plusieurs quais, et 7 d'entre eux sont cités par un horaire. Le graphe du train
départage une partie des cas ; restent **8 arrêts** dont les deux quais homonymes
sont sur le même graphe — « Kalington - platform D », « Congress Palace »… Create y
envoie le train vers le quai libre.

**Catégories.** `TrainCategories` porte deux entrées, `DeltaSub` et `UTN`, chacune
avec `Name` et `Color`. Chaque ligne n'en cite qu'une : DeltaSub pour 8 lignes, UTN
pour les deux lignes de tram.

**Desserte résultante**, après découpage : A 15 arrêts, C 14, B 12, D 10, E 10, G 4,
« F - Horacio Mall » 5, « F - C.C. Hospital » 4, « Green Line - Eng » 4,
« Green Line - Park C » 2 ; 80 arrêts au total. Les deux F comptent chacune leur
gare de départ, revendiquée par `IncludePreviousStation`.

### 11.13 Capacité et conduite des wagons (lot 2, F3)

Relevé le 30/12/2026 sur l'extrait figé, au démarrage de F3.

| Mesure | Elderland | Midway |
| --- | --- | --- |
| Wagons | 8 | 207 |
| Sièges `create:*_seat` | 98 | 1 619 |
| Banquettes `interiors:*_floor_chair` | 0 | 1 700 (dont 102 `brown_floor_chair`) |
| **Places retenues (blocs-sièges, D-84)** | **98** | **3 319** |
| Total des listes `Contraption/Seats` | 98 | 3 217 |
| Conteneurs | 0 | 1 coffre et 1 tonneau, sur « Maintenance » : 54 emplacements |
| `FrontControls` / `BackControls` à 1 | 5 / 4 | 40 / 38, dont 6 aux deux bouts, soit **72 wagons** |
| `FrontBlazeConductor` / `BackBlazeConductor` à 1 | 2 / 2 | 35 / 35 |
| Trains conduits par blaze burner | 2 sur 3 | 35 sur 38 |
| Blocs `create:controls` dans les contraptions | 13 | 78 |

**L'écart de 102 places est un seul train.** Les six wagons d'une rame de Midway
garnie de banquettes `brown_floor_chair` (15, 18, 18, 18, 18, 15) ont une liste `Seats`
vide. Sur les 201 autres wagons, la liste et les blocs coïncident exactement.

**Drapeaux de conducteur.** Sur les deux maps, `FrontConductor` / `BackConductor` de
`Carriages[]` valent wagon par wagon `FrontBlazeConductor` / `BackBlazeConductor` de la
contraption. Les trains sans blaze burner sont « Maintenance », « Old Line A » et un
autorail d'un wagon, tous trois sur Midway.

**Étiquettes des mods**, lues dans les archives installées : `create:seats` compte les
16 `create:*_seat` de Create 6.0.10 ; Create: Interiors 0.6.1 y ajoute ses 16
`*_chair`, ses 16 `*_floor_chair`, `kelp_chair`, `kelp_floor_chair` et `kelp_seat`.
Les stockages montés de Create 6 sont `minecraft:chest` et `trapped_chest`
(`chest_mounted_storage`), `barrel` et les boîtes de Shulker (`simple_mounted_storage`),
plus le coffre-fort, les boîtes à outils, présentoirs, distributeurs et réservoirs qui
ont chacun leur type.

**Rôles déduits sur Midway** (D-87) : 71 voitures pilotes, 135 voitures de voyageurs,
1 locomotive (« Maintenance », un siège qui est celui du conducteur), aucun fourgon ni
wagon de fret. Capacité voyageurs comptée : 3 315 places, soit les 3 319 blocs-sièges
moins les sièges de conducteur de trois voitures pilotes conduites à la main et de la
locomotive. Sur Elderland, un train n'a aucune place : sa locomotive et un wagon vide,
resté sans rôle.
