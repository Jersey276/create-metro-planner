# Lot 2 : Lignes, horaires et trains

Statut : **préparé, non démarré** · Préparé le 23/12/2026
Branche : `lot/2-lignes-horaires-trains`

C'est le lot prioritaire du plan : il donne une vue claire de chaque ligne, de ses
horaires et des trains qui la desservent. C'est aussi **le premier lot qui a une
interface** : le lot 1 a livré des paquets fonctionnels mais aucun point d'entrée
(P-05 du lot 1), donc rien de ce qui a été lu n'est encore visible.

---

## 1. Spécifications

### 1.1 Périmètre

| Inclus | Exclu |
| --- | --- |
| Point d'entrée : lancer un import et un export YAML depuis l'outil | Réseaux et règles (lot 3) |
| Lecture des horaires Create : arrêts, points de passage, temps d'arrêt | Mesure des quais, électrification des voies (lot 4) |
| Lignes : Navigator, déduites des horaires, saisies à la main | Carte du réseau (lot 5) |
| Résolution des destinations et détection des incohérences | Simulation de flux, optimiseur (lot 6) |
| Temps de parcours mesurés, estimés en repli | Tarification (lot 7) |
| Trains : capacité, rôle des wagons, correction manuelle | Résolution des conflits de synchronisation dans l'interface : **voir E-13** |
| Compositions déduites par regroupement, nom et livrées saisis | |
| Métrique : trafic potentiel par ligne | |
| Vues « lignes », « trains » et « compositions » de l'interface | |

### 1.2 Ce que le lot 1 a déjà posé

Le schéma du lot est **déjà appliqué**, et les tables de sortie existent :

| Table | Rôle | État |
| --- | --- | --- |
| `extrait_line`, `extrait_line_stop` | lignes et desserte, avec `is_waypoint` et `destination` brute | créées, remplies **pour Navigator seul** |
| `extrait_train`, `extrait_carriage` | trains et wagons, avec `line_uuid`, `role`, `seats`, `storage_slots` | trains remplis ; `line_uuid`, `role`, `seats`, `storage_slots` **vides** |
| `extrait_composition`, `extrait_train.composition_id` | compositions déduites | créées, **vides** |
| `extrait_measured_time`, `extrait_train_service` | temps mesurés par Navigator | remplies |
| `saisi_line`, `saisi_carriage_role`, `saisi_composition`, `saisi_livery` | nom, couleur, rôle forcé, nom et livrées de composition | créées, exportables en YAML |
| `vue_line`, `vue_carriage` | nom affiché (saisie d'abord, lecture en repli) et rôle effectif | créées |

Le lot 1 lit aussi les 10 lignes de Navigator (nom, couleur, arrêts, lignes
historiques) et les temps mesurés. Ce qui **n'est lu nulle part** — relevé le 23/12 sur
le code : les instructions d'horaire `createrailwaysnavigator:travel_section` et
`railways:waypoint_destination`, les conditions `create:delay`, la liste
`Contraption/Seats`, le parcours de `Contraption/Blocks`.

### 1.3 Découpage en fonctionnalités

Huit fonctionnalités. L'ordre suit trois contraintes : **rien ne se voit sans point
d'entrée** (F1), **les trains n'ont besoin d'aucune ligne pour être lus** (F5 à F7 sont
indépendantes de F2 à F4), et **une vue ne s'écrit qu'une fois ses données lues**.

| # | Fonctionnalité | Dépend de | Pourquoi dans cet ordre |
| --- | --- | --- | --- |
| F1 | Point d'entrée : import, export YAML, vue d'ensemble | lot 1 | Sans lui, ni les recettes reportées du lot 1 (R-12 bis, R-12 quater, R-12 quinquies, R-28) ni les vues suivantes ne sont jouables. |
| F2 | Horaires et lignes | F1 | Cœur du lot : lecture de `travel_section`, des points de passage et des temps d'arrêt, déduction des lignes sans Navigator. Vue « lignes ». |
| F3 | Destinations et incohérences | F2 | Une destination se résout en gare ou en groupe de gares (L-07) ; ce qui ne se résout pas est signalé. |
| F4 | Temps de parcours | F2 | Mesurés quand Navigator les porte, estimés en repli. L'estimation dépend de la vitesse (écart E-14). |
| F5 | Capacité et rôle des wagons | F1 | Places, stockage, rôle déduit, correction à la main. Indépendante des lignes. |
| F6 | Compositions | F5 | Regroupement par signature : demande des rôles fiables. |
| F7 | Vue « trains » et « compositions » | F5, F6, F2 pour la ligne | Fiche d'un train, liste, compositions. |
| F8 | Trafic potentiel par ligne | F2, F5 | Capacité par trajet × trajets par heure : demande les deux moitiés. |

**F2 à F4 et F5 à F6 sont deux chaînes indépendantes** : elles ne partagent ni fichier
source ni table de sortie, hormis `extrait_train.line_uuid` que F2 renseigne. Elles
peuvent avancer en parallèle une fois F1 livrée.

