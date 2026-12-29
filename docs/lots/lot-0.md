# Lot 0 : Préparation

Statut : **livré, recette complète** · Démarré le 12/12/2026 · Terminé le 14/12/2026
Branche : `lot/0`

> Le `CLAUDE.md` prévoit que « le lot 0 se fait sur `main` ». Le travail a en fait été
> mené sur `lot/0`. L'écart est sans conséquence — il reste à fusionner — mais il est
> noté ici plutôt que passé sous silence.

Ce lot prépare l'application avant d'écrire le code des fonctionnalités.
Il se termine quand l'architecture, le modèle de données et les maquettes sont validés par Tristan.

Aucune fonctionnalité utilisateur n'est livrée dans ce lot : les livrables sont des
documents, un squelette de dépôt et l'extrait `testdata/`.

---

## 1. Spécifications

### 1.1 Périmètre

| Inclus | Exclu |
| --- | --- |
| Exploration des deux maps et relevé des structures de données réelles | Toute lecture définitive et testée (lot 1) |
| Choix de la technologie d'interface | Implémentation des écrans (lots 2 et suivants) |
| Architecture en modules et règles de dépendance | Code des modules eux-mêmes |
| Schéma du fichier projet SQLite | Migrations et import réel (lot 1) |
| Maquettes des onglets et du mode technique | Intégration des maquettes |
| Squelette du dépôt, conventions, CI, build | Fonctionnalités métier |

### 1.2 Découpage en fonctionnalités

Six fonctionnalités, conformes aux six tâches du plan (écart E-03 refusé).
L'ordre tient compte d'une contrainte forte : **le choix de l'interface est pris
après l'exploration des maps** (décision D-01), donc F1 précède F3, et F2 doit
rester neutre vis-à-vis de l'interface.

| # | Fonctionnalité | Dépend de | Livrable | État |
| --- | --- | --- | --- | --- |
| F1 | Exploration des données des maps | — | [`docs/exploration-maps.md`](../exploration-maps.md) | **validé** (12/12, complété le 14/12) |
| F2 | Architecture en modules | F1 | [`docs/architecture.md`](../architecture.md) | **validé** (14/12) |
| F3 | Choix de la technologie d'interface | F1, F2 | [`docs/choix-interface.md`](../choix-interface.md) | **validé** (14/12) |
| F4 | Modèle de données du fichier projet | F1, F2 | [`docs/modele-donnees.md`](../modele-donnees.md) + [`schema.sql`](../../internal/store/schema.sql) | **validé** (14/12) |
| F5 | Design de l'interface | F3, F4 | [`docs/maquettes/`](../maquettes/) | **validé** (14/12) |
| F6 | Mise en place | — | squelette Go, `README`, CI, build, `testdata/` | **livrée** (14/12) |

**La détection des mods** est *conçue* dans F2 (architecture) ; sa recette, R-05 et
R-06, relève du lot 1 (§4.2). **La CI et le build** font partie de F6. Ces deux
sujets ne sont pas des fonctionnalités distinctes, conformément au découpage du plan.

F1 et F6 sont indépendantes et peuvent avancer en parallèle.

---

### F1 — Exploration des données des maps ✅

**Livrable** : [`docs/exploration-maps.md`](../exploration-maps.md) — relevé du 12/12/2026.

Confirmer ce que Create, Navigator et les autres mods enregistrent réellement, et
sous quelle forme. C'est la fonctionnalité qui conditionne tout le reste du lot.

| Map | Rôle | `create_tracks.dat` | Lignes Navigator |
| --- | --- | --- | --- |
| `Elderland` | map de test | 37 Ko | 0 |
| `Midway` | map principale | 1,45 Mo | 10 |

> **Mise à jour du 14/12/2026** : `Elderland` a été enrichie d'un point de passage. Elle
> compte désormais 2 graphes, 9 gares, 3 trains et 61 cantons. Les chiffres ci-dessus
> sont ceux du relevé du 12/12.

**Résultats principaux** — détail dans le document :

1. L'outil **peut fonctionner sans Navigator** : les horaires Create portent la
   desserte ordonnée, les temps d'arrêt et la nature cyclique du parcours. D'où
   l'écart **E-04** (source de lignes à trois origines).
2. Le rattachement train → ligne est dans les **horaires Create**, via l'instruction
   `createrailwaysnavigator:travel_section`, et non dans un fichier Navigator :
   `TrainLines` porte le nom et la couleur des 10 lignes de Midway, et rien sur
   Elderland. La **desserte**, elle, n'y est pas : elle se lit dans les horaires
   (corrigé le 15/12/2026).
3. Les **horaires sont la source de vérité** pour la liste des lignes ; le journal
   des départs est un historique qui contient des lignes supprimées.
4. Navigator fournit des **temps mesurés en jeu** (`Dwell`, `Leg`, `TotalDuration`),
   préférables aux estimations géométriques prévues aux lots 2 et 6.
5. La **détection des mods exige présence + données utiles** : les deux maps
   déclarent les mêmes 28 mods pour des contenus très différents (décision D-03).
6. Les **places** sont pré-comptées par Create dans `Contraption/Seats` — 3 217 sur
   Midway (corrigé le 15/12/2026). Seuls le stockage et le détail sièges / banquettes
   demandent de parcourir les blocs.
