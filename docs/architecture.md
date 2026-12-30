# Architecture (lot 0 — F2)

Rédigé le 13/12/2026, à partir des constats de [`exploration-maps.md`](exploration-maps.md).

Ce document fixe le découpage de l'application en modules, les règles de dépendance
entre eux, le déroulé d'un import et la stratégie de détection des mods. Il ne décrit
pas l'interface : son choix relève de F3, et l'architecture doit rester valable quelle
que soit la technologie retenue.

---

## 1. Principes

Quatre principes commandent le découpage.

**1. La lecture seule est structurelle, pas déclarative.** Les modules qui touchent à
la map n'exposent aucune fonction d'écriture. La règle absolue du `CLAUDE.md` ne
repose donc pas sur la discipline du développeur : le code qui modifierait une
sauvegarde ne peut pas s'écrire sans ajouter délibérément une API d'écriture.

**2. Le modèle est le socle.** `model` ne dépend d'aucun autre module. Tout le reste
converge vers lui : `reader` le remplit, `store` le persiste, `analysis` le calcule,
`ui` l'affiche. Changer de format de sauvegarde ou d'interface ne le touche pas.

**3. Les mods sont des greffons.** Chaque mod est isolé derrière une interface. Un mod
absent n'est pas une erreur : c'est une capacité en moins, et l'application doit rester
utilisable. Ce principe vient directement de F1, qui a montré qu'une map peut n'avoir
aucune ligne Navigator tout en restant pleinement exploitable.

**4. La lecture est ciblée.** Le réseau de Midway s'étend sur 6 426 × 6 309 blocs et
`region/` pèse 624 Mo, mais les objets utiles tiennent dans quelques chunks. Les
positions venant de `data/`, on ne lit de `region/` que ce qui est nécessaire.

---

## 2. Modules

| Module | Rôle | Dépend de |
| --- | --- | --- |
| `model` | Types du domaine : réseau, gares, lignes, trains, horaires | — |
| `nbt` | Décodage NBT et Anvil, bas niveau | — |
| `reader` | Extraction depuis une sauvegarde vers `model` | `nbt`, `model` |
| `store` | Fichier projet SQLite | `model` |
| `analysis` | Lignes, règles, flux, optimiseur | `model` |
| `render` | Cartes PNG et Tableaux Minecraft | `model`, `analysis` |
| `ui` | Interface en onglets | tous sauf `nbt` |

Sens des dépendances :

```
            ┌───────────────────────────────┐
            │              ui               │
            └───┬───────────┬───────────┬───┘
                │           │           │
         ┌──────▼─────┐ ┌───▼────┐ ┌────▼────┐
         │  analysis  │ │ render │ │  store  │
         └──────┬─────┘ └───┬────┘ └────┬────┘
                │           │           │
                └───────┬───┴───────────┘
                        │
                  ┌─────▼─────┐      ┌────────┐
                  │   model   │◄─────┤ reader │
                  └───────────┘      └───┬────┘
                                         │
                                    ┌────▼───┐
                                    │  nbt   │
                                    └────────┘
```

Règles, vérifiables automatiquement :

- `model` n'importe aucun autre module du projet.
- `nbt` n'importe que la bibliothèque standard.
- `ui` n'importe jamais `nbt` ni `reader` : il ne lit pas la map, il lit le projet.
- `conflict` n'importe ni `sync` ni `reader` : `ui` l'importe, il ne lit que le projet.
- Aucun cycle. Le graphe est acyclique par construction.

### 2.1 `model`

Les types du domaine, indépendants du format de la sauvegarde comme de l'affichage.

Objets principaux : `Network` (le graphe de voies), `Station`, `Platform`, `Line`,
`Train`, `Carriage`, `Schedule`, `Stop`, `SignalBlock`, `Segment`.

Deux traits viennent de F1 et structurent le modèle :

- **Tout objet extrait porte un identifiant stable** — l'UUID de Create, décodé depuis
  un `TAG_Int_Array` de 4 entiers signés big-endian. C'est la clé de rattachement des
  données saisies ; jamais le nom, qui change.
- **Une `Line` porte son origine et son statut.** L'origine vaut `navigator`,
  `schedule` (déduite des horaires) ou `manual`. Le statut vaut `active` ou
  `historical`, puisque le journal des départs conserve des lignes supprimées.