L'essentiel d'abord (CLAUDE.md) : F1, F2 puis F5 forment le chemin critique. F4 et F8
peuvent être livrées partiellement — la mesure sans l'estimation, par exemple — sans
invalider le reste.

### 1.4 Reports du lot 1 repris ici

| Report | Origine | Pris en charge par |
| --- | --- | --- |
| Point d'entrée d'import et d'export | P-05 | F1 |
| Recettes R-12 bis, R-12 quater, R-12 quinquies, R-28 à rejouer à la main | P-05 | F1 |
| Export JSON du modèle, livrable du plan non tenu | P-06, M-08 | F1 — **sa raison d'être est à rediscuter**, voir E-15 |
| Déduction des lignes depuis les horaires (R-09, R-10), lecture du point de passage (R-11) | lot 0 §4.2 | F2 |
| Catégorie de ligne (`Line.Category`), non lue en F5 faute de lien | D-28 | F2 : `travel_section` porte `TrainCategory` |
| Résolution d'une destination en gare ou en groupe (L-07) | exploration §9 | F3 |
| Vitesse maximale des trains : `max_speed` jamais renseignée, 0 train sur 41 | D-21, M-11 du lot 3 | F4, **voir E-14** |
| Capacité : `seats`, `storage_slots`, `role`, `composition_id` | §4.3 du lot 1 | F5, F6 |
| Unité et plage des vitesses (M-03, L-06) | modèle de données | F4, au besoin |

### 1.5 Choix techniques pressentis

- **L'interface lit la base, jamais la sauvegarde.** `TestUIDoesNotReadSaves` l'impose
  déjà : un import écrit dans le fichier projet, les vues le relisent. Le point
  d'entrée de F1 est donc un appel à `sync` et `exchange`, pas une lecture directe.
- **Une instruction d'horaire se lit sur son `Id`**, jamais sur ses conditions. Les
  trois valeurs en jeu sont `create:destination`, `railways:waypoint_destination` et
  `createrailwaysnavigator:travel_section`. Un `Id` inconnu est conservé et signalé,
  pas ignoré.
- **Une ligne déduite est identifiée par l'UUID que porte `travel_section`.** Sur une
  map sans Navigator, l'identifiant d'une ligne déduite est à définir : voir P-08.
- **Capacité, rôles et compositions se calculent dans `internal/analysis`**, sans entrée/
  sortie, sur un modèle construit en mémoire. L'extracteur ne lit que ce que la
  sauvegarde porte ; la déduction est une analyse. C'est la même frontière que pour les
  règles du lot 3.
- **Un rôle forcé n'est jamais écrasé par un import.** Il vit dans `saisi_carriage_role`,
  rattaché à `(train_uuid, position)`.
- **Le parcours de `Contraption/Blocks` est le seul coût** : 55 037 blocs sur Midway.
  Il se mesure avant d'être décidé en F5, et le résultat va dans le document.

---

## 2. Décisions