7. **Une ligne = un UUID, deux sens dans un horaire cyclique** est le modèle cible,
   confirmé par la refonte de la ligne D. Pas de rapprochement de sens à implémenter.

8. Un **point de passage** est un attribut de l'arrêt dans l'horaire — une station
   ordinaire déclarée comme telle — et non un type de station ni une instruction
   dédiée. Le modèle le rattache au couple (ligne, station). Aucune des deux maps
   n'en contient encore (L-02).

9. **Nom et couleur d'une ligne n'existent nulle part dans la sauvegarde** (L-01,
   L-03). Recherche menée sur `data/` et `region/` : gares, groupes de gares et
   afficheurs de quai sont tous dépourvus de référence de ligne. Ils relèvent donc de
   la **saisie manuelle**, rattachée à l'UUID. Plus aucune lacune ne bloque le lot 2.
10. Les **gares sont dans `create_tracks.dat`** (`RailGraphs[].Points`), avec nom,
    UUID et position du bloc ; le bloc `create:track_station` du monde ne porte pas
    de nom. Les **groupes de gares** de Navigator (`StationTags`) fournissent nom de
    gare et libellé de quai, donnée attendue pour les correspondances.
11. `region/` exploré : 1 917 afficheurs Navigator, 264 signaux, 129 blocs de gare,
    **136 `numismatics:vendor`** et **2 291 `escalated:walkway`** — le mod des
    escalators est `escalated`, absent du `CLAUDE.md`, les tapis roulants de Create
    couvrant les autres cas (L-09). Ces équipements **ne sont pas nécessairement
    rattachés à une gare** : leur prise en charge est renvoyée aux lots 4 et 7 (L-10).

**Lacunes restantes, aucune bloquante** : mesure des quais, équipements et relief
dans `region/` (L-04), table matériau → écartement (L-05), plage des vitesses (L-06),
rôle de `create_parallel_tracks` (L-08), identification des portiques (L-09),
rattachement des équipements hors gare (L-10).

**Validation** : F1 validée par Tristan le 13/12/2026.

**Outil** : prototype jetable de lecture NBT (gzip + 13 types de tags) et décodeur
d'UUID, conservés hors du dépôt. Lecture seule, aucune écriture.

---

### F2 — Architecture en modules ✅

**Livrable** : [`docs/architecture.md`](../architecture.md) — rédigé le 13/12/2026,
**validé par Tristan le 14/12/2026**.

Découper l'application, fixer les règles de dépendance et arrêter la stratégie de
détection des mods.

Modules prévus :

| Module | Rôle |
| --- | --- |
| `nbt` | Lecture bas niveau NBT et région, strictement en lecture seule |
| `reader` | Extraction des données Create, Navigator, Steam 'n' Rails, Electro Energetics |
| `model` | Modèle de données en mémoire, indépendant du format de la map |
| `store` | Fichier projet SQLite, données extraites et données saisies |
| `analysis` | Lignes, horaires, règles, flux, optimiseur |
| `render` | Cartes PNG et Tableaux Minecraft |
| `ui` | Interface en onglets |

**Règles de dépendance** :

- Le sens des dépendances est unique : `ui` → `analysis` → `store` → `model` ← `reader` → `nbt`.
- `model` ne dépend d'aucun autre module : c'est le socle.
- `ui` ne lit jamais la map directement.
- **La règle de lecture seule est portée par `nbt` et `reader`** : ces modules
  n'exposent aucune écriture, ce qui rend la règle structurelle et non déclarative.
- Les fonctions dépendantes d'un mod sont isolées derrière une interface, activée
  selon la détection ci-dessous.

**Détection des mods** (décision D-03, étayée par F1) :

- `level.dat → fml/LoadingModList` donne les `ModId` et `ModVersion` déclarés, mais
  **ne suffit pas** : les deux maps déclarent les mêmes 28 mods alors qu'Elderland
  n'a ni lignes Navigator ni fichier Electro Energetics.
- Un mod est donc « actif » seulement s'il est déclaré **et** porte des données
  exploitables. Trois états à distinguer : absent, déclaré sans données, actif.
- La recherche de données doit regarder plusieurs endroits : Electro Energetics
  écrit à la fois son propre fichier **et** des champs dans les trains de Create
  (`CEEPantographs`, `CEEHasElectricMotor`, `CEEAccumulators`), présents même quand
  le mod n'est pas utilisé — c'est leur **contenu** qui tranche, pas leur présence.
- `create_parallel_tracks` est déclaré sur les deux maps mais absent du plan : à
  qualifier (lacune L-08).

**Contrainte** : l'architecture doit rester valable quelle que soit la technologie
d'interface retenue en F3. `ui` est donc remplaçable sans toucher aux autres modules.

**Fait quand** : `docs/architecture.md` décrit les modules, leurs dépendances, le
flux d'un import et la détection des mods, et Tristan l'a validé.

---

### F3 — Choix de la technologie d'interface ✅

**Livrables** : [`docs/choix-interface.md`](../choix-interface.md) — mesures du
13/12/2026. Les trois prototypes étaient jetables et ne sont pas versionnés.

