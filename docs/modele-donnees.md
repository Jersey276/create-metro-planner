# Modèle de données du fichier projet

Livrable de la fonctionnalité **F4** du [lot 0](lots/lot-0.md) · 14/12/2026
Schéma exécutable : [`internal/store/schema.sql`](../internal/store/schema.sql)

Un fichier projet par map, au format SQLite, lu et écrit par `modernc.org/sqlite`
(Go pur, règle « pas de cgo »). Le schéma a été **appliqué sur une vraie base** et ses
contraintes vérifiées une à une : voir §7.

---

## 1. Principe : trois familles, jamais mélangées

C'est la séparation dont découle tout le reste.

| Préfixe | Famille | Cycle de vie |
| --- | --- | --- |
| `extrait_` | Données lues dans la sauvegarde | **Régénérées à chaque import**, jamais éditées à la main |
| `saisi_` | Données saisies par le joueur | **Jamais touchées par un import** |
| `sync_` | Imports, changements, conflits, échanges | Un en-tête par opération |

Le préfixe est porté par le nom de table plutôt que par un schéma séparé, parce que
SQLite n'a pas de schémas et qu'un développeur doit pouvoir voir la famille d'une
table sans consulter la documentation.

### 1.1 L'invariant qui fait tenir l'ensemble

> **Aucune table `saisi_*` ne porte de clé étrangère vers une table `extrait_*`.**

Ce n'est pas un oubli, c'est la condition pour que l'import soit rejouable :

- avec `ON DELETE CASCADE`, un réimport **détruirait** les données saisies, puisqu'il
  vide et reconstruit les tables extraites ;
- avec `RESTRICT`, il **empêcherait** de régénérer les tables extraites.

Le rattachement est donc vérifié par requête, à l'import, et non par le moteur. Les
données saisies devenues orphelines ne sont pas supprimées : elles deviennent un
conflit (§4). Toute clé étrangère ajoutée de `saisi_*` vers `extrait_*` serait une
régression — c'est écrit dans le schéma à l'endroit concerné.

### 1.2 Rattachement par identifiant stable, jamais par nom

Les données saisies référencent les **UUID de Create**, décodés depuis les
`TAG_Int_Array` de 4 entiers signés big-endian (confirmé en F1). Un renommage en jeu
ne casse donc rien. Vérifié en §7 : après renommage d'une gare, le nom de ligne saisi
reste rattaché.

**Exception assumée** : les compositions sont rattachées par **signature** et non par
identifiant, parce qu'elles n'existent pas dans la sauvegarde — elles sont déduites par
regroupement de trains de même structure, et leur identifiant numérique est réattribué
à chaque import. La signature (suite de rôles, longueurs, places, stockage) survit,
l'identifiant non. Vérifié en §7.

---

## 2. Données extraites

### 2.1 Réseau de voies

| Table | Contenu | Source F1 |
| --- | --- | --- |
| `extrait_rail_graph` | Graphes indépendants (22 sur Midway) | `RailGraphs` |
| `extrait_station` | **Quais**, avec nom, UUID et position du bloc | `RailGraphs[].Points["create:station"]` |
| `extrait_station_group` | Gares regroupant plusieurs quais | `StationTags` (Navigator) |
| `extrait_track_point` | Aiguillages, heurtoirs, attelages, ancres — **vide à l'issue du lot 1** (E-09) | `Points[...]`, une table, le type distingue |
| `extrait_track_edge` | Tronçons, avec matériau et longueur (6 173 sur Midway) | `Nodes[].Connections[]`, dédoublonnés (D-15) |
| `extrait_signal`, `extrait_signal_block` | Signaux (227 dans le graphe) et cantons (3 334) ; un signal porte **deux sens** (E-10) | `Points["create:signal"]`, `SignalBlocks` |

Trois points qui viennent directement des relevés de F1 :

1. **`extrait_station` contient des quais, pas des gares** au sens voyageur :
   « Kalington - platform C ». Le regroupement en gare passe par
   `extrait_station_group` quand Navigator est actif, et par `saisi_station_group`
   sinon. L'outil doit rester utilisable sans Navigator.
2. **L'écartement n'est pas un champ** : il est porté par `material`
   (`create:andesite`, `railways:monorail`…). La correspondance reste à tabuler
   au lot 3 (lacune L-05).
3. **`block_x/y/z` est le lien vers `region/`** : c'est `BlockEntityPos`, qui permet
   la lecture ciblée décidée en F2 — on sait où chercher avant d'ouvrir un `.mca`.
   Sur `Elderland`, huit gares sur neuf l'ont à `[0 0 0]` : un repli sur la voie
   prend alors le relais, mais seulement si celle-ci dit autre chose que
   l'origine, `[0 0 0]` restant une position valide (D-16).

