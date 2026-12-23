# Lot 1 : Fondations

Statut : **en cours** · Démarré le 15/12/2026
Branche : `lot/1-fondations`

Ce lot lit la sauvegarde sans la modifier et construit le fichier projet sur lequel
reposent tous les autres lots. Il se termine quand les deux maps s'importent et que
le réimport ne perd aucune donnée saisie.

C'est le premier lot qui livre du code exécutable : le lot 0 n'a produit que des
documents, un squelette et l'extrait `testdata/`.

---

## 1. Spécifications

### 1.1 Périmètre

| Inclus | Exclu |
| --- | --- |
| Décodeur NBT en lecture seule (gzip, 13 types de tags) | Toute API d'écriture NBT — interdite par la règle de lecture seule |
| Détection des mods à trois états | Activation effective des fonctions dépendantes (lots concernés) |
| Création et application du schéma SQLite | Interface de consultation des données (lot 2 et suivants) |
| Extraction du réseau de voies, des trains et de Navigator | Capacité des trains, rôles, compositions (lot 2) |
| Lecture des blocs du monde (`region/`) | Mesure des quais, relief, électrification (lot 4) |
| Synchronisation, conflits, rapport de changements | Résolution des conflits dans l'interface (lot 2) |
| Export et réimport YAML des données saisies | Saisie elle-même des données (lots 2 et suivants) |

**Livrable du plan** : « un import fonctionnel des deux maps, avec export JSON du
modèle pour vérification ».

### 1.2 Découpage en fonctionnalités

Neuf fonctionnalités, pour les cinq tâches du plan (lecture des données, détection
des mods, fichier projet, synchronisation, export). L'écart au découpage du plan est
E-08, **validé le 15/12/2026** (§3).

L'ordre est contraint par les dépendances techniques : **rien ne peut être lu avant
le décodeur NBT** (F1), et **rien ne peut être écrit avant le fichier projet** (F3).