Trancher la question ouverte n°1 du plan, **après** F1 et F2.

- Candidats : interface web locale servie par l'exécutable (serveur HTTP + `embed.FS`)
  ou application de bureau native (Fyne, Wails).
- Critères de décision, renseignés avec les volumes réels issus de F1 :
  nombre d'objets à afficher (Midway : 22 graphes de voies, 3 334 cantons, 38 trains,
  76 quais, 10 lignes), respect de la règle « pas de cgo », simplicité de la
  compilation croisée Windows et Linux, rendu du plan schématique du lot 5, rendu
  des tableaux d'horaires du lot 2.
- Un prototype est construit **pour chacun des trois candidats**, pour vérifier la
  compilation croisée avant de figer le choix.

**Résultat** — décision **D-02** : interface web locale. **Révisée au lot 2 par l'écart E-18** (29/12/2026) : les mêmes pages s'affichent désormais dans une fenêtre d'application, sans navigateur ni serveur réseau.

| Candidat | Windows sans cgo | Linux sans cgo | Modules |
| --- | --- | --- | --- |
| **Web locale** | ✅ | ✅ (+ arm64) | **1** |
| Fyne | ❌ OpenGL en cgo | ❌ OpenGL en cgo | 65 |
| Wails | ✅ | ❌ GTK+3 et WebKitGTK | 111 |

Deux constats ont pesé plus que prévu :

1. **L'interface a besoin d'une carte interactive à deux vues** — schématique et
   géographique — distincte des fichiers produits par `render` au lot 5 (écart
   **E-07**, ajouté le 14/12/2026). J'avais d'abord conclu l'inverse, en jugeant que
   l'interface n'aurait qu'à afficher un PNG : c'était vrai du seul lot 5, pas des
   détails spatiaux du lot 4. La conclusion sur la technologie ne change pas — SVG et
   zoom sont natifs au navigateur — mais l'argument est désormais en faveur du web, et
   non neutre.
2. **Un `go build` qui réussit ne prouve rien sur un projet sans cgo.** Le premier
   prototype Wails compilait pour Linux tout en n'embarquant **aucun** pilote
   graphique, le vrai pilote étant derrière le tag `production`. D'où le point
   **I-03** renvoyé à F6 : la CI doit exécuter les binaires, pas seulement les
   compiler.

**Fait quand** : la décision D-02 est écrite et justifiée en partie 2, et le
prototype compile pour Windows et Linux sans cgo. ✅ — vérifié le 13/12/2026 :
trois cibles compilées (Windows amd64, Linux amd64, Linux arm64), `go list -m all`
réduit au seul module, zéro paquet cgo lié, et exécution contrôlée (page, API JSON,
écoute restreinte à `127.0.0.1` confirmée par `netstat`). **Validé par Tristan le 14/12/2026.**

---

### F4 — Modèle de données du fichier projet ✅

**Livrables** : [`docs/modele-donnees.md`](../modele-donnees.md) et le schéma
exécutable [`internal/store/schema.sql`](../../internal/store/schema.sql) — 14/12/2026.

Définir le schéma SQLite, en séparant nettement les deux familles de données.

- **Données extraites** : régénérées à chaque import, jamais éditées à la main.
- **Données saisies** : réseaux, règles, types de stations, noms de compositions,
  livrées, corrections de rôle de wagon.
- Les données saisies sont rattachées aux **identifiants stables de Create** — des
  `TAG_Int_Array` de 4 entiers signés big-endian à décoder en UUID (confirmé en F1),
  jamais aux noms.
- **Origine des lignes** (écart E-04) : chaque ligne porte sa source — Navigator,
  déduite des horaires Create, ou saisie manuelle.
- **Statut des lignes** : actif ou historique, puisque le journal des départs
  conserve des lignes supprimées (F1 §4.3).
- Table de métadonnées : version du schéma, date du dernier import, mods détectés
  avec leur état sur trois niveaux.
- Prévoir dès maintenant les tables de **synchronisation** du lot 1 : rapport de
  changements et conflits à résoudre.
- Prévoir les **temps mesurés** par Navigator (`Dwell`, `Leg`, `TotalDuration`) à
  côté des temps estimés, les deux sources devant coexister (F1 §6).
- Structure prévue pour gérer plus tard plusieurs projets et l'export d'un projet.
- SQLite en Go pur (`modernc.org/sqlite`), conformément à la règle « pas de cgo ».


**Question ouverte tranchée** — décision **D-04** du 14/12/2026 : les données saisies
**s'exportent et se réimportent en YAML**. Choix de Tristan ; justification en partie 2.

**Résultat** : 34 tables, 12 index, 2 vues. Trois familles jamais mélangées —
`extrait_*` régénérée à chaque import, `saisi_*` jamais touchée par un import,
`sync_*` pour les imports, conflits et échanges.

L'invariant central est qu'**aucune table `saisi_*` ne porte de clé étrangère vers une
table `extrait_*`** : avec `ON DELETE CASCADE` un réimport détruirait les données
saisies, avec `RESTRICT` il ne pourrait pas régénérer les tables extraites. Le
rattachement est donc vérifié par requête, et une donnée devenue orpheline devient un
conflit au lieu de disparaître.

