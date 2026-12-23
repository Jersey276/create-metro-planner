# Lot 3 : Réseaux et règles

Statut : **préparé, non démarré** · Préparé le 23/12/2026
Branche : `lot/3-reseaux-regles`

Ce lot regroupe les lignes en réseaux définis par le joueur et vérifie que chaque
réseau respecte ses propres règles. Un signalement n'est jamais bloquant : la
décision reste au joueur.

Il **dépend du lot 2** : une règle porte sur des lignes, des trains et des quais
que le lot 2 est seul à savoir lire. Ce document est écrit avant le lot 2 pour
fixer le périmètre et relever ce qui manque ; les fonctionnalités ne démarreront
qu'une fois le lot 2 livré.

---

## 1. Spécifications

### 1.1 Périmètre

| Inclus | Exclu |
| --- | --- |
| Réseaux définis par le joueur, une ligne dans un seul réseau | Suggestion automatique de réseau (reportée par le plan) |
| Une gare dans plusieurs réseaux, des réseaux partageant des voies | Mesure des quais et électrification (lot 4) |
| Liste définitive des règles, en trois familles | Règles de tarification (lot 7) |
| Moteur d'évaluation et signalement à trois niveaux | Blocage d'une action sur règle non respectée — jamais |
| Tabulation matériau de voie → écartement (lacune L-05) | Correction automatique d'une règle non respectée |

### 1.2 Ce que le lot 1 a déjà posé

Le schéma du lot 3 est **déjà appliqué**, créé en F3 et vérifié le 23/12 :

| Table | Rôle | État |
| --- | --- | --- |
| `saisi_network` | réseaux : nom unique, couleur, notes | prête |
| `saisi_network_station` | rattachement d'une gare à plusieurs réseaux | prête |
| `saisi_rule` | règles : famille, clé, paramètre libre, sévérité, activation | prête |

`saisi_rule` porte déjà les trois familles (`station`, `track`, `transfer`) et les
trois niveaux (`info`, `warning`, `error`) sous contrainte `CHECK`. Le champ `param`
est volontairement resté libre, la liste des règles devant être établie ici.

F8 a par ailleurs livré l'export et le réimport YAML de ces trois tables : une règle
se saisit, s'exporte et se relit déjà, sans qu'aucune règle n'existe encore.

### 1.3 Découpage en fonctionnalités

Six fonctionnalités, dont l'ordre suit une contrainte simple : **rien ne peut être
évalué avant que les règles soient définies**, et rien n'est affichable avant d'être
évalué.

| # | Fonctionnalité | Dépend de | Pourquoi dans cet ordre |
| --- | --- | --- | --- |
| F1 | Tabulation matériau → écartement | lot 1 | Lève L-05. Autonome, mesurable tout de suite : les 4 matériaux des maps sont connus. |
| F2 | Liste définitive des règles | — | Décision de périmètre à prendre avec Tristan avant d'écrire du code. |
| F3 | Réseaux : saisie et rattachement | lot 2 (lignes) | Une règle s'applique à un réseau ; sans réseau, rien à évaluer. |
| F4 | Moteur d'évaluation et signalement | F1, F2, F3 | Le cœur du lot. |
| F5 | Règles de station et de rail | F4 | Les deux familles que les données du lot 1 permettent déjà d'évaluer. |
| F6 | Règles de correspondance | F4, lot 2 (horaires) | Demande les temps de correspondance, donc les horaires du lot 2. |

**F1 et F2 peuvent démarrer avant le lot 2.** F1 ne dépend que des matériaux déjà
extraits ; F2 est un travail de spécification. Les quatre autres attendent le lot 2.

### 1.4 Les données mesurées le 23/12

Relevé par import complet des deux maps en jeu, avant tout développement du lot.

| Donnée | Elderland | Midway | Verdict |
| --- | --- | --- | --- |
| Matériaux de voie distincts | 1 (`create:andesite`) | **4** | ✅ F1 a de quoi se tabuler et s'éprouver |
| dont `railways:monorail` | — | 5 tronçons | ✅ cas d'écartement distinct, témoin pour les règles |
| dont `railways:tieless` | — | 63 tronçons | ✅ |
| dont `railways:blackstone_wide` | — | 10 tronçons | ✅ |
| Trains électriques | 0 | 29 | ✅ règle « train électrique / voie compatible » éprouvable |
| Trains en conduite automatique | 2 | 35 | ✅ règle « conduite automatique » éprouvable |
| Tronçons électrifiés | 0 | **0** | ❌ voir M-09 |
| Quais avec longueur utile | 0 | **0** | ❌ voir M-10 |
| Trains avec vitesse maximale | 0 | **0** | ❌ voir M-11 |