> **227 ou 264 signaux ?** Les deux, et ils comptent des choses différentes :
> **227** points `create:signal` dans le graphe de `create_tracks.dat`, contre
> **264** blocs `create:track_signal` dans `region/`. Un signal du graphe porte
> un ou deux blocs physiques, listés dans ses `Tiles1`/`Tiles2` — vérifié le
> 16/12/2026 : les 227 signaux totalisent **exactement 264 blocs**, 190 signaux
> à un bloc et 37 à deux. Les deux relevés du lot 0 concordent donc. C'est le
> relevé du graphe qui alimente `extrait_signal` ; celui de `region/` concerne F6.
>
> Les deux positions d'un signal sont désormais relevées : `block_x/y/z` est le
> point sur la voie, `tile_x/y/z` le bloc réellement posé, lu dans
> `Tiles1`/`Tiles2`. Ils diffèrent de 4 à 12 blocs — un signal se pose à côté du
> rail qu'il protège — et c'est `tile_*` qui dit quelle région ouvrir au lot 6.

<!-- markdownlint-disable-next-line MD028 -->

> **Unité des coordonnées : les positions du graphe sont en demi-blocs.**
> Create stocke `Location/Pos` et `Edge/Pos` multipliés par deux
> (`TrackNodeLocation.java` : `Math.round(x * 2)` sur X et Z, `floor(y) * 2` sur
> Y ; `getLocation()` redivise). `BlockEntityPos` et les `Tiles[].Pos`, eux, sont
> de vrais `BlockPos` Minecraft et ne se convertissent pas.
>
> Vérifié le 17/12/2026 : le rapport entre le `BlockEntityPos` d'une gare et la
> position de son nœud vaut 2,00 sur les trois axes, et 5 938 des 6 135 nœuds de
> Midway ont une coordonnée impaire. Sans la conversion, le réseau de Midway
> mesurait **185 479 blocs au lieu de 92 740**, et les lots 5 et 6 auraient
> calculé des temps de parcours deux fois trop longs. Les longueurs sont
> calculées sur les demi-blocs puis divisées une fois, pour ne pas perdre le
> demi-bloc : le plus court tronçon de Midway mesure 0,5 bloc.

### 2.2 Lignes

`extrait_line` porte les deux attributs issus des écarts validés :

- **`origin`** (écart E-04) : `navigator`, `schedule` ou `manual`, par ordre de
  priorité. Une ligne déduite d'un horaire est de plein droit, pas un palliatif.
- **`status`** (décision D-05) : `active` ou `historical`. Une ligne disparue des
  horaires n'est **pas supprimée** — elle passe en historique, sinon les données
  saisies qui la référencent deviendraient orphelines sans raison visible.

`extrait_line_stop` porte **`is_waypoint` sur le couple (ligne, station)** et non sur
la station : une même station peut être un arrêt pour une ligne et un point de passage
pour une autre, « c'est l'horaire qui décide ».

**Critère de lecture, relevé le 14/12/2026** : l'`Id` de l'instruction d'horaire —
`railways:waypoint_destination` au lieu de `create:destination`. Ce n'est **pas**
l'absence de condition `create:delay`, qui n'en est qu'une conséquence. Dans le graphe,
un point de passage est une `create:station` ordinaire, sans aucun marqueur : c'est bien
l'horaire, et lui seul, qui porte l'information.

Le champ `destination` conserve **le texte brut de l'horaire**, même quand aucune gare
ne correspond. C'est ce qui permet au lot 2 de signaler l'incohérence (« gare
introuvable ») au lieu de perdre l'arrêt — et de traiter les destinations sans numéro
de quai, qui désignent probablement des groupes de gares (lacune L-07).

**Sections et rattachement des trains** (lot 2, F1). Un horaire est découpé en
sections, chacune ouverte par une instruction `travel_section` qui la rattache à une
ligne Navigator ; l'horaire étant cyclique, les arrêts qui précèdent la première
section appartiennent à la dernière. Un horaire peut donc desservir **plusieurs
lignes** — deux sens portés par deux lignes, ou une ligne à fourche —, d'où la table
`extrait_train_line`, qui rattache un train à chacune ; `extrait_train.line_uuid`
n'est renseigné que s'il n'y en a qu'une. Un horaire sans aucune section, cas d'une
map sans Navigator, devient une ligne d'origine `schedule`, identifiée par
l'empreinte de sa desserte : deux trains au même horaire n'en font qu'une.