**Fait quand** : `docs/modele-donnees.md` et un `schema.sql` commenté existent, et le
schéma couvre les besoins des lots 1 à 3 sans modification prévisible. ✅ — vérifié le
14/12/2026 en **exécutant** le schéma sur une base `modernc.org/sqlite` : 35 contraintes
testées (valides et invalides) toutes conformes, survie des données saisies à un
réimport complet avec renommage et suppression de gare, composition retrouvée malgré
réattribution de son identifiant, et 2,65 Mo aux volumes de Midway avec dix fois le
nombre de tronçons relevés. **Validé par Tristan le 14/12/2026.**

---

### F5 — Design de l'interface ✅

Dessiner les écrans principaux, dans la technologie retenue en F3.

- Onglets principaux : Lignes, Trains, Réseaux, Carte, Flux. **Cette liste est une
  proposition de F5, pas une donnée du plan** : le plan dit seulement « organisée en
  onglets, avec un interrupteur vers le mode technique ». Elle est donc à valider.
- **Carte interactive à deux vues** (écart E-07) : schématique pour la lecture du
  réseau, géographique aux vraies coordonnées pour les données spatiales du lot 4
  (altitude, pentes, souterrain / sol / viaduc, électrification, cantons). Maquetter le
  passage de l'une à l'autre, la sélection d'une station et la lecture d'un tronçon.
  Les **données affichées** restent au périmètre du lot 4 : F5 ne décide que de leur
  support visuel.
- Interrupteur du mode technique et son effet sur chaque onglet.
- Écran d'import d'une map et affichage du rapport de changements.
- Affichage de l'**origine** et du **statut** de chaque ligne (E-04), une ligne
  déduite d'un horaire n'ayant ni nom ni couleur d'origine.
- Ouverture automatique du navigateur au démarrage, ou simple affichage de l'URL
  (point I-01 venu de F3).
- Pagination ou filtrage de la liste des 3 334 cantons en mode technique (point I-02
  venu de F3) : c'est le seul tableau volumineux de l'outil.
- Niveau de détail : structure et navigation, pas de finition graphique.

**Livrable** : [`docs/maquettes/`](../maquettes/) — 8 maquettes, 14/12/2026.

**Structure retenue** — **carte au centre, panneau latéral**, choisie par Tristan le
14/12/2026 parmi trois propositions. L'outil sert à planifier un réseau dans l'espace :
la carte est donc permanente, et le panneau latéral assure à la fois la navigation et le
filtrage.

Cette structure avait un défaut signalé avant le choix : les tableaux denses y sont à
l'étroit, or l'outil en comporte deux (horaires du lot 2, 3 334 cantons du lot 4). Il est
résolu par un **volet détail** qui s'ouvre en pleine largeur par-dessus la carte et se
referme, la sélection conservée.

| Maquette | Écran |
| --- | --- |
| `01-structure.md` | Structure, volet détail, affichage des mods inactifs |
| `02-lignes.md` | Lignes, fiche, horaire, incohérences, horaires par gare |
| `03-trains.md` | Trains, wagons, compositions, critère d'électrification |
| `04-reseaux.md` | Réseaux, règles par famille, signalements |
| `05-carte.md` | Les deux vues, couches, sélection, export du plan |
| `06-flux.md` | Occupation, goulets, optimiseur |
| `07-import.md` | Import, mods détectés, conflits, export YAML |
| `08-mode-technique.md` | Interrupteur, types de stations, cantons paginés |

**Points ouverts tranchés** :

- **I-01** — le navigateur **s'ouvre automatiquement**, avec un drapeau `-no-browser`
  pour les scripts, sessions distantes et la CI. L'URL reste affichée dans tous les cas :
  c'est le seul moyen de connaître un port attribué par le système, et le recours si
  l'ouverture échoue. **Implémenté et vérifié** le 14/12/2026, la CI utilise le drapeau.
- **I-02** — pour les 3 334 cantons : **filtrage d'abord, pagination ensuite**.
  Parcourir 67 pages n'a pas de sens ; ce qu'on cherche, ce sont les cantons partagés ou
  saturés. Le tri par occupation met en tête ce qui contraint le réseau, ce qui rejoint
  l'optimiseur du lot 6.
- **I-05** — les deux vues de la carte sont un **commutateur dans la carte permanente**,
  et non deux onglets : la structure retenue rend la question sans objet.

**Trois informations sont visibles en permanence**, parce qu'elles changent
l'interprétation de tout le reste : l'**origine** d'une ligne (E-04), son **statut**
actif ou historique (D-05), et le caractère **mesuré ou estimé** de chaque temps (E-05).

**Fait quand** : les maquettes couvrent les cinq onglets et le mode technique, et
Tristan les a validées. ✅ — les huit maquettes couvrent les cinq domaines, le mode
technique, l'import et la carte. **Validé par Tristan le 14/12/2026.**

---

### F6 — Mise en place ✅

Squelette du dépôt, conventions, outils de build et tests automatiques.

**Dépôt et conventions**