Nom et couleur d'une ligne n'existent nulle part dans la sauvegarde : ce sont des
champs saisis, rattachés à l'UUID.

### 2.2 `nbt`

Décodage bas niveau, en lecture seule. Deux formats :

- **NBT** : gzip ou zlib, puis les 13 types de tags standard. Suffit pour `data/` et
  `level.dat`.
- **Anvil** (`region/*.mca`) : table d'index de 4 096 octets, puis 1 024 emplacements
  de chunk compressés séparément (gzip, zlib ou brut selon un octet de schéma).

L'API expose une lecture par position : `ChunkAt(x, z)` et `BlockEntitiesIn(zone)`,
pour que `reader` n'ouvre que les fichiers nécessaires. Aucune fonction d'écriture,
aucun accès en écriture au système de fichiers.

Le format NBT est écrit à la main plutôt que repris d'une bibliothèque : F1 a confirmé
que les 13 types standard suffisent, et une dépendance externe sur un format Minecraft
versionné serait un risque pour un gain nul.

### 2.3 `reader`

Traduit une sauvegarde en `model`. C'est le seul module qui connaît les noms de champs
NBT ; aucun `"BlockEntityPos"` ne doit apparaître ailleurs.

Un extracteur par source :

| Extracteur | Source | Produit |
| --- | --- | --- |
| `tracks` | `data/create_tracks.dat` | voies, gares, signaux, trains, horaires |
| `navigator` | les deux fichiers `createrailwaysnavigator_*` | groupes de gares, temps mesurés, journal |
| `electro` | `data/electroenergetics_infrastructure.dat` | électrification |
| `world` | `region/*.mca` | blocs de gare, afficheurs, équipements |
| `mods` | `level.dat` | liste déclarée des mods |

Chaque extracteur dépendant d'un mod implémente une interface et n'est appelé que si la
détection l'active (§4). `tracks` est le seul obligatoire : sans Create, il n'y a pas
de réseau.

### 2.4 `store`

Le fichier projet SQLite, un par map, en Go pur (`modernc.org/sqlite`) pour respecter
l'interdiction du cgo.

Deux familles de données strictement séparées :

- **extraites** — régénérées à chaque import, jamais éditées à la main ;
- **saisies** — réseaux, règles, noms et couleurs de lignes, types de stations, noms de
  compositions, livrées, corrections de rôle de wagon.

La séparation est physique : les tables extraites peuvent être vidées et reconstruites
sans toucher aux tables saisies, qui référencent les UUID.

Schéma fixé en F4 : [`modele-donnees.md`](modele-donnees.md), exécutable dans
[`internal/store/schema.sql`](../internal/store/schema.sql). Trois préfixes — `extrait_`, `saisi_`,
`sync_` — et un invariant que ce module doit préserver : **aucune clé étrangère de
`saisi_*` vers `extrait_*`**, faute de quoi un réimport détruirait les données saisies
ou ne pourrait plus régénérer les tables extraites. Le rattachement est vérifié par
requête, et une donnée orpheline devient un conflit.

Ce module porte en outre :

- la **synchronisation** — comparaison entre l'état importé et l'état enregistré,
  rapport de changements, détection des conflits touchant une donnée saisie ;
- la **résolution des conflits** (garder, rattacher ailleurs, supprimer), dans le
  paquet `conflict` : il ne lit que la base du projet, et `sync` (détection) comme
  `ui` (écrans) l'importent, en partageant sa liste des tables saisies ;
- l'**export et le réimport YAML** des données saisies (décision D-04), toujours
  explicites, avec validation du fichier relu.

### 2.5 `analysis`

Tous les calculs, sans aucune entrée/sortie. Un module de fonctions pures, donc
testable sans sauvegarde ni base.

- **Lignes** : déduction depuis les horaires quand Navigator ne les fournit pas,
  rattachement des trains, distinction arrêt / point de passage sur le couple
  (ligne, station).
- **Temps** : mesure Navigator quand elle existe, estimation géométrique en repli.
  La source retenue est indiquée avec le résultat.
- **Règles** : vérification par réseau, avec trois niveaux de signalement.
- **Flux** : occupation des cantons, conflits, intervalle minimal, optimiseur.

### 2.6 `render`