### 2.3 Trains, wagons, compositions

`extrait_train` et `extrait_carriage` suivent les champs relevés en F1. Deux
précautions tirées de l'exploration :

- **`electric` et `pickup_type`** se déduisent du **contenu** des champs `CEE*`, jamais
  de leur présence : Electro Energetics les écrit dans les trains de Create même sur
  une map où il n'est pas utilisé (décision D-03).
- **`seats`** compte les blocs-sièges de `Entity/Contraption/Blocks` — sièges Create et
  banquettes Create: Interiors, siège du conducteur compris — et **`storage_slots`** les
  emplacements des conteneurs embarqués (D-84 et D-85 du lot 2). La liste
  `Contraption/Seats` n'est pas retenue : elle est vide sur certaines rames.
- **`passenger_seats`** vaut `seats` moins le siège du conducteur sur un wagon à
  commandes d'un train qui n'est pas conduit par blaze burner. Elle est calculée à
  l'import, par `analysis.DeduceRoles`, et c'est la seule écriture de cette règle : la
  vue `vue_carriage` la lit selon le rôle effectif (D-87 du lot 2).
- **`has_controls`** se lit sur `FrontControls` / `BackControls` de la contraption, et
  **`auto_driven`** sur `FrontBlazeConductor` / `BackBlazeConductor` (D-86 du lot 2).

Le **rôle** d'un wagon est déduit dans `extrait_carriage.role` et corrigé dans
`saisi_carriage_role`. La vue `vue_carriage` applique la priorité, pour qu'aucun
appelant n'ait à y penser.

### 2.4 Temps mesurés (écart E-05)

`extrait_measured_time` et `extrait_train_service` accueillent les temps **observés en
jeu** par Navigator (`Dwell`, `Leg.Reference`, `TotalDuration`). Ils coexistent avec les
temps estimés plutôt que de les remplacer : les deux sources doivent pouvoir être
comparées.

`schedule_index` conserve l'index d'origine, car les clés de `Stops` ne sont pas
contiguës côté Navigator (`0`, `2`…) : ce sont des index dans l'horaire, pas des rangs.

---

## 3. Données saisies

| Table | Ce qu'elle porte | Pourquoi elle est saisie |
| --- | --- | --- |
| `saisi_line` | **Nom affiché et couleur** d'une ligne | Ils n'existent **nulle part** dans la sauvegarde (L-01, L-03) |
| `saisi_network` | Réseaux (Métro, Intercité, Fret) | Regroupement défini par le joueur |
| `saisi_rule` | Règles par réseau, en 3 familles | Propres à chaque réseau |
| `saisi_station_type` | Type **forcé** d'une station | La détection par préfixe est recalculée, le forçage non |
| `saisi_station_prefix` | Préréglage des préfixes | Réglable par projet |
| `saisi_station_group` | Regroupement manuel de quais | Nécessaire sans Navigator |
| `saisi_network_station` | Gares d'un réseau | Une gare peut être dans plusieurs réseaux |
| `saisi_carriage_role` | Correction d'un rôle de wagon | Prioritaire sur la déduction |
| `saisi_composition`, `saisi_livery` | Nom et livrées d'une composition | Le joueur les nomme |

`saisi_rule.severity` est contraint à `info`, `warning` ou `error` : une règle non
respectée **n'est jamais bloquante**, la décision reste au joueur (plan, lot 3).

La liste définitive des règles étant fixée au démarrage du lot 3, `rule_key` et `param`
restent libres : le schéma n'anticipe pas une liste qu'il faudrait migrer.

---

## 4. Synchronisation

« On garde uniquement le dernier état, sans historique complet » (plan, lot 1). Les
imports sont donc conservés comme **en-têtes** (`sync_import`), mais pas les états
successifs des objets.

- `sync_change` : le rapport de changements — ajouts, modifications, suppressions.
- `sync_conflict` : un changement qui **touche une donnée saisie**. Résolution
  `pending`, `kept`, `reassigned` ou `deleted`, avec `resolved_to` pour un
  rattachement ailleurs.

Tant qu'un conflit est `pending`, **la donnée saisie est conservée**. L'outil ne décide
pas à la place du joueur : c'est la traduction directe de la règle de lecture seule
appliquée aux données du projet.

Un index partiel (`idx_conflict_pending`) couvre la seule requête chaude : les conflits
restant à traiter.

---

## 5. Export et réimport (décision D-04)