- `go.mod` (module `github.com/Jersey276/create-metro-planner`, Go 1.25).
- Arborescence : `cmd/metro-planner/`, `internal/`, `docs/`, `testdata/`.
- `.gitignore` : binaires, fichiers projet SQLite générés, dossiers de sortie.
- Conventions : nommage en anglais dans le code, commentaires et documents en français.
- `README.md` complété : objet de l'outil, état d'avancement, comment construire.

**Données de test** (écart E-02)

- Extrait réduit des deux maps sous `testdata/`, contenant les fichiers `data/`
  utiles **et quelques fichiers `region/` réels**, pour que les tests puissent lire
  les blocs (quais, caténaires).
- L'extrait est figé : il sert de jeu de test reproductible, là où les maps en jeu
  continuent d'évoluer.
- ✅ **Point de passage ajouté en jeu** sur `Elderland` le 14/12/2026 par Tristan, et
  relevé le jour même : l'instruction est `railways:waypoint_destination` (Steam 'n'
  Rails). C'était le seul enrichissement requis — l'extrait peut désormais être figé.

**CI et build**

- Workflow GitHub Actions : `go vet`, lint, `go test ./...` sur chaque PR.
- Build des exécutables Windows et Linux sur les PR de lot vers `main`.
- Vérification explicite de l'absence de cgo (`CGO_ENABLED=0`).
- **Exécution** des binaires produits, et pas seulement leur compilation (point I-03
  venu de F3) : un `go build` qui réussit peut produire un binaire dont un paquet a
  été silencieusement exclu par contrainte de build. Vérifier au minimum que
  l'exécutable démarre, sert sa page et répond sur son API.
- Modèle de PR avec la case à cocher de recette manuelle.

**Livrables** : squelette Go (`cmd/`, `internal/`), `README.md`, `.gitignore`,
`.golangci.yml`, workflow CI, modèle de PR et extrait `testdata/` — 14/12/2026.

| Élément | État |
| --- | --- |
| Squelette des 7 modules de F2, avec leurs invariants documentés | ✅ |
| Point d'entrée servant l'interface web locale (D-02) | ✅ |
| `README.md`, `.gitignore`, `.golangci.yml`, modèle de PR | ✅ |
| Workflow CI : format, `vet`, lint, tests, build croisé, exécution | ✅ |
| Extrait `testdata/` — 3,3 Mo | ✅ |

**Tests mis en place au-delà du strict périmètre**, parce qu'ils gardent des règles
que rien d'autre ne protège :

- `internal/arch/dependencies_test.go` — les quatre règles de dépendance de F2 :
  `ui` n'importe ni `nbt` ni `reader`, `model` et `nbt` ne dépendent de rien,
  `analysis` ne fait aucune entrée/sortie. **Vérifié que ces tests mordent** : un
  import de `nbt` ajouté dans `ui` les fait échouer.
- `internal/reader/readonly_test.go` — empreinte SHA-256 de chaque fichier de la
  sauvegarde avant et après extraction. Il s'ignore si l'extrait est absent plutôt que
  de se déclarer passant : un test de sécurité qui ne vérifie rien serait pire que pas
  de test.
- `internal/ui/server_test.go` — la page embarquée est réellement servie et l'écoute
  reste locale. C'est le test qui aurait détecté le faux positif de F3.

**Extrait `testdata/` constitué le 14/12/2026** — 3,3 Mo, après que Tristan a ajouté le
point de passage manquant (lacune **L-02** levée, écart **E-06** retiré).

| Map | Contenu | Taille |
| --- | --- | --- |
| `elderland` | `level.dat`, 3 fichiers `data/`, **3 régions élaguées** | 1,7 Mo |
| `midway` | `level.dat`, 4 fichiers `data/`, **sans région** | 1,6 Mo |

Deux décisions sur cet extrait :

1. **Les régions d'`Elderland` ont été élaguées** plutôt que versées telles quelles :
   359 Mo au total, et un `.mca` ne se compresse pas — il est déjà compressé chunk par
   chunk (mesuré : `gzip -9` ne gagne que 0,7 %). L'outil
   [`tools/prune-region`](../../tools/prune-region/) ne conserve que les chunks portant
   un bloc Create, plus un chunk de marge : **29 Mo → 1,6 Mo**. **Vérifié sans perte**
   en comparant les décomptes avant et après — 9 gares, 20 signaux, 97 voies, identiques.
   Un fichier de la bonne taille n'étant pas forcément complet, c'est cette comparaison
   qui valide l'élagage, pas le gain de poids.
2. **`Midway` n'a pas de `region/`**, choix de Tristan : ses 113 gares couvrent 32
   régions pour 624 Mo, soit 15 à 40 Mo même élaguées — un poids que le dépôt porterait
   définitivement, pour chaque clone. `Elderland` couvre déjà la lecture des blocs.

Deux tests encadrent l'extrait :

- `internal/reader/readonly_test.go` s'applique désormais **aux deux maps** et ne
  s'ignore plus. **Vérifié qu'il mord** : une écriture volontaire le fait échouer
  (« le nombre de fichiers a changé : 7 puis 8 »).
- `internal/reader/testdata_test.go` vérifie que l'extrait est **complet**, pour qu'un
  fichier manquant se signale ici plutôt que par un test sans rapport dans un lot
  ultérieur.