| # | Fonctionnalité | Issue | Dépend de | État |
| --- | --- | --- | --- | --- |
| F1 | Décodeur NBT | [#4](https://github.com/Jersey276/create-metro-planner/issues/4) | — | ✅ **livrée** — [PR #20](https://github.com/Jersey276/create-metro-planner/pull/20) fusionnée le 16/12 |
| F2 | Détection des mods | [#5](https://github.com/Jersey276/create-metro-planner/issues/5) | F1 | ✅ **livrée** — [PR #22](https://github.com/Jersey276/create-metro-planner/pull/22) fusionnée le 17/12, R-05 et R-06 passés |
| F3 | Fichier projet SQLite | [#6](https://github.com/Jersey276/create-metro-planner/issues/6) | — | ✅ **livrée** — [PR #21](https://github.com/Jersey276/create-metro-planner/pull/21) fusionnée le 16/12 |
| F4a | Extraction du réseau de voies | [#7](https://github.com/Jersey276/create-metro-planner/issues/7) | F1, F3 | ✅ **livrée** — [PR #23](https://github.com/Jersey276/create-metro-planner/pull/23) fusionnée le 17/12, R-03 et R-04 passés · écarts E-09 et E-10 validés et appliqués · revue de code et simplification passées le 17/12 (unité demi-blocs corrigée, position de bloc des signaux ajoutée : D-18, D-19) · migré sur `reader.Extractor` le 17/12 (D-20) |
| F4b | Extraction des trains | [#8](https://github.com/Jersey276/create-metro-planner/issues/8) | F1, F3 · F4a pour l'intégration | ✅ **livrée** — [PR #24](https://github.com/Jersey276/create-metro-planner/pull/24) fusionnée le 18/12, R-04 et R-07 passés · chemins NBT de l'issue corrigés (D-21, D-22) · relevé de `CarriageSpacing` rectifié (D-23) |
| F5 | Extraction Navigator | [#9](https://github.com/Jersey276/create-metro-planner/issues/9) | F1, F3 · F4b pour les temps mesurés | ✅ **livrée** — [PR #25](https://github.com/Jersey276/create-metro-planner/pull/25) fusionnée le 18/12, R-24 passée · 95,1 % de couverture, 10 mutations tuées (D-25 à D-28) |
| F6 | Lecture des blocs du monde | [#10](https://github.com/Jersey276/create-metro-planner/issues/10) | F1, F3 | ✅ **livrée** — [PR #27](https://github.com/Jersey276/create-metro-planner/pull/27) fusionnée le 18/12, R-07, R-25 et R-26 passées · 94,0 % de couverture sur `anvil`, 17 mutations tuées (D-33 à D-37) · revue de code et simplification passées le 18/12 (2 constats importants corrigés : D-36, D-37) |
| F7 | Synchronisation et conflits | [#11](https://github.com/Jersey276/create-metro-planner/issues/11) | F3 · un extracteur pour la recette | ✅ **livrée** — [PR #28](https://github.com/Jersey276/create-metro-planner/pull/28) fusionnée le 23/12, R-12 bis et R-27 passées · 88,9 % de couverture sur `sync`, 57 mutations tuées (D-38 à D-47) · revue de code et simplification passées le 23/12 (3 constats importants corrigés : D-45 à D-47, écart E-12 tranché en faveur de la préservation) |
| F8 | Export et réimport YAML | [#12](https://github.com/Jersey276/create-metro-planner/issues/12) | F3 | à faire |

#### Ce qui peut avancer en parallèle

Le lot se lit en **trois vagues**. À l'intérieur d'une vague, les fonctionnalités sont
indépendantes : elles ne partagent ni fichier source, ni table de sortie.

| Vague | En parallèle | Condition d'entrée |
| --- | --- | --- |
| 1 | ~~**F1**~~ · ~~**F3**~~ (livrées le 16/12) · **F8** | aucune (F8 : F3 seule) |
| 2 | **F2** · **F4a** · **F4b** · **F5** (groupes de gares) · **F6** | F1 et F3 livrées |
| 3 | **F5** (temps mesurés) · **F7** | F4a et F4b livrées |

> **État au 16/12** : **la vague 1 est terminée côté chemin critique** — F1 et
> F3 sont livrées. La **vague 2 est donc ouverte en entier** : F2, F4a, F4b,
> F5 (groupes de gares) et F6 sont toutes attaquables, sans ordre imposé entre
> elles. F8 l'est aussi, ne dépendant que de F3.
>
> Six fonctionnalités deviennent disponibles d'un coup. **F4a est prioritaire
> sans être bloquante** : elle est sur le chemin critique de R-19, le livrable
> du lot — sans voies ni gares, pas d'import à montrer — mais aucune clé
> étrangère obligatoire ne part de ses tables vers celles des autres. C'est un
> ordre de priorité, pas une dépendance.
>
> Relevé le 16/12 sur le schéma : des 27 clés étrangères, **cinq seulement sont
> `NOT NULL`**, et quatre d'entre elles sont internes à une fonctionnalité
> (`extrait_track_edge.graph_uuid` pour F4a, `extrait_carriage.train_uuid` pour
> F4b, `group_uuid` et `line_uuid` pour F5). La seule contrainte réelle entre
> fonctionnalités reste `extrait_measured_time.train_uuid`, qui fait attendre
> F4b aux temps mesurés de F5.
>
> **F4a et F2 sont lancées en parallèle le 16/12** : F2 n'écrit que
> `extrait_mod`, qu'aucune clé ne relie au reste du modèle.

**F4b et F4a ne sont pas strictement séquentielles.** `extrait_train.graph_uuid`
référence `extrait_rail_graph`, mais la colonne est *nullable* avec
`ON DELETE SET NULL` : le code de F4b s'écrit et se teste sans F4a, seule l'insertion
d'un train rattaché à un graphe demande que les graphes existent. F4b peut donc démarrer
dès la vague 2 si on accepte de finir son test d'intégration après F4a.

**F4b suit le contrat posé par la migration du 17/12** (D-20) : elle expose un type
qui implémente `reader.Extractor` et concatène dans `model.World`, sans agrégat
intermédiaire, comme le fait désormais `tracks`. Les trains vivent dans le
même `create_tracks.dat` que les voies (clé `Trains`), donc F4b lira le même fichier :
la mutualisation de ce décodage est à regarder au câblage de l'orchestrateur, comme
elle l'a été pour les sondes de F2.

**F7 n'a aucune dépendance de schéma** envers les extracteurs : les tables `sync_*` ne
référencent que des tables `sync_*`, conformément à l'invariant. Sa dépendance est
fonctionnelle — il lui faut des données extraites à comparer pour jouer R-12 bis.

**F5 se scinde en deux temps.** Les groupes de gares n'ont qu'une dépendance faible —
`extrait_station_group_member.station_uuid` est nullable, et le schéma prévoit
explicitement qu'aucune gare ne corresponde, auquel cas `station_name` suffit. En
revanche `extrait_measured_time.train_uuid` est **`NOT NULL`** et référence
`extrait_train` : les temps mesurés attendent F4b.

**F8 ne dépend que de F3** : l'export porte sur les tables `saisi_*`, qu'aucun
extracteur ne remplit. C'est la fonctionnalité la plus détachable du lot — elle peut
même précéder tout extracteur.

L'essentiel d'abord, comme le demande le `CLAUDE.md` : F1, F3 puis F4a forment le
chemin critique — sans eux, aucune donnée n'entre dans le fichier projet. F6 (blocs
du monde) est la plus lourde et la moins urgente : les données qu'elle apporte ne sont
exploitées qu'au lot 4.

### 1.3 Choix techniques du lot

- **Première dépendance externe du module** : `modernc.org/sqlite`, ajoutée en F3
  (`v1.64.0`, avec huit dépendances indirectes). Vérifié le 16/12 : aucun paquet du
  module ne lie `runtime/cgo`, **même avec `CGO_ENABLED=1`** — c'est bien du Go pur,
  et non une liaison C désactivable. Les deux cibles compilent en croisé.
  L'étape CI « absence de cgo » portait sur `./cmd/metro-planner` seul, que rien
  n'oblige à importer `internal/store` : **elle aurait manqué cette dépendance**.
  Elle porte désormais sur `./...`, et `TestNoPackageLinksCgo` la double
  localement sur les deux cibles.
- **Lecture NBT écrite à la main**, confirmée au lot 0 : gzip et les 13 types de tags
  standard suffisent sur les deux maps, aucun format propriétaire rencontré. Une
  dépendance externe sur un format Minecraft versionné reste un risque inutile.
  Contrepartie mesurée en F1 : la robustesse face aux fichiers corrompus ou forgés
  est entièrement à notre charge, et la revue a trouvé deux trous que la justesse
  sur des fichiers sains ne révélait pas (D-07). `internal/nbt` ne dépend que de la
  bibliothèque standard, vérifié par `go list -deps`.
- **Aucune API d'écriture** dans `internal/nbt` ni dans les extracteurs. La règle de
  lecture seule n'est pas qu'une intention : R-07 la vérifie par horodatage.
- Les règles de dépendance entre modules (`internal/arch`, recette R-14 du lot 0)
  restent en vigueur et sont vérifiées en CI à chaque PR.
- Go 1.26 et `CGO_ENABLED=0`, inchangés depuis le lot 0.

---

## 2. Décisions

Les décisions du lot 0 qui engagent ce lot sont **D-03** (trois états de détection des
mods), **D-04** (export YAML) et **D-05** (les horaires Create sont la source de
vérité des lignes). Elles ne sont pas redonnées ici ; voir
[`lot-0.md`](lot-0.md) §2.

| # | Date | Décision | Justification |
| --- | --- | --- | --- |
| D-06 | 15/12/2026 | L'ancienne fonctionnalité « extraction des données Create » est **scindée en F4a (réseau de voies) et F4b (trains)**. | Elle remplissait 9 tables et 70 colonnes d'un coup, soit plus du double de toute autre fonctionnalité du lot. Les deux moitiés n'ont ni les mêmes sources NBT, ni les mêmes pièges : `BlockEntityPos` nul pour les gares, champs `CEE*` trompeurs pour les trains. La scission rend chaque PR relisable et chaque recette ciblée. |
| D-07 | 15/12/2026 | **Une sauvegarde corrompue ou forgée fait échouer la lecture, jamais rendre un contenu partiel.** `Read` valide le flux jusqu'au bout (CRC gzip compris), refuse les octets après la racine, et borne les allocations en **octets** et non en nombre d'éléments. | La revue de code de F1 a montré que le décodeur acceptait les deux en silence : un CRC faussé rendait `err = nil` avec un contenu complet, et 12 octets d'entrée réservaient 1 Gio. Pour un outil de relevé, c'est le pire mode de défaillance : une map amputée aurait été présentée comme des données réellement absentes — exactement le « champ absent » trompeur que `ReadDatFile` existe pour écarter. Coût mesuré : nul (325 ms contre 329 ms sur Midway, les deux versions alternées dans la même session). Recette : R-20 et R-21. |
| D-08 | 15/12/2026 | Les erreurs d'accès portent les sentinelles **`ErrFieldMissing`** et **`ErrWrongType`**, et tout accesseur doit en poser une. | Un extracteur traite l'absence comme normale (champ facultatif, nombreux dans les sauvegardes) et le mauvais type comme une anomalie à signaler. Sans sentinelle il ne peut les séparer qu'en cherchant une sous-chaîne dans le message, ce qui casse au premier remaniement de la phrase. La revue a trouvé trois accesseurs qui omettaient le marquage ; un test couvre désormais les dix dans les deux sens. |
| D-09 | 16/12/2026 | **`schema.sql` vit dans `internal/store/`**, embarqué dans l'exécutable, et non plus dans `docs/schema/`. | Une directive d'embarquement ne peut pas remonter hors du dossier de son paquet, et l'exécutable doit porter son schéma — même principe que les ressources de l'interface web (D-02). L'alternative d'une copie synchronisée par test a été écartée : deux fichiers à garder identiques sont deux occasions de diverger. Les cinq liens des documents et l'arborescence d'`architecture.md` suivent ; `git mv` conserve l'historique. |
| D-10 | 16/12/2026 | **Le réglage `foreign_keys` passe par le DSN**, jamais par un `PRAGMA` exécuté après l'ouverture. | Mesuré : sans pragma dans le DSN, **trois connexions sur quatre ont `foreign_keys = 0`**. Un `PRAGMA` ne vaut que pour la connexion qui l'a reçu, or `database/sql` tient un pool. Les 27 clés étrangères du schéma ne protégeaient donc rien dès que deux requêtes étaient en vol — le cas de l'interface web locale (D-02). Le piège est silencieux : en usage séquentiel une seule connexion sert et tout paraît correct. Le pilote rejoue les pragmas du DSN sur chaque nouvelle connexion. Recette : R-22. |
| D-11 | 16/12/2026 | **Le schéma s'applique en une transaction.** | Un schéma appliqué à moitié n'a aucun sens : soit le projet est utilisable, soit il n'existe pas. Accessoirement SQLite n'a plus qu'une écriture synchrone à faire au lieu de 48 — **213 ms contre 12,5 ms**, mesuré le 16/12/2026. Le mode WAL, testé aussi, fait moins bien (70 ms seul, 23 ms combiné) et change la forme du fichier projet sans contrepartie. |
| D-12 | 16/12/2026 | **Un test ne vaut que s'il échoue quand le code qu'il protège est cassé.** Le taux de couverture n'est pas un critère de recette : les garanties qui comptent sont éprouvées en cassant le code qui les porte. | Demandé par Tristan le 16/12 : « la couverture n'est pertinente que si les tests qui la couvrent sont pertinents ». Vérifié sur les deux paquets livrés — **3 tests sur 13 dans `internal/store`** et **1 garantie sur 27 dans `internal/nbt`** ne détectaient pas la panne qu'ils prétendaient couvrir, à couverture inchangée (86,7 % avant et après). Deux pièges à connaître pour refaire l'exercice : le cache de build de Go rend des verdicts faux si l'on n'impose pas `-a -count=1`, et une mutation qui « survit » n'a souvent simplement pas été appliquée — cinq de mes motifs sur vingt-sept étaient dans ce cas. |
| D-13 | 16/12/2026 | **Chaque mod se juge sur la donnée que l'outil exploite réellement, pas sur la présence de son fichier.** Navigator est « actif » si `TrainLines` est peuplé ; Steam 'n' Rails, si un matériau du domaine `railways:` apparaît ; Electro Energetics, si son fichier d'infrastructure n'est pas vide ; Create, s'il existe au moins un graphe de voies. | Elderland est le contre-exemple qui tranche : elle porte **les deux fichiers Navigator, 3 trains et un journal de départs, mais zéro ligne**. Un critère « le fichier existe » la classerait active, et l'outil chercherait des lignes inexistantes. Le critère de Steam 'n' Rails porte sur l'**espace de noms** et non sur une liste close de matériaux : une liste close classerait « déclaré » une map n'utilisant qu'un matériau ajouté par une version plus récente, c'est-à-dire exactement le cas où l'outil doit s'activer. Recette : R-05 et R-06. |
| D-14 | 16/12/2026 | **Chaque état de mod est rendu avec sa justification**, qui nomme la source consultée et ce qui y a été trouvé. Un mod hors périmètre dit explicitement qu'aucune donnée n'a été cherchée. | C'est la raison d'être de la colonne `evidence` du schéma : l'interface doit expliquer un état au lieu de l'asséner. Sans cette distinction, « déclaré sans données » se lit comme « j'ai cherché et rien trouvé », alors que pour les 24 mods hors périmètre l'outil n'a tout simplement rien cherché. |
| D-15 | 16/12/2026 | **Un tronçon de voie est relevé une seule fois**, quel que soit le sens dans lequel le fichier le présente. | Un graphe Create est bidirectionnel : chaque nœud liste ses voisins, donc le tronçon A↔B apparaît chez A **et** chez B. Mesuré le 16/12 : les 12 346 connexions de Midway forment **6 173 paires aller-retour et zéro connexion simple** (Elderland : 1 062 → 531). Les garder toutes doublerait le métrage de voie du réseau, faussant d'un facteur deux tout ce que l'outil est censé planifier. Le sens n'est pas perdu : un tronçon reste parcourable dans les deux sens, ce que `From` et `To` ne prétendent pas trancher. |
| D-16 | 16/12/2026 | **Le repli de position d'une gare n'intervient que si la voie dit autre chose que l'origine**, et non dès que `BlockEntityPos` vaut `[0 0 0]`. | `[0 0 0]` est une position parfaitement valide en Minecraft. Un repli qui la rejetterait systématiquement déplacerait vers sa voie une gare réellement posée à l'origine. Le piège du lot 0 reste réel — huit gares sur neuf à `[0 0 0]` sur Elderland, les 113 renseignées sur Midway — mais il se traite par confrontation de deux sources, pas par rejet d'une valeur. Vérifié : après repli, **zéro gare à l'origine** sur les deux maps, et les 113 positions de Midway inchangées. |
| D-17 | 16/12/2026 | **Un signal est une ligne portant ses deux sens** (`kind`/`kind_reverse`, `signal_group`/`signal_group_reverse`), et non deux lignes de clé `(uuid, side)`. | Tranché par Tristan sur l'écart E-10. La colonne unique perdait beaucoup : **85 signaux sur 227** diffèrent de type entre leurs deux côtés sur Midway (5 sur 18 sur Elderland), et les deux groupes sont **toujours renseignés et toujours distincts** — chaque côté protège un canton différent, donc la moitié des rattachements disparaissait. Deux lignes par signal auraient changé la clé primaire de la table pour un gain qui n'arrive qu'au lot 4, avec l'exploitation des états `State1`/`State2`. Les états ne sont d'ailleurs pas relevés en F4a : ils décrivent la circulation à l'instant de la sauvegarde, pas l'infrastructure. |
| D-18 | 17/12/2026 | **Les positions du graphe sont converties de demi-blocs en blocs à la lecture, et les longueurs sont calculées avant la conversion.** `BlockEntityPos` et les `Tiles[].Pos`, qui sont de vrais `BlockPos` Minecraft, ne sont pas convertis. | Relevé par la revue de code de F4a, confirmé contre la source de Create : `TrackNodeLocation` fait `Math.round(x * 2)` sur X et Z, `floor(y) * 2` sur Y, et `getLocation()` redivise (`mc1.21.1/dev`). Vérifié sur les deux maps : le rapport entre le `BlockEntityPos` d'une gare et la position de son nœud vaut 2,00 sur les trois axes. Sans la conversion, le réseau de Midway mesurait **185 479 blocs au lieu de 92 740**, et les lots 5 et 6 auraient calculé des temps de parcours doubles. La longueur se calcule sur les demi-blocs bruts parce que **5 938 des 6 135 nœuds** de Midway ont une coordonnée impaire : convertir avant donnait 1,000 bloc au plus court tronçon, ce qu'une voie de Create ne mesure pas — il vaut 0,5. |
| D-19 | 17/12/2026 | **Un signal porte deux positions** : `block_*` le point sur la voie, `tile_*` le bloc `create:track_signal` réellement posé (`Tiles1`/`Tiles2`). | Relevé par la revue de code de F4a. Les deux diffèrent de 4 à 12 blocs — un signal se pose à côté du rail qu'il protège — et **12 des 264 tuiles** de Midway tombent dans une autre région que leur point de voie : le lot 6 aurait ouvert le mauvais fichier `.mca`. Ajouter la colonne plutôt que remplacer `block_*` parce que les deux positions sont réelles et répondent à deux questions différentes. `tile_*` est nullable : Elderland écrit toutes ses tuiles à `[0 0 0]`, le même défaut que les `BlockEntityPos` de ses gares (P-01), et 8 des 227 signaux de Midway aussi. |
| D-20 | 17/12/2026 | **Chaque extracteur implémente `reader.Extractor` et remplit `model.World`**, au lieu de rendre un agrégat à lui. `World.Dimensions` passe de `map[int]string` à `[]model.Dimension`, et `World` gagne `SignalBlocks`. | F4a rendait un `*tracks.Network` de six champs que `model.World` nommait déjà. Laissé tel quel, F4b, F5 et F6 auraient fait pareil, et l'orchestrateur aurait eu besoin d'une fonction de recopie par fonctionnalité. `tracks` étant encore le seul extracteur, la migration coûte un paquet aujourd'hui contre quatre plus tard. La tranche l'emporte sur la map parce que l'index d'une dimension **est** sa position dans la palette du fichier : une map laissait croire que les deux pouvaient diverger. Aucun appelant ne lisait la map. `parse` monte le réseau dans un tampon puis le verse d'un bloc, pour qu'un fichier à moitié lu ne laisse rien derrière lui, et concatène au lieu d'affecter, plusieurs extracteurs remplissant le même `World`. |
| D-21 | 17/12/2026 | **F4b lit quatre champs que l'issue #8 nommait autrement, et laisse `max_speed` vide.** Le graphe est sous `Graph` (et non `GraphId`), les commandes de conduite sous `FrontConductor`/`BackConductor` (et non `FrontControls`/`BackControls`), `FrontBlazeConductor`/`BackBlazeConductor` n'existent pas, et aucun champ ne porte une vitesse maximale. | Mesuré le 17/12/2026 sur les deux maps. Les comptes que l'issue attribuait aux drapeaux `Blaze` (35 et 35 sur Midway) sont en fait ceux de `FrontConductor` et `BackConductor` : c'est donc eux qui portent `auto_driven`. L'espacement vient du `CarriageSpacing` du train, un `TAG_Int_Array` de N−1 écarts pour N wagons — voir D-23, qui rectifie le relevé initial sur ce point. `max_speed` reste vide parce que `Speed`, `TargetSpeed` et `Throttle` décrivent un train en marche à l'instant de la sauvegarde, pas une caractéristique : remplir la colonne avec un instantané la ferait passer pour un maximum connu. |
| D-22 | 17/12/2026 | **Le type de captage se lit sur le `TypeID` d'une entrée de `CEEPantographs`**, via une table `TypeID → PickupType`. | Relevé le 17/12/2026 : Midway porte 112 entrées, toutes `electroenergetics:rail_contact_shoe`, ce qui est exactement le `shoe` du schéma. La table couvre aussi `pantograph`, qu'aucune des deux maps ne pose — une table plutôt qu'un test sur une seule valeur, pour qu'une map qui en poserait un ne sorte pas un type vide. L'électrification elle-même se juge sur le **contenu** et jamais la présence des champs `CEE*` (F1 §7) : les trois trains d'Elderland portent tous `CEETrainSoundType` et aucun n'est électrique. |
| D-23 | 17/12/2026 | **`CarriageSpacing` est un `TAG_Int_Array` de N−1 écarts, et la longueur d'un train est la somme des empattements **plus** celle des écarts.** Le premier relevé de F4b l'annonçait vide sur les 41 trains : c'était une erreur de sonde, pas une donnée. | `nbt.GetIntOr` et `nbt.ListOrEmpty` ne reconnaissent pas le type `TAG_Int_Array` et rendent leur repli **sans rien signaler** — la sonde voyait donc un champ vide là où il est bien rempli. Mesuré après correction : l'invariant `len(écarts) == nombre de wagons − 1` tient sur les **41 trains des deux maps, zéro exception** ; les écarts valent 3 (160 fois), 4 (5 fois) et 5 (4 fois) sur Midway. Conséquence chiffrée : un train de 6 wagons mesure **71 blocs** et non les 56 que donnait la somme des seuls empattements. C'est la **même famille d'erreur que D-18** (les demi-blocs) : dans les deux cas, un accesseur de repli a masqué un type inattendu. **Règle qui en découle** : tout champ relevé comme « vide partout » doit être revérifié avec `nbt.GetIntArray` et le type réel du tag avant d'être consigné. |
| D-24 | 17/12/2026 | **`nbt.GetUUIDOr` est ajouté au paquet `nbt`**, et les replis d'UUID écrits à la main dans les extracteurs sont supprimés. | `GetUUID` était le seul accesseur du paquet sans sa variante `Or`, alors que la convention du paquet est la paire `GetXxx` / `GetXxxOr` (D-08). Chaque extracteur comblait le trou pour son compte : F4a et F4b en portaient déjà une copie **identique au caractère près**, et F5 en aurait écrit une troisième (les lignes et les groupes de gares de Navigator ont tous deux des rattachements facultatifs). Un identifiant absent est le cas normal ici — `extrait_train.graph_uuid` est nullable parce qu'un train sur 38 ne déclare aucun graphe. Six lignes posées une fois valent mieux que trois copies à corriger ensemble le jour où le repli doit distinguer « absent » de « malformé ». **Touche un paquet livré** (PR #20) : l'ajout est purement additif, aucun appelant existant n'est modifié. |
| D-25 | 18/12/2026 | **Les sections de Navigator sont des compounds indexés par UUID, et leurs clés sont triées à la lecture.** | Relevé le 18/12/2026 : `StationTags`, `TrainLines`, `DepartureLog` et `Trains` sont tous des compounds dont la clé EST l'identifiant, et non des `TAG_List` comme les sections de `create_tracks.dat`. Le champ `Id` interne concorde avec la clé sur les 27 groupes et les 31 trains des deux maps, zéro écart : la clé est retenue, étant celle par laquelle le reste du fichier référence l'objet. Un compound décodé est une **map Go**, dont l'ordre de parcours est délibérément aléatoire — sans tri, deux lectures de la même sauvegarde rendraient les groupes et les lignes dans un ordre différent, ce qui ferait apparaître des **changements fantômes dans le rapport d'import de F7**. D'où `sortedKeys`, et un test qui lit deux fois pour le vérifier. |
| D-26 | 18/12/2026, **révisée le 18/12/2026** | **Navigator écrit −1 pour « jamais chronométré », sur plusieurs champs : la valeur devient `nil`, et non 0.** Le critère est la sentinelle elle-même, et **non** le compte de visites. | **Énoncé initial** : « `Leg/Reference` … est ramenée à 0 ». La revue de F5 a montré deux défauts. (1) **La convention vaut pour plusieurs champs, et le traitement champ par champ a produit une incohérence** : `LegTicks` était normalisé, `TotalDuration` rendu brut — relevé du 18/12, 19 des 379 arrêts ET **4 des 31 trains** portent −1. Une seule fonction `measuredTicks` décide désormais ce que vaut −1. (2) **Le repli à 0 effaçait l'information au moment même de la lire** : `lot-0.md` §I exige d'afficher en permanence le caractère **mesuré ou estimé** d'un temps (écart E-05), et `extrait_measured_time.leg_ticks` comme `extrait_train_service.total_duration` sont **nullables** pour cela. « Pas de mesure » et « mesuré à 0 tick » doivent rester distinguables, d'où `*int64` dans `model.MeasuredTime` et `model.TrainService` — deux types nés dans la même PR, donc aucun appelant externe à reprendre. **Ce qui ne change pas** : le critère reste la sentinelle et non les visites, l'équivalence « jamais mesuré ⇔ zéro visite » étant fausse dans un sens — un arrêt d'Elderland porte `visits=1` avec `Reference=-1`. `Visits` est relevé tel quel, et c'est lui qui dit quelle confiance accorder à la mesure (108 passages sur Midway, 1 sur Elderland). |
| D-30 | 18/12/2026 | **« Absent » et « d'un autre type » se distinguent aussi sur les champs IMBRIQUÉS, et pas seulement sur les sections de premier niveau.** | La revue de F5 a trouvé trois replis qui confondaient les deux, chacun échouant différemment et en silence : un `StationData` du mauvais type donnait 27 groupes à **zéro quai** sans erreur, un `Lines` du mauvais type effaçait **toutes les lignes historiques** (ce qui vide D-05 de son effet), un `Stops` du mauvais type perdait les arrêts d'un train. C'est exactement la distinction que les sentinelles de D-08 existent pour permettre, et la même famille d'erreur que D-18 (demi-blocs) et D-23 (`CarriageSpacing`) : un accesseur de repli qui masque un type inattendu. **Règle** : tout repli précoce est conditionné à `errors.Is(err, nbt.ErrFieldMissing)`, et le mauvais type est remonté avec le chemin fautif. Les accesseurs `GetXxxOr` et `ListOrEmpty` restent réservés aux champs dont l'absence ET le mauvais type sont également tolérables — ce qui est rare dès qu'un volume en dépend. |
| D-27 | 18/12/2026 | **Les clés de `Stops` sont des index d'horaire écrits en texte et non contigus : elles sont triées numériquement.** | Les 30 trains de Midway ont **tous** des trous — index maximum 18 pour au plus 15 arrêts. Un tri lexicographique donnerait 0, 1, 10, 11, 2…, soit un ordre sans rapport avec le parcours, donc des temps de trajet attribués au mauvais tronçon. Les index sont conservés tels quels plutôt que renumérotés, pour pouvoir recouper avec l'horaire Create au lot 2 — c'est ce que `schedule_index` prévoyait déjà. Le test exige que les 30 trains restent non contigus : si ce compte tombait à zéro, le tri ne serait plus exercé par aucune donnée réelle. |
| D-28 | 18/12/2026 | **`TrainCategories` n'est pas lu, et `Line.Category` reste vide.** | La section existe — Midway déclare « DeltaSub » et « UTN » — mais **rien n'y rattache une catégorie à une ligne**. Le rattachement passe par `DepartureLog/<gare>/Categories`, indexé par **gare** et non par ligne : la correspondance n'est pas dérivable de ces deux fichiers. Lire la section pour n'en rien faire aurait été du code qui ment sur son intention ; le fait est consigné dans le `doc.go` du paquet, où un lecteur le cherchera. À compléter au lot 2, où les horaires donnent le lien. |
| D-29 | 18/12/2026 | **Le décodage partagé de `create_tracks.dat` et la mutualisation des aides de test sont reportés au démarrage de F7.** | Les deux ont été proposés par la revue de F4b. Mesure à l'appui : trois extracteurs lisent le même fichier (`mods`, `tracks`, `trains`), et un orchestrateur paierait **+326 ms et +282 Mio** pour rien. Mais **F5 et F6 ne le lisent pas** — F5 a ses deux fichiers Navigator, F6 va dans `region/` — donc le surcoût n'augmente pas avec elles. Il ne se manifeste que là où plusieurs extracteurs tournent dans le même import, c'est-à-dire **F7**, et c'est aussi là que la forme de `reader.Extractor` se fige. Les aides de test (`saveDir`, le lecteur mémoïsé, `fingerprint`, les tests de contrat) sont de la dette de duplication, pas un prérequis : elles ne bloquent rien et se factoriseront mieux quand les trois PR seront dans le même arbre. Tranché par Tristan le 18/12/2026, sur la question « ces deux chantiers sont nécessaires à quelle fonctionnalité ? » — les mesures ci-dessus sont la réponse. **Précision du 18/12 après F6** : `fingerprint` existe désormais en **cinq** exemplaires, dont un dans `internal/anvil`, que la factorisation prévue **ne pourra pas atteindre** — le test de dépendances interdit à `anvil` d'importer `reader` (D-33). F7 paraîtra donc terminée avec les quatre copies de `reader/` regroupées alors qu'une cinquième subsistera. Si un foyer unique est voulu, l'aide ne connaît que le système de fichiers : un paquet neutre, importable des deux côtés, convient — à trancher en F7, pas avant. |
| D-31 | 18/12/2026 | **Les champs de `model.World` et les types qu'ils portent vivent sur la branche de lot, pas sur les branches de fonctionnalité.** | Chaque fonctionnalité du lot élargit `World` : F4a y change `Dimensions` en tranche et ajoute `SignalBlocks`, F5 ajoute `Measured` et `Services`, F6 à F8 en ajouteront autant. Les apports sont **compatibles sur le fond et conflictuels sur la forme** — ils touchent les mêmes lignes d'une même structure. Chaque branche fusionnait seule sans conflit, mais la **fusion successive** échouait dès la deuxième : constaté le 18/12/2026 en rejouant les quatre fusions dans un worktree jetable. Porter les champs et leurs types sur la branche de lot fait disparaître le conflit pour toutes les branches à la fois, au lieu de le résoudre quatre fois. **Piège rencontré** : quand deux branches ont ajouté le même type à des endroits différents d'un fichier, git fusionne **sans signaler de conflit** et laisse deux définitions — `Dimension` et `SignalBlock` se sont retrouvés en double dans `track.go`, un état qui ne compile pas. Une fusion silencieuse ne garantit donc rien : `go build` reste le juge. Tranché par Tristan le 18/12/2026, parmi trois options proposées. |
| D-32 | 18/12/2026 | **Les identifiants de mod vivent dans `model` et non dans `reader/mods`.** | Un identifiant de mod est une **donnée du domaine** : la sonde qui détecte le mod et l'extracteur qui déclare en dépendre désignent le même mod. Les garder dans `reader/mods` obligeait un extracteur à importer un paquet **frère** pour dire de quoi il dépend — une dépendance à contresens, que F5 avait contournée en écrivant la chaîne en dur avec la mention « à remplacer à la fusion du lot ». Tous les paquets dépendent déjà de `model`, donc le déplacement n'ajoute aucune arête. `reader/mods` garde ce qui lui appartient : la table des sondes et les noms de fichiers. Le test de contrat de `navigator` **épelle la chaîne** au lieu de lire la constante, car comparer une constante à elle-même n'affirme rien ; vérifié par mutation, un identifiant erroné fait désormais échouer ce test **et trois tests de `mods`**. Tranché par Tristan le 18/12/2026, l'alternative étant d'importer `mods` depuis `navigator`. |
| D-33 | 18/12/2026 | **Le format Anvil vit dans `internal/anvil`, en dehors de `reader`, et ignore tout des mods.** `nbt.Read` reconnaît désormais zlib en plus de gzip et du NBT nu. | Anvil est un format de **conteneur** — table d'index, secteurs de 4 Kio, compression par chunk — qui n'a aucun rapport avec les noms de champs de Create. Les mêler aurait fait d'un changement de format Minecraft et d'un changement de mod la même modification. Le découpage se teste aussi : un test de `internal/arch` échoue si `anvil` importe `reader` ou `model`, vérifié par mutation. La détection de compression est **structurelle** (`CMF & 0x0f == 8` et `(CMF<<8\|FLG) % 31 == 0`) et non un test sur `78 9c` : le second octet varie avec le niveau de compression (`01`, `5e`, `9c`, `da` selon le niveau), le figer aurait été fragile. L'octet de schéma du chunk est **ignoré** au profit de l'en-tête réel du flux, pour la même raison. Mesuré : zlib sur les 162 chunks de l'extrait, aucun gzip ni brut. |
| D-34 | 18/12/2026 | **La jointure `data/` → `region/` ouvre les chunks VOISINS de la position annoncée, pas seulement le sien.** Un rayon de 1 chunk. | Les positions de `create_tracks.dat` ne désignent **pas** le bloc posé : quand `BlockEntityPos` manque, l'extracteur replie sur la position du tronçon (D-16), qui désigne la voie et non le bloc d'à côté. Mesuré le 18/12/2026 sur l'extrait : jusqu'à **20 blocs d'écart, soit un chunk**, et **5 gares sur 9** tombent hors du chunk de leur position annoncée — les UUID concordent pourtant tous. Le rayon 0 ne retrouve que 4 gares sur 9, le rayon 1 les 9, le rayon 2 n'en trouve pas une de plus pour 158 chunks ouverts au lieu de 64. La marge est donc **nécessaire et suffisante à 1**. Un test fige ce constat en échouant si le rayon exact devenait suffisant : le jour où l'extraction rendra les positions exactes, c'est la marge qu'il faudra retirer, et le test le dira plutôt que de laisser le code porter une précaution devenue inutile. |
| D-35 | 18/12/2026 | **Un emplacement de la table Anvil n'est « présent » que si son offset tombe après l'en-tête ET son compte de secteurs est non nul.** Le critère est écrit une fois, dans `Present`, et `Chunk` comme `PresentChunks` s'y rapportent. | Le premier jet testait `offset != 0 \|\| count != 0`, et `PresentChunks` testait l'entrée entière à zéro : deux critères pour une même question, qui divergeaient sur les emplacements incohérents. Une mutation l'a montré en survivant — aucun test ne distinguait les deux. Or les chunks commencent au **secteur 2**, les deux premiers étant l'en-tête : un offset nul assorti d'un compte ne décrit aucun chunk atteignable, et le lire renverrait la table d'index elle-même interprétée comme du NBT. Unifier le critère a rendu le tri de `PresentChunks` superflu — le parcours des emplacements produit déjà l'ordre Z puis X, un emplacement valant z×32+x — et a supprimé une construction en double de `ChunkPos`. |
| D-36 | 18/12/2026 | **Une position hors région est refusée, et un fichier de région vide se lit comme une région absente.** `Region.Holds` porte le premier contrôle, `OpenRegion` traduit le second en `ErrChunkAbsent`. | Trouvé par la revue de code de F6. Les deux défauts échouaient **en silence et dans le mauvais sens**. (1) Un emplacement se calcule modulo 32 : une position d'une autre région tombe sur un emplacement valide de celle-ci, et le chunk était lu dans le mauvais fichier puis rendu comme s'il était le bon — mesuré, **118 chunks de la région 1,0 se déclaraient présents dans `r.0.0.mca`**. `World` masquait le défaut en ouvrant toujours le bon fichier, mais `Region` est exporté et les tests l'appellent directement. Une position hors région est désormais une **erreur d'appelant** et non `ErrChunkAbsent` : les confondre ferait passer un mauvais fichier pour une zone jamais visitée. (2) Minecraft laisse des fichiers `.mca` vides ; `io.ReadFull` rendait alors `EOF`, remonté comme une panne qui **arrêtait tout le parcours** au lieu d'ignorer une région sans chunk. Les deux cas sont figés par mutation : neuf réversions des correctifs, neuf tuées. Au passage, `World.opened` compte les **ouvertures** et non les entrées de sa map — un fichier rouvert à chaque chunk écrasait son entrée, et la fuite d'un descripteur par chunk passait inaperçue. |
| D-37 | 18/12/2026 | **Un chunk stocké hors région (fichier `.mcc`) est refusé explicitement, et non pris en charge.** | Au-delà d'un Mio, Minecraft sort le chunk de la région et marque le bit de poids fort de l'octet de schéma. Le corps ne contient alors rien à décoder : sans refus explicite, l'erreur était « type du tag racine : EOF », **indiscernable d'une corruption** — et la gare de ce chunk n'aurait simplement jamais rejoint, sans que rien ne le signale. Aucun chunk de l'extrait ne l'utilise et le plus gros y fait 127,5 Kio, donc le cas ne se présente pas ; le refus nommé existe pour que le jour où il se présentera, le message désigne la cause. Prendre en charge la lecture du `.mcc` attendra qu'une map en produise un. |
| D-38 | 23/12/2026 | **`create_tracks.dat` est décodé une fois par import, et le résultat est porté par `reader.Save`.** Les extracteurs demandent le compound décodé au lieu de rouvrir le fichier. | C'est le chantier que D-29 reportait à F7, et la mesure du 23/12/2026 sur Midway confirme son chiffrage : **un décodage coûte 352 ms et 269 Mio**, pour un fichier de 1,4 Mio sur le disque — l'arborescence NBT en mémoire pèse 190 fois le fichier. `tracks` et `trains` le décodent chacun pour soi, soit **704 ms et 539 Mio** là où un seul décodage suffirait ; l'import complet des trois extracteurs mesure 739 ms et 551 Mio, donc le doublon en représente **la moitié**. Ce surcoût n'existait pas tant qu'un seul extracteur tournait à la fois (chaque PR de F4a à F6 se testait isolément) : il naît de l'orchestrateur, et c'est pourquoi la décision tombe ici et pas plus tôt. `mods` garde son partage interne, qui résout le même problème entre ses deux sondes. |
| D-39 | 23/12/2026 | **Un extracteur déclare les FICHIERS dont il a besoin (`reader.FileSet`), et c'est leur présence qui décide de l'appeler — pas l'état de son mod.** | Le premier orchestrateur filtrait sur `RequiredMod` et l'état rendu par `mods.Detect`. Il **perdait les 3 arrêts mesurés et le service d'Elderland**, cassant la recette R-24 d'une fonctionnalité déjà livrée. La cause tient à D-13 : Navigator vaut « déclaré » sur cette map parce que `TrainLines` est vide, alors que `train_data` porte bien des mesures — les deux fichiers s'évaluent séparément, et l'état du mod ne sait pas décrire cette situation. L'état du mod reste le critère pour les extracteurs qui ne nomment aucun fichier. `RequiredMod` n'est pas retiré : il reste ce que l'extracteur sait de sa dépendance, et il sert toujours à l'interface. Vérifié par mutation : revenir au filtre sur l'état du mod fait échouer le test qui fige le cas d'Elderland. |
| D-40 | 23/12/2026 | **`mods.DetectIn` accepte un `reader.Save` existant, et le type `save` interne à `reader/mods` disparaît.** | `mods` avait son propre cache mémoïsé de `create_tracks.dat`, ajouté en F2 pour ses deux sondes. Une fois le partage porté sur `reader.Save` (D-38), il restait **deux mécanismes identiques** et le fichier était décodé une fois pour la détection, une fois pour l'extraction. Mesuré le 23/12 : l'import complet de Midway coûtait **552 Mio** au lieu des 281 attendus — le doublon a été trouvé par un test qui compte les octets alloués, non par relecture. Après partage : **446 ms et 282 Mio**, détection comprise, contre 739 ms et 551 Mio avant le lot de ces deux décisions. `Detect(savePath)` demeure pour les appelants qui n'ont pas de `Save` sous la main. |
| D-41 | 23/12/2026 | **La reconstruction vide et réécrit les tables `extrait_*` dans une seule transaction, en laissant les `saisi_*` intactes.** L'ordre de vidage est l'inverse de l'ordre d'écriture, et la liste des tables est confrontée au schéma par un test. | Un réimport n'est pas un ajout : les objets disparus de la map doivent disparaître de la base, sinon le réseau affiché accumule des gares détruites. Le vidage total est préféré à une comparaison ligne à ligne parce que les tables extraites n'ont aucune valeur propre — elles sont une projection de la sauvegarde, et c'est précisément ce qui autorise à les jeter. La transaction unique est ce qui rend ce choix tenable : une sauvegarde à moitié lisible laisse le fichier projet dans son état antérieur, au lieu d'un réseau amputé. Les deux ordres sont imposés par les clés étrangères, et le test qui les confronte à `pragma_foreign_key_list` évite qu'une table ajoutée au schéma soit oubliée ici — l'oubli serait silencieux, la table restant simplement vide. |
| D-42 | 23/12/2026 | **`store.SchemaVersion` est écrite dans `meta` à chaque import.** | Le schéma applique déjà des contraintes qu'une version antérieure ne connaissait pas ; sans numéro inscrit dans le fichier, relire un projet ancien demanderait de deviner de quelle version il vient. Cette constante change dès qu'une migration devient nécessaire pour relire un fichier existant : ajout d'une table, d'une colonne `NOT NULL`, changement de contrainte. La **procédure** de migration reste à écrire (manque M-07) ; cette constante en est le préalable, et rien de plus. |
| D-43 | 23/12/2026 | **Le rapport de changements ne couvre que les gares, les lignes et les trains, et une entité modifiée produit une ligne PAR CHAMP.** L'état antérieur est relevé en base avant le vidage. | Ce sont exactement les entités qu'une table `saisi_*` référence : un canton ajouté n'apprend rien au joueur, une gare disparue invalide peut-être son plan. Étendre le rapport aux 17 tables le rendrait illisible — 6 173 tronçons au premier import de Midway — sans rien apporter. Une ligne par champ parce que le rapport sert à expliquer : « une gare a été modifiée » ne dit pas si elle a été renommée ou déplacée. L'ordre du relevé est contraint : la reconstruction écrase au lieu de comparer, il faut donc lire avant de vider, et c'est la seule raison pour laquelle `takeSnapshot` vit dans la transaction. Le rapport est trié par UUID puis par champ, le parcours d'une map Go étant volontairement aléatoire : sans tri, deux imports identiques produiraient le même rapport dans un ordre différent. |
| D-44 | 23/12/2026 | **Une disparition ne fait conflit que si le joueur avait saisi quelque chose sur l'entité, et la saisie est CONSERVÉE jusqu'à l'arbitrage.** | Le rapport de changements signale déjà toutes les disparitions ; un conflit demande en plus une décision, et il n'y a rien à décider là où rien n'a été saisi. La saisie n'est jamais supprimée : l'outil n'a pas à trancher si une gare détruite doit emporter le type que le joueur lui avait forcé — c'est peut-être une reconstruction en cours. Les cinq tables de saisie référençant une entité extraite sont consultées (`saisi_station_type`, `saisi_station_group_member`, `saisi_network_station`, `saisi_line`, `saisi_carriage_role`), et chacune est éprouvée séparément : un oubli serait silencieux, la saisie disparaissant simplement de la vue sans conflit. Une entité annotée dans plusieurs tables ne vaut qu'un conflit, l'arbitrage portant sur l'entité. Ce découplage n'est possible que parce qu'aucune clé étrangère ne va de `saisi_*` vers `extrait_*` — invariant vérifié sur le schéma. |
| D-45 | 23/12/2026 | **Il faut avoir DISPARU pour faire conflit, et non simplement manquer : `findConflicts` confronte la saisie à l'état antérieur autant qu'à l'état courant.** | La première version ne regardait que l'état d'après, et signalait donc toute saisie dont l'UUID n'était pas dans la sauvegarde. Une ligne créée à la main par le joueur — qui par nature n'est dans aucune sauvegarde, `saisi_line` en étant la seule source — se voyait alors signalée « supprimée » à chaque import, un faux conflit perpétuel sur une donnée que le joueur venait de créer. Vérifié avant correction : 1 conflit levé sur une ligne manuelle, 0 après. Le critère juste n'est pas « absente de la map » mais « retirée PAR CET IMPORT ». |
| D-46 | 23/12/2026 | **Un conflit est posé une fois pour un couple (entité, raison) et n'est pas réinscrit par les imports suivants.** | Un conflit attend l'arbitrage du joueur aussi longtemps qu'il le faut : le réinscrire noierait sa décision, un « kept » suivi de trois « pending » sur la même gare ne voulant plus rien dire. Mesuré avant correction : après un arbitrage en « kept », l'import suivant ajoutait une seconde ligne « pending ». Ce garde-fou ne fait pas double emploi avec D-45, contrairement à ce que les premiers tests laissaient croire : une entité qui disparaît, revient et redisparaît repasse par l'état antérieur à chaque retour, et seul le non-doublonnage tient alors — sans lui, trois disparitions donnent trois lignes. |
| D-47 | 23/12/2026 | **Un extracteur sauté laisse ses tables en place : `World.Skipped` le signale, et la reconstruction ne vide pas ce que personne n'a relu.** Les deux tables rattachées aux trains sont mises de côté puis restaurées, le vidage des trains les emportant par cascade. | Application de l'écart E-12, tranché par Tristan le 23/12/2026 en faveur de la préservation plutôt que du refus d'import. Une tranche vide ne dit pas d'elle-même s'il n'y a rien à lire ou si personne n'a lu : sans cette distinction, un fichier Navigator déplacé effaçait du fichier projet 12 lignes qui existent toujours en jeu, toutes signalées « removed », avec un conflit à la clé. Six tables appartiennent à Navigator seul, vérifié sur les extracteurs. Deux d'entre elles — `extrait_measured_time` et `extrait_train_service` — référencent `extrait_train` en `ON DELETE CASCADE`, or l'extracteur de trains tourne toujours : les laisser en place ne suffisait pas, le vidage des trains les emportait quand même. Elles passent donc par une table temporaire, restaurée après la réécriture des trains et filtrée sur les rames encore présentes — un temps mesuré dont le train a disparu ne revient pas, ce train-là ayant bien été retiré par un extracteur qui, lui, a tourné. Effet de bord utile : l'état d'après est désormais relu en base au lieu d'être déduit du `World`, ce qui a rendu `fieldsOf` mort et supprimé du même coup le risque d'asymétrie entre les deux relevés, les deux passant maintenant par le même code. |

> Les décisions prises en cours de lot s'ajoutent ici, datées et justifiées.

---

## 3. Écarts avec le plan initial

> Tout écart doit être validé par Tristan avant d'être appliqué.

| # | Écart | Statut |
| --- | --- | --- |
| E-08 | Le plan décrit le lot 1 en cinq tâches (lecture des données, détection des mods, fichier projet, synchronisation, export). Le découpage retenu en compte **neuf**, en séparant les quatre sources de lecture — voies, trains, Navigator, blocs du monde — qui n'ont ni les mêmes fichiers d'entrée, ni les mêmes tables de sortie, ni les mêmes volumes (1,45 Mo de NBT contre 624 Mo de `region/`). **Conséquence** : neuf PR au lieu de cinq, chacune avec sa recette. Aucune tâche du plan n'est retirée ni ajoutée : c'est une subdivision, pas un élargissement. | **Validé** le 15/12/2026 |
| E-09 | **`extrait_track_point` n'a pas de clé possible.** La table exige un `uuid TEXT PRIMARY KEY` et un `kind` `NOT NULL` documenté `railways:switch, railways:buffer…`. Or les nœuds de `RailGraphs[]/Nodes[]` **ne portent aucun identifiant** (relevé du 16/12/2026 : leurs seules clés sont `Location`, `Normal`, `Connections`), et les clés de `Points` censées fournir le `kind` — `railways:switch`, `railways:buffer`, `railways:coupler`, `create:observer`, `createrailwaysnavigator:penalty_anchor` — **sont vides sur les deux maps**. L'issue #7 mappait la table sur `Nodes[]`, ce que ni le schéma ni le modèle ne permettent : `model.TrackPoint` la décrit comme « any **other** infrastructure point ». **Proposition** : laisser la table vide en F4a, les nœuds étant déjà portés par les extrémités de `extrait_track_edge`, et la remplir quand une map posera des aiguillages nommés. Remplir 6 135 lignes avec un UUID fabriqué donnerait une clé instable d'un import à l'autre. | ✅ **Validé** le 16/12/2026 : la table reste vide, et `schema.sql` dit pourquoi. Elle demeure dans le schéma — F7 ne doit pas la voir comme retirée. |
| E-10 | **`extrait_signal.kind` ne sait représenter qu'un sens.** Un signal Create est bidirectionnel : il porte `Type1` **et** `Type2` (`ENTRY_SIGNAL` ou `CROSS_SIGNAL`), plus `State1`/`State2` et `Group1`/`Group2` — un jeu par sens de circulation. Relevé sur Midway : 183 `ENTRY_SIGNAL` et 44 `CROSS_SIGNAL` en sens 1, 184 et 43 en sens 2, les deux sens différant sur certains signaux. La colonne unique en perd la moitié. **Proposition** : `kind` prend `Type1`, et deux colonnes `kind_reverse` et `signal_group_reverse` sont ajoutées, ou bien un signal devient deux lignes. En l'état, F4a ne relève que le sens 1. | ✅ **Validé** le 16/12/2026 : `kind_reverse` et `signal_group_reverse` ajoutées, plus `signal_group` pour le sens 1 qui manquait. Un signal reste une ligne. Mesure à l'appui : **85 signaux sur 227** diffèrent de type entre leurs deux côtés sur Midway, et les deux groupes sont **toujours distincts** — chaque côté protège un canton différent, donc la colonne unique perdait la moitié des rattachements. |
| E-11 | **`dimension_idx` est renseignable mais sans objet pour l'instant.** `Nodes[]/Location/D` et `Station/BlockEntityDimension` valent **0 partout** sur les deux maps, et `DimensionPalette` n'a qu'une entrée (`minecraft:overworld`). La colonne est lue et remplie, mais rien ne l'éprouve : les voies entre dimensions de Steam 'n' Rails n'apparaîtront qu'avec une map qui en pose. **Aucune action demandée** — l'écart est consigné pour que l'absence de test sur ce point ne passe pas pour un oubli. | **Pour information** |
| E-12 | **Un extracteur sauté fait disparaître ses données du fichier projet, au lieu de les laisser en place.** Quand un fichier déclaré manque — mod retiré, fichier déplacé, sauvegarde partielle — `runnable` saute l'extracteur sans rien dire, et la reconstruction vide alors ses tables comme si ces données n'avaient jamais existé. Mesuré le 23/12/2026 sur Midway, fichiers Navigator retirés : **les 12 lignes passent à 0, toutes signalées « removed », et un conflit est levé** sur la saisie qui les accompagnait. Au retour du fichier, tout repasse en « added ». Deux remèdes possibles, qui touchent la conception : porter dans `World` la distinction entre « aucune donnée » et « extracteur non exécuté », puis préserver les tables d'un extracteur sauté ; ou bien refuser l'import quand un fichier attendu manque alors que la base en porte les données. Le premier est plus fidèle au besoin, le second plus simple. **À arbitrer avant application** — le correctif dépasse ce que F7 devait livrer. | ✅ **validé et appliqué** le 23/12 — préservation retenue (D-47) |

> Le lot 0 avait connu l'écart inverse : E-03 proposait de passer de six à huit
> fonctionnalités et a été **refusé**, découpage maintenu au plan. La différence tient
> à la nature de la subdivision : E-03 sortait des sujets transverses (détection des
> mods, CI) pour en faire des fonctionnalités à part, alors que E-08 découpe une tâche
> unique — « lecture des données » — selon ses quatre sources réelles, telles que
> l'exploration du lot 0 les a relevées.

---

## 4. Jeu de recette

Les cas chiffrés s'exécutent sur l'extrait figé de `testdata/` (écart E-02 du lot 0),
et non sur les maps en jeu, à l'exception de R-07 qui porte précisément sur les
fichiers de la map.

### 4.1 Recette du lot 1

Les **neuf engagements** que le lot 0 a assignés au lot 1
([`lot-0.md`](lot-0.md) §4.2) sont repris ici pour y être exécutés. S'y ajoutent R-08,
déjà passé au lot 0 et redonné pour mémoire, puis R-19 à R-23, créés ici.

| # | Cas de test | Attendu | Fonctionnalité | État |
| --- | --- | --- | --- | --- |
| R-03 | Lecture du `create_tracks.dat` d'`Elderland` | `RailGraphs`, `SignalBlocks`, `Trains`, `DimensionPalette` lus | F1, F4a | ✅ 16/12 — `TestReadElderland` : 2 graphes, 9 gares, 18 signaux, 61 cantons, 531 tronçons, 1 dimension. (F1 l'avait passé le 15/12 au niveau du décodage) |
| R-04 | Lecture du `create_tracks.dat` de `Midway` (1,45 Mo) | Lecture complète sans erreur ni saturation mémoire | F1, F4a, F4b | ✅ 16/12 — `TestReadMidway` : 22 graphes, 113 gares, 227 signaux, 3 334 cantons, 6 173 tronçons, en 0,6 s |
| R-05 | Détection des mods sur `Elderland` | Electro Energetics : **déclaré sans données**. Navigator : **déclaré sans données** (0 ligne) | F2 | ✅ 16/12 — `TestDetectElderland` : les 28 mods relevés, Navigator et Electro Energetics **déclarés**, Steam 'n' Rails aussi (andésite seule) |
| R-06 | Détection des mods sur `Midway` | Electro Energetics : **actif**. Navigator : **actif** | F2 | ✅ 16/12 — `TestDetectMidway` : Create, Navigator (10 lignes), Steam 'n' Rails (3 matériaux) et Electro Energetics (126 717 o) **actifs** |
| R-07 | Horodatage des fichiers des deux maps en jeu, avant et après exécution | **Identique** : aucune écriture dans la map | F4a, F4b, F5, F6 | 🟡 En CI sur l'extrait figé (`TestReadNeverModifiesTheSave`, empreintes SHA-256) ; reste à rejouer sur les maps en jeu en fin de lot |
| R-08 | Décodage d'un identifiant stable (`TAG_Int_Array` de 4 entiers) | UUID conforme à celui affiché en jeu | F1 | ✅ 14/12 — `TestUUIDFromInts`, déjà passé au lot 0 |
| R-12 | Création d'un fichier projet vide depuis `schema.sql` | Base SQLite créée, schéma conforme | F3 | ✅ 16/12 — `TestCreateAppliesSchema` : 34 tables, 12 index, 2 vues, les trois familles présentes. Fichier vide : 316 Ko, créé en 12 ms |
| R-12 bis | **Réimport complet après saisie** : vider et reconstruire les tables `extrait_*`, avec une gare renommée et une gare détruite | Toutes les données `saisi_*` intactes, le nom de ligne saisi toujours rattaché malgré le renommage, la donnée orpheline convertie en conflit `pending` | F7 | ✅ 23/12 — `TestEnteredDataSurvivesAReimport`, `TestAnEnteredNameSurvivesARenameInTheSave`, `TestARenamedStationIsReportedAsModified`, `TestARemovedStationIsReported`, `TestAnAnnotatedStationGoneFromTheSaveBecomesAConflict` |
| R-12 quater | Export YAML des données saisies, puis réimport du fichier inchangé | Aucun changement détecté ; l'opération est tracée dans `sync_export` | F8 | ⬜ |
| R-12 quinquies | Réimport d'un fichier YAML volontairement erroné | Rejet avec l'emplacement de l'erreur dans `sync_export_issue` ; aucune application partielle silencieuse | F8 | ⬜ |
| R-19 | Import complet des deux maps, puis export JSON du modèle | Les deux maps s'importent ; le JSON produit permet de vérifier le contenu à l'œil | F4a, F4b, F5, F7 | ⬜ |
| R-20 | Lecture d'une sauvegarde corrompue : CRC gzip faussé, trailer ôté, corps tronqué, octets en trop après la racine | **Erreur dans les quatre cas.** Jamais de contenu partiel rendu en succès | F1 | ✅ 15/12 — `TestReadRejectsCorruptGzip`, `TestReadRejectsTrailingBytes` |
| R-21 | Lecture d'un fichier annonçant une longueur de tableau forgée | Refus **avant** l'allocation ; la mémoire consommée reste négligeable | F1 | ✅ 15/12 — `TestForgedLengthAllocatesNothing` : < 1 Mio pour une entrée annonçant 1 Gio |
| R-22 | Clés étrangères sur **plusieurs connexions simultanées** du fichier projet | `foreign_keys = 1` sur chacune, et une insertion orpheline refusée | F3 | ✅ 16/12 — `TestForeignKeysOnEveryConnection`, `TestForeignKeyIsEnforced` : 4 connexions sur 4, contre 1 sur 4 sans le pragma du DSN |
| R-23 | Invariant du modèle vérifié sur la base **appliquée**, non sur le texte du schéma | Aucune table `saisi_*` ne référence une table `extrait_*` | F3 | ✅ 16/12 — `TestNoForeignKeyFromSaisiToExtrait`, via `pragma_foreign_key_list` |
| R-24 | Extraction Navigator sur les deux maps | `Elderland` : 0 groupe, 0 ligne — et pourtant **1 train mesuré**, les deux fichiers s'évaluant séparément. `Midway` : 27 groupes, 82 quais, 10 lignes actives + 2 historiques, 376 arrêts mesurés | F5 | ✅ 18/12 — `TestReadVolumes`, `TestDeletedLinesAreKeptAsHistorical` |
| R-25 | Lecture d'un fichier de région : présence, décodage et bornes | Les 162 chunks de l'extrait se décodent ; un emplacement vide rend `ErrChunkAbsent` et non une erreur de lecture ; une longueur annoncée aberrante est refusée **avant** l'allocation | F6 | ✅ 18/12 — `TestPresentChunksCountsElderland`, `TestChunkAbsentOnEmptySlot`, `TestChunkRejectsLengthBeyondSectorCount` |
| R-26 | Jointure d'une gare de `data/` au bloc posé dans `region/` | Les 9 gares d'`Elderland` retrouvées par leur `Id`, et le test échoue si la marge d'un chunk devient inutile ou insuffisante | F6 | ✅ 18/12 — `TestStationsJoinTheirBlockEntity`, `TestMarginIsWhatMakesTheJoinComplete` |
| R-27 | **Extracteur sauté** : réimport d'une sauvegarde dont les fichiers Navigator ont été retirés, après saisie | Les 6 tables de Navigator gardent leurs lignes, rien n'est signalé « removed », aucun conflit n'est levé ; les tables des autres extracteurs restent reconstruites, et un temps mesuré dont la rame a disparu ne revient pas | F7 | ✅ 23/12 — `TestASkippedExtractorKeepsItsTables`, `TestASkippedExtractorDoesNotFreezeTheOtherTables`, `TestPreservedRowsDoNotOutliveTheirTrain`, `TestNothingIsPreservedWhenEveryExtractorRuns` |

R-19 est le **livrable du lot** tel que le plan le formule : « un import fonctionnel
des deux maps, avec export JSON du modèle pour vérification ». Il n'existait pas dans
les engagements du lot 0 et est créé ici.

R-20 et R-21 sont nés de la revue de code de F1 (15/12), qui a montré que le
décodeur acceptait l'un et l'autre en silence — voir la décision D-07. Ils sont
créés ici parce qu'aucun engagement du lot 0 ne couvrait la robustesse du
décodeur, seulement sa justesse sur des fichiers sains.

R-24 vient de F5 (18/12) : R-05 et R-06 portaient sur la **détection** du mod, pas
sur l'extraction de ses données. L'attendu d'`Elderland` est le plus instructif des
deux — 0 groupe et 0 ligne, mais **1 train mesuré** : `global_settings` et
`train_data` s'évaluent séparément, et conclure « Navigator n'a rien » du seul
premier fichier aurait perdu la mesure.

R-25 et R-26 viennent de F6 (18/12). Elles se répondent : R-25 porte sur le
**format** — ce qu'Anvil garantit indépendamment de ce qu'on y cherche — et R-26
sur la **jointure**, qui est le livrable de la fonctionnalité. R-26 est écrite
pour échouer dans les deux sens : si la marge d'un chunk cessait d'être
nécessaire, le test le dirait au lieu de laisser le code porter une précaution
périmée (D-34).


R-22 et R-23 viennent de F3 (16/12), pour la même raison : le lot 0 avait
vérifié les 29 contraintes du schéma, mais sur une base ouverte **une seule
fois**. R-22 ancre le réglage du DSN (D-10), sans lequel les clés étrangères ne
valent que pour la première connexion du pool. R-23 vérifie l'invariant du
modèle sur la base réellement construite plutôt que sur le texte du schéma :
c'est ce que SQLite a retenu qui protège les données saisies, pas ce que le
fichier `.sql` déclare.

> **R-07 est la recette de la règle absolue de lecture seule.** Elle porte sur les
> fichiers des maps en jeu, pas sur l'extrait, et se rejoue à chaque fin de lot. Son
> équivalent sur l'extrait figé, R-07 bis, reste exécuté en CI à chaque PR.
>
> **R-12 ter** (réattribution d'identifiant de composition, retrouvée par signature)
> apparaît dans le corps de F7 mais **relève du lot 3** : il suppose des compositions,
> qui n'existent qu'à partir du lot 2. Il reste donc un engagement, pas un cas de ce
> lot.

### 4.2 Recette de non-régression

Les cas du lot 0 qui restent exécutés en CI à chaque PR de ce lot : R-01 (build),
R-02 (build croisé), R-07 bis et R-07 ter (intégrité et complétude de `testdata/`),
R-14 et R-15 (règles de dépendance), R-13 (CI au vert).

Une PR de ce lot qui casse l'un d'eux n'est pas fusionnable.

### 4.3 Engagements renvoyés aux lots suivants

Le lot 1 lit des données dont il ne fait pas encore usage. Ces renvois sont inscrits
dans le schéma, en commentaire, pour qu'une colonne vide ne passe pas pour un oubli.

| Renvoyé | Vers | Porté par |
| --- | --- | --- |
| `extrait_carriage.seats`, `.storage_slots`, `.role` ; `extrait_train.composition_id` ; table `extrait_composition` | Lot 2 | F4b |
| `extrait_track_edge.electrified`, `.power_system` | Lot 4 | F4a |
| `extrait_station.usable_length`, `.platform_length` (lacune L-04) | Lot 4 | F4a, F6 |
| Écart de décompte des signaux : 264 blocs `create:track_signal` dans `region/` contre 227 points `create:signal` dans le graphe, sur `Midway` | Lot 4 | F6 |
| Lacunes L-09 (escalators, portiques non identifiés) et L-10 (rattachement à une gare non garanti) | Lots 4 et 7 | F6 |
| Déduction des lignes depuis les horaires Create (R-09, R-10), lecture du point de passage (R-11) | Lot 2 | F5 |

---

## 5. Points ouverts

| | Point | À trancher |
| --- | --- | --- |
| P-01 | ~~`BlockEntityPos` est nul (`[0 0 0]`) sur huit gares d'`Elderland` sur neuf.~~ | 🟡 **Repli traité le 16/12** (D-16) : après repli sur `Edge[]/Pos`, **zéro gare à l'origine** sur les deux maps, et les 113 positions renseignées de `Midway` inchangées. Le repli ne joue que si la voie dit autre chose que l'origine, `[0 0 0]` étant une position valide. **Reste ouvert** : la cause (hypothèse du chunk non chargé, non vérifiée) et la question de savoir si l'utilisateur doit être averti qu'une position est approchée — elle désigne le tronçon, pas le bloc, ce qui suffit à ouvrir la bonne région mais pas à placer la gare au bloc près. **Tranché en partie le 18/12/2026** (D-34) : la jointure n'a pas besoin que la position soit exacte, elle ouvre les chunks voisins — l'écart mesuré va jusqu'à un chunk, et 5 gares sur 9 tombent à côté. La question de l'avertissement à l'utilisateur reste ouverte et se posera au lot 4, quand une gare devra être placée au bloc près ; la cause reste non vérifiée. **Constat du 17/12** : le même défaut frappe les tuiles de signal — les 18 signaux d'`Elderland` écrivent `Tiles[].Pos` à `[0 0 0]`, et 8 des 227 de `Midway` aussi. Ce n'est donc pas propre aux gares mais à la sauvegarde elle-même, ce qui appuie l'hypothèse du chunk non chargé. Le repli y est le même (D-19). |
| P-02 | ~~L'extrait figé ne contient `region/` que pour `Elderland`. F6 ne peut donc pas être recettée sur `Midway`, dont les 113 gares couvrent 32 régions.~~ | ✅ **Tranché le 18/12/2026** par Tristan : garder `Elderland` seul. L'extrait suffit à éprouver le format — 162 chunks, 3 fichiers dont une région négative (`r.-1.0.mca`), et les 9 gares s'y joignent toutes. Ce que `Midway` apporterait en plus relève des **données** d'équipement (électrification, escalators, points de vente), renvoyées aux lots 4 et 7, et non de la **capacité** de lecture que livre F6. Enrichir l'extrait alourdirait le dépôt de plusieurs dizaines de Mo pour recetter ces lots-là, pas celui-ci. |
| P-03 | ~~`Read` ne reconnaît que gzip, et la borne de 64 Mio par tableau (D-07) est calibrée sur le NBT des `data/` : le plus gros tableau de `Midway` fait 13 336 entrées, soit 53 Ko.~~ | ✅ **Réglé le 18/12/2026** (D-33) : `nbt.Read` reconnaît gzip, zlib et le NBT nu, à l'en-tête du flux et non sur déclaration de l'appelant. La borne **tient sans changement** : mesuré sur les 162 chunks de l'extrait, le plus gros fait 130 536 octets décompressés, soit 127,5 Kio — trois ordres de grandeur sous la borne. Le format brut d'Anvil (schéma 3) est couvert par la même détection, un flux non compressé étant lu tel quel ; aucun chunk de l'extrait ne l'utilise. |
| P-04 | ~~La PR #20 est rédigée en anglais alors que le `CLAUDE.md` pose « Échanges et documents en français ».~~ | ✅ **Tranché le 16/12/2026** par Tristan : la règle est étendue, et le `CLAUDE.md` distingue désormais la langue du **dépôt** (PR, commits, branches, identifiants du code : anglais) de celle des **échanges et documents** (conversations, documents de lot, issues, commentaires du code : français). La frontière est celle du lecteur. |