Midway porte **quatre matériaux de voie**, ce qui suffit à éprouver F1 et les règles
d'écartement sans enrichir les données de test. C'est le point le plus favorable de
ce relevé.

### 1.5 Choix techniques pressentis

- **Le moteur d'évaluation vit dans `internal/analysis`**, dont le contrat est « aucune
  entrée/sortie » : une règle se teste sur un modèle construit en mémoire, sans
  sauvegarde ni base. `TestAnalysisHasNoIO` l'impose déjà.
- **Une règle est une donnée, pas du code** : `saisi_rule` porte `rule_key` et un
  `param` libre, de sorte qu'ajouter une règle ne demande pas de migration de schéma.
  La correspondance clé → évaluateur se fait en Go.
- **La tabulation matériau → écartement est une table de correspondance en Go**, pas
  une colonne de base : elle décrit le mod, pas la map, et périmerait dans le fichier
  projet au prochain changement de Steam 'n' Rails.
- Les trois niveaux de signalement sont déjà contraints par le schéma ; le moteur
  rend des signalements, il n'écrit rien dans `saisi_*`.

---

## 2. Décisions

Aucune décision prise à ce stade. Ce qui engage ce lot vient d'ailleurs :
l'**invariant** « aucune clé étrangère de `saisi_*` vers `extrait_*` », porté par le
schéma et `docs/modele-donnees.md` plutôt que par une décision numérotée, et **D-04**
du lot 0 (les données saisies s'exportent en YAML, SQLite restant la source de
vérité), dont dépend la saisie des règles.

| # | Date | Décision | Justification |
| --- | --- | --- | --- |
| — | — | *(à compléter au démarrage du lot)* | |

---

## 3. Écarts avec le plan initial

Aucun écart constaté à ce stade. Le plan laisse explicitement ouverte la liste des
règles, ce qui est traité comme une tâche (F2) et non comme un écart.

| # | Écart | Statut |
| --- | --- | --- |
| — | *(aucun à ce jour)* | |

---

## 4. Jeu de recette

À établir au démarrage du lot. Les engagements déjà identifiables :

| # | Cas de test | Attendu | Fonctionnalité | État |
| --- | --- | --- | --- | --- |
| R-29 | Tabulation des 4 matériaux de Midway | Chaque matériau rend un écartement ; un matériau inconnu ne fait pas échouer la lecture mais se signale | F1 | ⬜ |
| R-30 | Une règle non respectée ne bloque rien | L'action aboutit, le signalement est rendu, la décision reste au joueur | F4 | ⬜ |
| R-31 | Une ligne appartient à un seul réseau, une gare à plusieurs | Contrainte tenue en base et dans l'interface | F3 | ⬜ |
| R-32 | Règle d'écartement sur le monorail de Midway | Le train au mauvais écartement est signalé, le bon ne l'est pas | F5 | ⬜ |

---

## 5. Manques relevés avant démarrage

Ces manques sont **consignés, pas tranchés**. Chacun bloque une règle que le plan
cite explicitement.

| | Manque | Conséquence | À trancher |
| --- | --- | --- | --- |
| M-09 | **L'électrification n'est lue nulle part.** `extrait_track_edge.electrified` et `.power_system` existent mais aucun code ne les renseigne : `internal/reader/electro` ne contient qu'un `doc.go`. Mesuré le 23/12 : **0 tronçon électrifié sur les deux maps**, alors que Midway porte 29 trains électriques. | Les règles « électrification requise », « système caténaire ou 3e rail » et « compatibilité train électrique / voie » sont inévaluables. | Le lot 1 renvoyait l'électrification au lot 4. Faut-il avancer `electro` au lot 3, ou borner les règles de rail à ce qui est lisible ? |
| M-10 | **La longueur utile des quais n'est pas mesurée.** `usable_length` et `platform_length` sont vides sur les deux maps (lacune L-04, renvoyée au lot 4). | Les règles « longueur de quai minimale » et « train plus long que le quai » — les deux premières que le plan cite — sont inévaluables. | Même question que M-09. Ces deux règles sont les plus citées du lot ; les reporter viderait F5 d'une bonne part. |
| M-11 | **La vitesse maximale des trains n'est pas extraite.** La colonne `extrait_train.max_speed` existe et `rebuild.go` l'écrit, mais `internal/reader/trains` ne renseigne jamais `MaxSpeed` : mesuré **0 train sur 41**. La sauvegarde porte `Speed`, `TargetSpeed` et `Throttle` sur chaque train, donc la donnée est atteignable. | Toute règle de vitesse, et l'estimation des temps de parcours en repli (lot 2), restent sans source. | Relève du lot 2, qui promet « vitesse maximale » parmi les données lues par train. À vérifier au démarrage du lot 2 plutôt qu'ici. |