**Fait quand** : `go build ./...` passe, la CI est au vert sur une PR de test, et les
deux exécutables sont produits. ✅ — `go build`, `go vet`, `gofmt` et `go test` passent
localement, le build croisé produit les deux exécutables, et l'exécution du binaire a
été vérifiée comme le fera la CI (démarrage, page servie, port local). L'extrait
`testdata/` est constitué et ses tests passent. **Seule réserve : la CI elle-même n'a
pas encore tourné**, cela demandant une PR, donc un commit — qui revient à Tristan.

---

### 1.3 Choix techniques du lot

- Go 1.25, module `github.com/Jersey276/create-metro-planner`.
- `CGO_ENABLED=0` imposé partout, y compris en CI.
- Lecture NBT écrite à la main : les formats sont simples et stables, et une
  dépendance externe sur un format Minecraft versionné est un risque inutile.
  **Confirmé en F1** : gzip + les 13 types de tags standard suffisent sur les deux
  maps, aucun format propriétaire rencontré.
- Le `CLAUDE.md` prévoit que le lot 0 se fasse sur `main`, sans branche de lot. Le travail a en fait été mené sur `lot/0` : écart noté en tête de document, à résorber par la fusion.

---

## 2. Décisions

| # | Date | Décision | Justification |
| --- | --- | --- | --- |
| D-01 | 12/12/2026 | Le choix de la technologie d'interface est reporté après l'exploration des maps (F1). | Le volume et la forme réels des données à afficher changent les critères de choix. Décider avant reviendrait à choisir à l'aveugle. |
| D-02 | 13/12/2026 | **Interface web locale servie par l'exécutable** : serveur HTTP sur `127.0.0.1`, ressources embarquées par `embed.FS`, navigateur du système comme afficheur. Sans cadriciel JavaScript ni étape de construction front. | Seul candidat compatible avec la règle « pas de cgo » sur les deux cibles, mesuré en F3 par trois prototypes : **Fyne** échoue sur Windows et Linux (OpenGL entièrement en cgo), **Wails** échoue sur Linux (GTK+3 et WebKitGTK via `pkg-config`). La web locale compile pour Windows, Linux amd64 et Linux arm64 avec **1 seul module** (contre 65 et 111) et un binaire de 8,0–8,6 Mo. La carte interactive à deux vues (écart E-07) est par ailleurs bien servie par le web : SVG, zoom et déplacement sont natifs au navigateur. Détail dans [`docs/choix-interface.md`](../choix-interface.md). |
| D-03 | 12/12/2026 | Un mod est « actif » seulement s'il est **déclaré dans `level.dat` ET porteur de données exploitables**. Trois états : absent, déclaré sans données, actif. | Mesuré en F1 : les deux maps déclarent les mêmes 28 mods, alors qu'Elderland n'a ni ligne Navigator ni fichier Electro Energetics. La liste déclarée seule activerait des fonctions sans données. |
| D-04 | 14/12/2026 | Les données saisies **s'exportent et se réimportent en YAML**. SQLite reste la source de vérité ; le YAML est un format d'échange, pas un second entrepôt, et le réimport est toujours explicite. | Tranché par Tristan (question ouverte n°2 du plan). L'export apporte une sauvegarde lisible et suivie dans Git, la saisie en masse au clavier et un recours si la base est corrompue. **YAML plutôt que JSON** parce que l'intérêt de l'export est d'être lu et modifié à la main : YAML accepte les commentaires — précieux pour justifier un seuil de règle — et se relit mieux dans un diff. Coût provisionné au schéma : `sync_export` (avec une `format_version` distincte de celle du schéma) et `sync_export_issue` pour qu'un fichier édité à la main ne soit jamais appliqué partiellement en silence. |
| D-05 | 12/12/2026 | Les **horaires Create** sont la source de vérité de la liste des lignes ; le journal des départs n'est qu'un historique. | Mesuré en F1 : le journal conserve les deux anciens UUID de la ligne D refondue, qui ne sont plus dans aucun horaire. |

---

## 3. Écarts avec le plan initial

> Tout écart doit être validé par Tristan avant d'être appliqué.