Production des fichiers de sortie, dans un dossier de sortie distinct de la map :
PNG d'aperçu, datapack et resource pack du Tableau Minecraft.

Il porte aussi la **mise en plan** qui alimente la carte interactive de `ui` (écart
E-07) : la schématisation en segments à 0°, 45° ou 90° et le placement des lignes
parallèles. Cette géométrie est calculée en Go, pas en JavaScript, pour deux raisons —
elle est testable, et elle est **partagée** entre le PNG, le Tableau Minecraft et la
vue à l'écran, qui doivent montrer le même plan.

La vue géographique ne demande aucune mise en plan : elle utilise les coordonnées
réelles du monde, déjà présentes dans `model`.

### 2.7 `ui`

L'interface en onglets et le mode technique. Elle ne lit que `store` et `analysis`,
jamais la sauvegarde. C'est ce qui la rend remplaçable sans toucher au reste.

Technologie fixée en F3 (décision D-02), puis révisée au lot 2 (écart E-18) :
**pages HTML embarquées par `embed.FS`, servies par un `http.Handler`** que la
fenêtre de l'application appelle en mémoire. Il n'y a ni port ouvert ni navigateur.
La fenêtre vit dans le paquet `window` : Wails sous Windows, GTK et WebKit2GTK
chargés par `purego` sous Linux, sans cgo dans les deux cas. Deux conséquences sur
ce module :

- Il expose une **API JSON** et ne décide d'aucune mise en forme côté Go. La frontière
  avec `analysis` et `store` est donc explicite, ce qui sert la remplaçabilité voulue
  ici.
- Ni cadriciel JavaScript ni étape de construction front : le dépôt reste un projet Go
  pur. Le SVG éventuel est produit côté serveur, pour que la logique reste testable.

Justification complète dans [`choix-interface.md`](choix-interface.md).

---

## 3. Déroulé d'un import

```
1. Ouvrir la sauvegarde en lecture seule
2. Lire level.dat                      → liste déclarée des mods
3. Détecter les mods                   → absent / déclaré sans données / actif
4. Lire create_tracks.dat              → voies, gares, signaux, trains, horaires
5. Lire les sources des mods actifs    → Navigator, Electro Energetics
6. Lire region/, de façon ciblée       → uniquement les positions connues de l'étape 4
7. Construire le modèle                → résolution des UUID et des références
8. Comparer à l'état enregistré        → rapport de changements, conflits
9. Écrire dans le fichier projet       → tables extraites seules
```

L'étape 6 dépend de l'étape 4 : les positions viennent de `data/`, ce qui évite de
parcourir 624 Mo de régions. Aucune étape n'écrit dans la sauvegarde ; la seule
écriture du processus est l'étape 9, dans le fichier projet.

Un import est **atomique** : en cas d'échec, le fichier projet reste dans son état
précédent. Les données saisies ne sont jamais touchées par un import — elles ne
changent qu'à la résolution explicite d'un conflit.

---

## 4. Détection des mods

### 4.1 Pourquoi la liste déclarée ne suffit pas

F1 a mesuré le problème : **les deux maps déclarent exactement les mêmes 28 mods**,
alors qu'Elderland n'a ni ligne Navigator ni fichier Electro Energetics. Se fier à
`level.dat → fml/LoadingModList` activerait des fonctions sans données, donc des vues
vides.

### 4.2 Trois états

| État | Condition | Conséquence |
| --- | --- | --- |
| **absent** | non déclaré dans `level.dat` | fonctions désactivées, silencieusement |
| **déclaré sans données** | déclaré, mais aucune donnée exploitable | fonctions désactivées, **état affiché** |
| **actif** | déclaré et porteur de données | fonctions activées |

Le deuxième état est celui qui demande le plus de soin : il est normal (un mod installé
mais pas encore utilisé) et doit être montré sans passer pour une anomalie.

### 4.3 Critère par mod

| Mod | Déclaré | Données exploitables |
| --- | --- | --- |
| Create | `create` | `create_tracks.dat` présent avec au moins un `RailGraph` |
| Navigator | `createrailwaysnavigator` | au moins une ligne référencée dans un horaire, ou un `StationTag` |
| Steam 'n' Rails | `railways` | au moins un tronçon de matériau `railways:*`, ou un point `railways:*` |
| Electro Energetics | `electroenergetics` | `electroenergetics_infrastructure.dat` présent avec au moins un `Device` ou `Node` |
| Numismatics | `numismatics` | au moins un bloc `numismatics:vendor` |
| Interiors | `interiors` | au moins un bloc de banquette dans une contraption de wagon |