**Décidé le 14/12/2026** : les données saisies s'exportent en **YAML**, s'éditent à la
main et se réimportent. SQLite reste la source de vérité ; le YAML est un format
d'échange, pas un second entrepôt.

**YAML plutôt que JSON** : l'intérêt de l'export est d'être lu et modifié à la main. Le
YAML accepte les commentaires — ce qui compte pour des règles de réseau, où le *pourquoi*
d'un seuil vaut autant que le seuil — et se relit mieux dans un diff Git. JSON n'a pas de
commentaires, ce qui est rédhibitoire ici.

Ce que cela apporte :

- sauvegarde lisible et suivie dans Git, à côté du dépôt du projet ;
- saisie en masse au clavier, plus rapide qu'à la souris pour une dizaine de lignes ;
- recours si le fichier SQLite est corrompu.

Ce que cela coûte, et qui est provisionné dans le schéma :

- `sync_export` trace chaque opération, avec une **`format_version` distincte de la
  version du schéma** : un fichier écrit par une version antérieure doit être relu, ou
  refusé avec un message clair ;
- `sync_export_issue` liste les anomalies d'un fichier édité à la main, avec leur
  **emplacement** (`lines[3].color`). Un fichier n'est jamais appliqué partiellement en
  silence : d'où le statut `partial`, visible dans l'interface.

Le réimport est toujours **explicite**, jamais déclenché automatiquement par la présence
d'un fichier.

---

## 6. Vues de confort

Trois vues seulement, là où la règle serait sinon réécrite par chaque appelant :

| Vue | Ce qu'elle résout |
| --- | --- |
| `vue_line` | Nom saisi, sinon nom technique, et **`name_is_missing`** pour que l'interface montre qu'une ligne déduite n'a pas de nom (E-04). Plus le nombre d'arrêts, points de passage exclus. |
| `vue_carriage` | Rôle effectif : la correction manuelle prime, avec `role_is_manual` pour l'afficher. Et la capacité comptée selon ce rôle effectif : voyageurs, bagages, fret (D-87 du lot 2). |
| `vue_train_capacity` | Capacité d'un train, somme de ses wagons, et **`is_mixed`** : voyageurs et fret dans le même train (D-87 du lot 2). |

---

## 7. Vérifications effectuées

Le schéma n'est pas seulement écrit : il a été **exécuté**. C'est la leçon tirée de F3
(un artefact qui « compile » ne prouve rien tant qu'il n'a pas tourné).

| Vérification | Résultat |
| --- | --- |
| Application du schéma sur une base neuve, via `modernc.org/sqlite` | **OK** — 34 tables, 12 index, 2 vues |
| Contraintes `CHECK` et clés étrangères, 29 cas valides et invalides | **29/29 conformes** |
| Contraintes des tables d'export, 6 cas | **6/6 conformes** |
| **Survie des données saisies à un réimport complet** | **OK** — les 5 familles saisies intactes après vidage et reconstruction des tables extraites |
| Renommage d'une gare en jeu | **OK** — le nom de ligne saisi reste rattaché |
| Suppression d'une gare en jeu | **OK** — la donnée saisie orpheline est détectable par requête, donc convertible en conflit |
| Composition retrouvée malgré réattribution de son `id` (1 → 7) | **OK** — grâce au rattachement par signature |
| Taille aux volumes de Midway, avec 20 000 tronçons (≈ 10× le relevé) | **2,65 Mo** — aucun enjeu de volume |

Les programmes de vérification sont jetables et n'ont pas été versionnés ; les cas
correspondants sont repris comme engagements de recette du lot 1 (R-12 et variantes,
voir `docs/lots/lot-0.md` §4.2) : ils seront rejoués depuis `internal/store`, qui
reste à écrire.

---

## 8. Points laissés ouverts

| # | Point | Renvoyé à |
| --- | --- | --- |
| M-01 | Forme exacte de la donnée « point de passage » dans l'horaire — aucune n'existe en jeu (L-02) | lot 1, après enrichissement de la map de test |
| M-02 | Correspondance matériau de voie → écartement (L-05) | lot 3 |
| M-03 | Unité et plage des vitesses (L-06) | lot 2 |
| M-04 | Liste définitive des règles de réseau — `rule_key` et `param` restent libres | lot 3 |
| M-05 | Rattachement des équipements hors station (L-10) : aucune table prévue, car le critère même est à trancher | lots 4 et 7 |
| M-06 | Schéma du lot 7 (tarification, billets) : non couvert ici | lot 7 |
| M-07 | Mécanisme de migration entre versions de schéma — `meta.schema_version` existe, la procédure non | lot 1 |