| # | Écart | Statut |
| --- | --- | --- |
| E-01 | Le plan prévoyait « une map à 1 ligne, puis une map à 5 lignes ». Les maps réelles sont `Elderland` (test : 0 ligne Navigator, 2 quais, 1 train suivi) et `Midway` (principale : 10 lignes actives, 76 quais, 38 trains). Vérifié en F1 par décompte des UUID de ligne. | **Validé** le 12/12/2026 |
| E-02 | Le `CLAUDE.md` prévoit une map de test « versionnée dans le dépôt ». Les maps sont des sauvegardes complètes de plusieurs Mo. Retenu : un extrait réduit sous `testdata/`, avec les fichiers `data/` utiles **et quelques fichiers `region/` réels** pour que les tests puissent lire les blocs. | **Validé** le 12/12/2026 |
| E-03 | Proposition de passer de six à huit fonctionnalités, en sortant la détection des mods et la CI de « Mise en place ». | **Refusé** le 12/12/2026 — découpage maintenu à six fonctionnalités, conforme au plan. La détection des mods est traitée dans F2, la CI dans F6. |
| E-04 | Le plan affirme au lot 2 que « les lignes viennent de Navigator, et chaque train est rattaché à une ligne via Navigator ». F1 montre qu'Elderland n'a aucune ligne Navigator, tout en ayant un horaire Create complet. Retenu : le modèle porte l'**origine** de chaque ligne — Navigator, déduite des horaires Create, ou saisie manuelle — par ordre de priorité. L'outil reste utile sur toute map Create ; Navigator devient un enrichissement, pas un prérequis. **Conséquence** : le lot 2 doit implémenter la déduction de lignes depuis les horaires, ce qui élargit son périmètre. **Rectification du 15/12/2026** : l'argument « `TrainLines` est vide sur les deux maps » était faux — ce compound porte le nom et la couleur des 10 lignes de Midway. L'écart tient malgré tout sur son second argument, intact : Elderland n'a aucune ligne Navigator tout en ayant un horaire Create complet. La conclusion — origine portée par chaque ligne, Navigator en enrichissement — est inchangée ; seules les lacunes L-01 et L-03 sont révisées. | **Validé** le 12/12/2026 |
| E-05 | Le plan prévoit au lot 2 des temps de parcours « estimés à partir de la longueur des voies et de la vitesse des trains ». F1 montre que Navigator **mesure** déjà ces temps en jeu (`Dwell`, `Leg`, `TotalDuration`), accélérations et arrêts aux signaux compris. Retenu : la mesure quand elle existe, l'estimation en repli, les deux coexistant dans le modèle. | **Validé** le 13/12/2026 |
| E-06 | **Écart retiré le 14/12/2026 — le plan avait raison.** Le 12/12, n'ayant trouvé aucune instruction `railways:*` dans les horaires des deux maps, j'avais conclu que le mécanisme reposait sur une station ordinaire déclarée dans l'horaire, et non sur « l'instruction de Steam 'n' Rails » annoncée par le plan au lot 2. Le point de passage créé en jeu le 14/12 sur `Elderland` montre que l'instruction **existe bel et bien** : `railways:waypoint_destination`, de forme identique à `create:destination` (`Data/Text` seul), sans condition `create:delay`. Mon relevé était une conclusion tirée d'une absence : aucune des deux maps n'utilisait alors de point de passage. **Ce qui reste acquis** : l'attribut porte sur le couple (ligne, station) et non sur la station, car dans le graphe le point de passage est une `create:station` ordinaire, avec les mêmes 8 champs et aucun marqueur. Le modèle de données est donc inchangé ; seul le critère de lecture change — c'est l'`Id` de l'instruction, pas l'absence de délai. **Conséquence** : Steam 'n' Rails devient nécessaire à l'existence d'un point de passage. | **Retiré** le 14/12/2026 |
| E-07 | Le plan ne prévoit **aucune vue générale du réseau à l'écran** : le lot 5 ne produit que des fichiers (Tableau Minecraft et PNG), et le « rendu géographique simplifié » n'y est qu'une *option* du plan schématique. Or les détails du lot 4 (altitude, pentes, souterrain / sol / viaduc, tronçons électrifiés, cantons, aiguillages) ne se lisent qu'aux vraies coordonnées, qu'une carte schématique déforme par construction. Retenu : l'interface comporte une **carte interactive à deux vues distinctes** — schématique (lecture du réseau) et géographique (données spatiales du lot 4) — en plus des fichiers produits par `render`. **Conséquences** : (1) les données affichées restent au périmètre du lot 4, aucun nouveau lot n'est créé ; (2) le lot 4 précédant le lot 5, l'ordonnancement est à trancher au démarrage du lot 4 — carte construite au lot 5 avec des tableaux d'abord, ou inversion des deux lots. | **Validé** le 14/12/2026 |

---

## 4. Jeu de recette

Le lot 0 ne livrant pas de fonctionnalité utilisateur, sa recette porte sur les
livrables documentaires et sur le squelette technique.

Les cas chiffrés s'exécutent sur l'extrait figé de `testdata/` (E-02), et non sur les
maps en jeu : Midway évolue encore, notamment le regroupement à venir de la ligne F
et des deux lignes de tram.

### 4.1 Recette du lot 0

Ces cas portent sur ce que le lot 0 livre réellement. **Tous ont été exécutés et
passent.**