Deux pièges relevés en F1 :

- **Electro Energetics écrit dans les trains de Create** (`CEEPantographs`,
  `CEEHasElectricMotor`, `CEEAccumulators`), et ces champs existent même quand le mod
  n'est pas utilisé. C'est leur **contenu** qui tranche, jamais leur présence.
- **Navigator peut être installé sans aucune ligne** : c'est le cas d'Elderland. Le
  critère porte sur les lignes référencées dans les horaires, pas sur l'existence des
  fichiers Navigator, qui sont créés dès l'installation.

### 4.4 Effet sur les fonctions

Chaque capacité dépendante déclare le mod qu'elle requiert. Quand il n'est pas actif,
la fonction est désactivée et l'interface le dit, plutôt que d'afficher un résultat
vide.

Une exception importante : **les lignes ne dépendent pas de Navigator.** Quand il n'est
pas actif, `analysis` les déduit des horaires Create. C'est l'écart E-04, et c'est ce
qui rend l'outil utilisable sur toute map Create.

---

## 5. Tests

- `nbt` : jeux d'octets construits à la main, un par type de tag, plus les trois
  schémas de compression Anvil.
- `reader` : extraction sur l'extrait figé de `testdata/`, comparée à un modèle attendu.
- `model` : sérialisation et décodage des UUID.
- `analysis` : fonctions pures, testées sur des modèles construits en mémoire, sans
  sauvegarde.
- `store` : base temporaire, création du schéma, cycle import / modification / import.

**Test de non-régression de la lecture seule** : relever l'empreinte de chaque fichier
de la sauvegarde avant et après un import complet, et échouer à la moindre différence.
C'est la recette R-07, exécutée en CI et pas seulement à la main. Au lot 0, où aucun
import n'existe encore, c'est R-07 bis qui en tient lieu : même vérification, sur
l'extrait figé de `testdata/`.

---

## 6. Arborescence

```
cmd/metro-planner/        point d'entrée
internal/
  model/                  types du domaine
  nbt/                    décodage NBT et Anvil
  reader/                 extraction depuis une sauvegarde
    tracks/ navigator/ electro/ world/ mods/
  store/                  fichier projet SQLite
    schema.sql            schéma embarqué par go:embed
  analysis/               lignes, règles, flux
  render/                 PNG et Tableaux Minecraft
  ui/                     interface web locale : serveur HTTP + embed.FS (D-02)
    web/                  HTML, CSS et JS embarqués
  arch/                   tests des règles de dépendance ci-dessus
testdata/                 extrait figé des deux maps
docs/                     plan, exploration, documents de lot
  maquettes/              maquettes des écrans (F5)
tools/                    outils de préparation, hors du module principal
```

Tout le code de l'outil est sous `internal/` : aucune API publique n'est promise tant
que l'outil n'est pas stabilisé.

`tools/` est à part et ne fait pas partie de l'outil. Il a son propre `go.mod`,
ce qui le tient hors du module principal : il ne peut donc ni être importé par
erreur, ni peser sur les dépendances de l'outil. `tools/prune-region/` sert à
préparer l'extrait `testdata/`.

**Contrepartie** : `go vet ./...` et `go test ./...` s'arrêtent au module principal,
donc ce module n'est pas compilé par ces commandes. La CI le construit dans une
étape distincte, faute de quoi il se dégraderait sans que rien ne le signale.

---

## 7. Points laissés ouverts

| # | Question | Tranché en |
| --- | --- | --- |
| A-01 | Technologie de `ui` | **Tranché** en F3 : web locale (D-02) |
| A-02 | Schéma détaillé de `store` | **Tranché** en F4 : [`modele-donnees.md`](modele-donnees.md) |
| A-03 | Faut-il paralléliser la lecture des régions ? À mesurer sur l'extrait avant d'optimiser. | lot 1 |
| A-04 | `create_parallel_tracks` : aucun block entity à son nom, rôle à qualifier (L-08) | lot 1 |