Aucune décision prise à ce stade. Les décisions du lot 0 qui engagent ce lot sont
**D-04** (export YAML), **D-05** (les horaires Create sont la source de vérité des
lignes) et l'écart **E-04** (origine d'une ligne, par ordre de priorité), puis, du
lot 1, **D-26** (−1 de Navigator devient « non mesuré », jamais 0), **D-27** (clés de
`Stops` triées numériquement) et **D-44** (la saisie est conservée jusqu'à
l'arbitrage).

| # | Date | Décision | Justification |
| --- | --- | --- | --- |
| — | — | *(à compléter au démarrage du lot)* | |

---

## 3. Écarts avec le plan initial

> Tout écart doit être validé par Tristan avant d'être appliqué.

| # | Écart | Statut |
| --- | --- | --- |
| E-13 | **Le plan range la résolution des conflits de synchronisation hors du lot 1 sans la placer ailleurs.** Le lot 1 exclut « résolution des conflits dans l'interface (lot 2) ». Le PLAN, lui, ne cite pas ce travail au lot 2. Il est pourtant nécessaire : `sync_conflict` accumule des conflits `pending` qu'aucun écran ne permet de trancher (garder, rattacher ailleurs, supprimer). **Proposition** : l'ajouter à F1 comme écran minimal, ou le reporter à une neuvième fonctionnalité si F1 grossit trop. | ⏳ **À valider** |
| E-14 | **La vitesse maximale d'un train n'existe pas dans la sauvegarde**, alors que le plan la liste parmi les données lues et en fait la base de l'estimation de repli (D-21). `Speed`, `TargetSpeed` et `Throttle` sont des instantanés. **Proposition** : ne pas inventer de valeur ; la vitesse est **saisie** par train ou par composition (nullable), l'estimation de repli s'affiche « non estimable » tant qu'elle manque, et la mesure de Navigator reste prioritaire. Alternative : une vitesse par défaut documentée, au risque de la faire passer pour une mesure. | ⏳ **À valider** |
| E-15 | **L'export JSON du modèle, annoncé au livrable du lot 1, perd sa raison d'être** (P-06) : il devait vérifier l'extraction en l'absence d'interface. **Proposition** : ne pas l'écrire, et retirer la mention du livrable du plan, les vues de F2 et F7 remplissant ce rôle. Alternative : un export de diagnostic simple, derrière un drapeau de ligne de commande. | ⏳ **À valider** |

---

## 4. Jeu de recette

Les cas chiffrés s'exécutent d'abord sur l'extrait figé `testdata/` (`Elderland`), puis
sur `Midway`. Les trois cas R-09 à R-11 sont les engagements du lot 0 pour ce lot ;
R-12 bis, R-12 quater, R-12 quinquies et R-28 sont ceux que le lot 1 a reportés
faute de point d'entrée.

| # | Cas de test | Attendu | Fonctionnalité | État |
| --- | --- | --- | --- | --- |
| R-09 | Lignes actives relevées sur `Midway` | Compte et UUID conformes au relevé figé : 10 actives, 2 historiques | F2 | ⬜ |
| R-10 | Déduction d'une ligne sur `Elderland`, sans Navigator | Origine « horaires Create », 2 arrêts et 1 point de passage | F2 | ⬜ |
| R-11 | Lecture du point de passage d'`Elderland` | Entrée `railways:waypoint_destination` lue comme point de passage sur le couple (ligne, station), sans condition de délai | F2 | ⬜ |
| R-12 bis | Réimport complet après saisie, **rejoué à la main** | Saisie intacte, nom de ligne toujours rattaché malgré un renommage, donnée orpheline convertie en conflit | F1 | ⬜ |
| R-12 quater | Export YAML puis réimport du fichier inchangé, **rejoué à la main** | Aucun changement détecté, opération tracée | F1 | ⬜ |
| R-12 quinquies | Réimport d'un YAML volontairement erroné, **rejoué à la main** | Rejet avec l'emplacement de l'erreur, rien d'appliqué | F1 | ⬜ |
| R-28 | Aller-retour YAML sur `Midway`, après casse volontaire | Erreurs avec ligne et colonne ; fichier corrigé revenu à l'identique | F1 | ⬜ |
| R-33 | Un train sans ligne est signalé « non rattaché », niveau info | Signalé en info, pas en erreur ; la draisine d'`Elderland` n'est pas bloquante | F2, F7 | ⬜ |
| R-34 | Destination introuvable | L'arrêt est conservé avec sa destination brute et signalé ; rien n'est perdu | F3 | ⬜ |
| R-35 | Un temps mesuré à −1 chez Navigator | Affiché « estimé » ou « non estimable », jamais 0 (D-26) | F4 | ⬜ |
| R-36 | Capacité d'un train de `Midway` | Places = somme de `Contraption/Seats` ; sièges Create et banquettes Interiors comptés, blocs Copycats+ ignorés | F5 | ⬜ |
| R-37 | Rôle d'un wagon forcé à la main, puis réimport | Le rôle forcé survit, le rôle déduit change si la map change | F5 | ⬜ |
| R-38 | Trains de même structure | Regroupés en une composition ; un wagon modifié sépare le train du groupe | F6 | ⬜ |
| R-39 | Trafic potentiel d'une ligne de `Midway` | Capacité par trajet × trajets par heure, valeur vérifiée à la main sur une ligne | F8 | ⬜ |
| R-07 | Horodatage des fichiers des deux maps avant et après import complet | **Identique** | toutes | ⬜ |

R-07, recette de la règle de lecture seule, se rejoue à chaque fin de lot.
Le parcours de `Contraption/Blocks` en F5 est la première lecture lourde du lot : R-07
y est à surveiller en particulier.

---

## 5. Points ouverts

| | Point | À trancher |
| --- | --- | --- |
| P-08 | **Identifiant d'une ligne déduite des horaires.** `travel_section` porte l'UUID d'une ligne **Navigator**. Sur une map sans Navigator, comme `Elderland`, aucune instruction ne porte d'UUID : l'identifiant d'une ligne déduite est à fabriquer, et il doit être **stable d'un import à l'autre** pour que la saisie reste rattachée (D-44). Candidats : empreinte de la suite des destinations ; UUID du train porteur de l'horaire. L'un casse au moindre ajout d'arrêt, l'autre à la suppression du train. | À trancher en F2, avant d'écrire le code. |
| P-09 | **Deux trains sur un même horaire.** Midway porte 38 trains pour 10 lignes. Les trains d'une ligne ont-ils tous le même horaire, ou chaque train a-t-il le sien ? La réponse décide si la ligne est portée par la **suite d'arrêts** ou par le **train**, et donc la forme de `extrait_line_stop`. Non relevé. | À mesurer au démarrage de F2. |
| P-10 | **Coût du parcours de `Contraption/Blocks`.** 55 037 blocs sur Midway, jamais décodés. Le décodage pèse déjà 190 fois la taille du fichier sur le reste (D-38). | À mesurer au démarrage de F5, avant de fixer l'approche. |
| P-11 | **Compositions et réimport.** Les identifiants de `extrait_composition` sont réattribués à chaque import : c'est la `signature` qui rattache le nom et les livrées saisis (R-12 ter, renvoyé au lot 3 par le lot 1). Le lot 3 le suppose livré par le lot 2 : à confirmer ici. | À trancher en F6. |