| # | Cas de test | Attendu | État |
| --- | --- | --- | --- |
| R-01 | `go build ./...` sur le squelette | Compile sans erreur | ✅ 14/12 |
| R-02 | Build croisé Windows et Linux avec `CGO_ENABLED=0` | Deux exécutables produits | ✅ 14/12 — trois cibles : Windows amd64, Linux amd64, Linux arm64 |
| R-02 bis | Exécution de l'exécutable produit : démarrage, page servie, réponse de l'API | L'URL locale s'affiche, la page répond, l'écoute est restreinte à `127.0.0.1` | ✅ 14/12 |
| R-07 bis | Empreinte SHA-256 des fichiers de `testdata/` avant et après exécution des tests | **Identique** | ✅ 14/12 — et vérifié que le test échoue si un fichier est ajouté |
| R-07 ter | Complétude de l'extrait `testdata/` | Les 12 fichiers attendus sont présents et non vides | ✅ 14/12 — `TestExtractIsComplete` |
| R-08 | Décodage d'un identifiant stable (`TAG_Int_Array` de 4 entiers) | UUID conforme à celui affiché en jeu | ✅ 14/12 — `TestUUIDFromInts` |
| R-14 | Règles de dépendance de l'architecture (`internal/arch`) | `ui` n'importe ni `nbt` ni `reader` ; `model` et `nbt` ne dépendent d'aucun module interne ; `analysis` ne fait aucune entrée/sortie | ✅ 14/12 |
| R-15 | Ajout délibéré d'un import interdit dans `ui` | Le test de dépendance **échoue** | ✅ 14/12 — les règles ne sont pas décoratives |
| R-16 | Démarrage sans option : le navigateur s'ouvre (I-01) | L'interface s'affiche ; l'URL reste visible dans le terminal | ✅ 14/12 |
| R-17 | Démarrage avec `-no-browser` | La page est servie, aucun navigateur ouvert | ✅ 14/12 |
| R-13 | CI sur une PR de test | Tests et lint au vert | ✅ 14/12 — run [49297291331](https://github.com/Jersey276/create-metro-planner/actions/runs/49297291331), les deux jobs au vert |
| R-18 | Relecture des documents d'architecture, de modèle de données et des maquettes | Validés par Tristan | ✅ 14/12 — validé par Tristan |

### 4.2 Engagements de recette pour les lots suivants

Ces cas ont été rédigés pendant le lot 0, parce que c'est là que les décisions qu'ils
vérifient ont été prises. **Ils ne sont pas passables au lot 0** : le squelette ne
contient ni décodeur NBT, ni extracteur, ni accès au fichier projet — seulement les
types, l'interface `Extractor` et les règles de dépendance.

Ils sont repris dans le document du lot indiqué, et c'est là qu'ils seront exécutés.

| # | Cas de test | Attendu | Lot |
| --- | --- | --- | --- |
| R-03 | Lecture du `create_tracks.dat` d'`Elderland` | `RailGraphs`, `SignalBlocks`, `Trains`, `DimensionPalette` lus | 1 |
| R-04 | Lecture du `create_tracks.dat` de `Midway` (1,45 Mo) | Lecture complète sans erreur ni saturation mémoire | 1 |
| R-05 | Détection des mods sur `Elderland` | Electro Energetics : **déclaré sans données**. Navigator : **déclaré sans données** (0 ligne) | 1 |
| R-06 | Détection des mods sur `Midway` | Electro Energetics : **actif**. Navigator : **actif** | 1 |
| R-07 | Horodatage des fichiers des deux maps en jeu, avant et après exécution | **Identique** : aucune écriture dans la map | 1 |
| R-09 | Lignes actives relevées sur l'extrait de `Midway` | Compte et UUID conformes au relevé figé dans `testdata/` | 2 |
| R-10 | Déduction d'une ligne sur `Elderland`, sans Navigator | Ligne déduite de l'horaire cyclique, origine « horaires Create », 2 arrêts et 1 point de passage | 2 |
| R-11 | Lecture du **point de passage** d'`Elderland` | L'entrée portant `railways:waypoint_destination` est lue comme point de passage sur le couple (ligne, station), sans condition de délai | 2 |
| R-12 | Création d'un fichier projet vide depuis `schema.sql` | Base SQLite créée, schéma conforme | 1 |
| R-12 bis | **Réimport complet après saisie** : vider et reconstruire les tables `extrait_*`, avec une gare renommée et une gare détruite | Toutes les données `saisi_*` intactes, le nom de ligne saisi toujours rattaché malgré le renommage, la donnée orpheline convertie en conflit `pending` | 1 |
| R-12 ter | Réimport avec réattribution de l'identifiant d'une composition | Nom et livrées retrouvés, grâce au rattachement par signature | 3 |
| R-12 quater | Export YAML des données saisies, puis réimport du fichier inchangé (D-04) | Aucun changement détecté ; l'opération est tracée dans `sync_export` | 1 |
| R-12 quinquies | Réimport d'un fichier YAML volontairement erroné | Rejet avec l'emplacement de l'erreur dans `sync_export_issue` ; aucune application partielle silencieuse | 1 |

> Le schéma de F4 a bien été **vérifié** pendant le lot 0, mais par un programme
> jetable, hors du dépôt : application sur base neuve, 29 contraintes éprouvées sur
> cas valides et invalides, survie des données saisies à un réimport complet, taille
> aux volumes de Midway. R-12 et ses variantes demandent la même chose depuis
> `internal/store`, qui reste à écrire.

> R-07 est la recette de la règle absolue de lecture seule. Elle est rejouée à
> chaque fin de lot. Au lot 0, c'est R-07 bis qui en tient lieu, sur l'extrait figé.
>
> R-10 est la recette de l'écart E-04 : elle prouve que l'outil produit une ligne
> exploitable sur une map sans Navigator.
>
> R-11 valide la lecture du point de passage ajouté le 14/12/2026, qui a levé la
> lacune L-02 et conduit à retirer l'écart E-06 : l'instruction
> `railways:waypoint_destination` existe, contrairement à ma conclusion du 12/12.
