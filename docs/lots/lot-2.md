# Lot 2 : Lignes, horaires et trains

Statut : **en cours** (1 fonctionnalité sur 7, F2 étant fondue dans F1) · Préparé le 23/12/2026 · Démarré le 23/12/2026
Branche : `lot/2-lignes-horaires-trains`
Issue de lot : [#13](https://github.com/Jersey276/create-metro-planner/issues/13)

C'est le lot prioritaire du plan : il donne une vue claire de chaque ligne, de ses
horaires et des trains qui la desservent. C'est aussi **le premier lot qui a une
interface** : le lot 1 a livré des paquets fonctionnels mais aucun point d'entrée
(P-05 du lot 1), donc rien de ce qui a été lu n'est encore visible.

Les issues du lot ont été rédigées le 15/12/2026, avant le lot 1. Ce document les
reprend et les met à jour avec ce que le lot 1 a livré depuis.

---

## 1. Spécifications

### 1.1 Périmètre

| Inclus | Exclu |
| --- | --- |
| Lignes : Navigator, déduites des horaires, saisies à la main | Réseaux et règles (lot 3) |
| Horaires Create : arrêts, points de passage, temps d'arrêt | Mesure des quais, électrification des voies (lot 4) |
| Temps de parcours mesurés, estimés en repli | Carte du réseau (lot 5) |
| Détection des incohérences | Simulation de flux, optimiseur (lot 6) |
| Trains : capacité, rôle des wagons, correction manuelle | Tarification (lot 7) |
| Compositions déduites par regroupement, nom et livrées saisis | |
| Vues « lignes », « gares », « trains », « compositions » et trafic potentiel | |
| Point d'entrée : lancer un import et un export YAML depuis l'outil (E-13) | |

### 1.2 Ce que le lot 1 a déjà posé

| Table | Rôle | État au 23/12 |
| --- | --- | --- |
| `extrait_line` | lignes, avec `origin`, `status`, `raw_name`, `raw_color`, `category` | remplie **pour Navigator seul** : nom, couleur, 2 lignes historiques ; `category` vide (D-28) |
| `extrait_line_stop` | desserte, avec `is_waypoint` et `destination` brute | **vide** : Navigator ne porte pas la desserte |
| `extrait_train`, `extrait_carriage` | trains et wagons | remplis ; `line_uuid`, `role`, `seats`, `storage_slots`, `max_speed` **vides** |
| `extrait_composition`, `extrait_train.composition_id` | compositions déduites | **vides** |
| `extrait_measured_time`, `extrait_train_service` | temps mesurés par Navigator | remplies, −1 rendu « non mesuré » (D-26) |
| `saisi_line`, `saisi_carriage_role`, `saisi_composition`, `saisi_livery` | données saisies | créées, exportables en YAML (F8 du lot 1) |
| `vue_line`, `vue_carriage` | nom affiché, rôle effectif | créées |

**Rien ne lit encore les horaires** : relevé le 23/12 sur le code, aucune occurrence de
`travel_section`, `waypoint_destination` ni `create:delay` hors des commentaires, et
`Contraption/Seats` n'est pas lue non plus.

### 1.3 Découpage en fonctionnalités

Les six fonctionnalités des issues sont reprises telles quelles. Une septième, le point
d'entrée, est ajoutée par l'écart E-13.

| # | Fonctionnalité | Issue | Dépend de | État |
| --- | --- | --- | --- | --- |
| F1 | Lignes et desserte depuis les horaires Create | [#14](https://github.com/Jersey276/create-metro-planner/issues/14) | lot 1 | ✅ **livrée** — [PR #32](https://github.com/Jersey276/create-metro-planner/pull/32) fusionnée le 24/12 · F2 fondue dedans (D-57) |
| F2 | Nom, couleur et statut des lignes via Navigator | [#15](https://github.com/Jersey276/create-metro-planner/issues/15) | F1 | ➡️ **fondue dans F1** (D-57) |
| F3 | Capacité des wagons et rôles | [#16](https://github.com/Jersey276/create-metro-planner/issues/16) | lot 1 | 🟡 en cours — sur `feat/2-carriage-capacity` (D-85 à D-87) |
| F4 | Compositions, noms et livrées | [#17](https://github.com/Jersey276/create-metro-planner/issues/17) | F3 | ⬜ |
| F5 | Temps de parcours et incohérences | [#18](https://github.com/Jersey276/create-metro-planner/issues/18) | F1 | ⬜ |
| F6 | Vues des lignes, trains et trafic potentiel | [#19](https://github.com/Jersey276/create-metro-planner/issues/19) | F1 à F5, F7, F8 | ⬜ |
| F7 | Point d'entrée : import, export YAML, conflits | *brouillon* | lot 1 | 🟡 **en cours** — F7a (accueil, import, rapport) livrée : [PR #33](https://github.com/Jersey276/create-metro-planner/pull/33) fusionnée le 29/12 (D-72 à D-74) ; F7b (échange YAML) livrée : [PR #35](https://github.com/Jersey276/create-metro-planner/pull/35) fusionnée le 30/12 (D-75, D-76) ; F7c à suivre (D-66) |
| F8 | Rattachement des quais aux groupes de gares (E-17) | *à créer* | F1 | ⬜ |

#### Ce qui peut avancer en parallèle

Deux chaînes indépendantes, qui ne partagent ni fichier source ni table de sortie,
hormis `extrait_train.line_uuid` que F1 renseigne :

| Chaîne | Fonctionnalités | Condition d'entrée |
| --- | --- | --- |
| Lignes | **F1** → F2, F5 | aucune |
| Trains | **F3** → F4 | aucune |
| Interface | **F7** → F6 | F7 : aucune ; F6 : les deux chaînes |

F1, F3 et F7 peuvent démarrer ensemble. L'essentiel d'abord (CLAUDE.md) : **F1 est le
chemin critique**, F7 vient juste après parce que sans elle aucune recette manuelle
n'est jouable.

#### F2 : ce que le lot 1 a déjà fait

L'issue #15 a été écrite avant le lot 1. L'extracteur Navigator livré en F5 du lot 1
(PR #25) lit déjà `TrainLines` (nom, couleur convertie en `#RRGGBB`) et établit les
lignes historiques par le journal des départs. La question de l'issue sur la colonne de
couleur est close : `extrait_line.raw_color` a été ajoutée au schéma.

**Ce qui reste à F2** :

- la catégorie d'une ligne, rattachée par le `TrainCategory` de `travel_section` (D-28
  du lot 1 l'avait renvoyée ici faute de lien) ;
- la fusion des deux sources : une ligne lue par Navigator et retrouvée dans un horaire
  reste `navigator` (ordre de priorité de E-04), et la desserte lue en F1 s'y rattache ;
- le statut confronté aux horaires, qui sont la source de vérité (D-05), et non au
  seul journal.

F2 est donc courte. Elle pourrait être fondue dans F1 : à décider au démarrage de F1.

#### F7 : point d'entrée

Ajoutée par E-13. Elle couvre :

- lancer un import d'une sauvegarde depuis l'interface, et afficher son rapport de
  changements ;
- lancer un export YAML des données saisies, et un réimport ;
- trancher un conflit `pending` (garder, rattacher ailleurs, supprimer), dont l'écran
  était exclu du lot 1 au profit du lot 2 sans que le plan ne le cite ;
- un écran d'accueil qui affiche ce que la base contient, et remplace l'export JSON de
  vérification (E-15).

Elle se livre en trois PR (D-66) :

| Étape | Contenu | Recettes |
| --- | --- | --- |
| F7a | Dossier de projets, menu du bandeau, choix et vérification d'une sauvegarde, import, rapport de changements, écran d'accueil | R-62 à R-67 |
| F7b | Export YAML des données saisies et réimport, avec les anomalies et leur emplacement | R-12 quater, R-12 quinquies, R-28 |
| F7c | Résolution des conflits : garder, rattacher ailleurs, supprimer | R-12 bis, R-58 |

### 1.4 Reports du lot 1 repris ici

| Report | Origine | Pris en charge par |
| --- | --- | --- |
| Point d'entrée d'import et d'export | P-05 | F7 |
| Recettes R-12 bis, R-12 quater, R-12 quinquies, R-28 à rejouer à la main | P-05 | F7 |
| Export JSON du modèle, livrable du lot 1 non tenu | P-06, M-08 | F7, **voir E-15** |
| Écran de résolution des conflits | §1.1 du lot 1 | F7, **voir E-13** |
| Déduction des lignes (R-09, R-10), point de passage (R-11) | lot 0 §4.2 | F1 |
| Catégorie de ligne | D-28 | F2 |
| Résolution d'une destination en gare ou en groupe de gares | L-07 | F1 |
| Vitesse maximale : `max_speed` jamais renseignée, 0 train sur 41 | D-21, M-11 du lot 3 | F5, **voir E-14** |
| `seats`, `storage_slots`, `role`, `composition_id` | §4.3 du lot 1 | F3, F4 |

### 1.5 Choix techniques pressentis

- **L'interface lit la base, jamais la sauvegarde.** `TestUIDoesNotReadSaves` l'impose
  déjà : un import écrit dans le fichier projet, les vues le relisent.
- **Une instruction d'horaire se lit sur son `Id`**, jamais sur ses conditions :
  `create:destination`, `railways:waypoint_destination`,
  `createrailwaysnavigator:travel_section`. Un `Id` inconnu est conservé et signalé.
- **Rôles, compositions et trafic potentiel se calculent dans `internal/analysis`**, sans
  entrée/sortie. L'extracteur lit ce que la sauvegarde porte, la déduction est une
  analyse.
- **Un rôle forcé n'est jamais écrasé par un import** : il vit dans
  `saisi_carriage_role`, rattaché à `(train_uuid, position)`.
- ~~**Les places se lisent dans `Contraption/Seats`**, une longueur de liste.~~ **Remplacé
  par D-84** : les places se comptent sur les blocs-sièges de `Blocks/BlockList`, que
  le stockage demande de parcourir de toute façon.

---

## 2. Décisions

Engagent aussi ce lot : **D-04**, **D-05** et les écarts
**E-04**, **E-05** du lot 0 ; **D-21**, **D-26**, **D-27**, **D-28** et **D-44** du lot 1.

| # | Date | Décision | Justification |
| --- | --- | --- | --- |
| D-54 | 23/12/2026 | **La desserte d'une ligne est prise sur l'horaire d'un seul de ses trains, celui de plus petit UUID.** | Mesuré au démarrage de F1 (P-09) : sur Midway, les trains d'une même ligne ont **tous exactement le même horaire** — 1 horaire distinct par ligne, jusqu'à 9 trains sur la ligne A. Lire un horaire suffit donc. L'ordre des UUID plutôt que celui du fichier, pour que la desserte ne change pas d'un import à l'autre si Create réordonne ses trains. Le cas de trains divergents sur une même ligne reste possible en jeu : il relève des incohérences de F5. |
| D-55 | 23/12/2026 | **Une ligne déduite d'un horaire sans `travel_section` est identifiée par l'empreinte de sa desserte**, mise en forme d'UUID version 5. | Tranché par Tristan (P-08), entre l'empreinte et l'UUID du premier train. Deux trains au même horaire donnent une seule ligne, ce que D-54 rend nécessaire. Contrepartie assumée : modifier l'horaire en jeu crée une nouvelle ligne, et la saisie de l'ancienne devient un conflit à rattacher (D-44, D-45). L'empreinte porte sur le genre de chaque entrée (arrêt ou point de passage) et sa destination, rien d'autre : un temps d'arrêt modifié ne change pas la ligne. Sa valeur est figée par un test, un changement de calcul détachant toutes les saisies au premier import suivant. |
| D-56 | 23/12/2026 | **Un train se rattache à ses lignes par une table `extrait_train_line`**, et `extrait_train.line_uuid` n'est renseigné que s'il n'y en a qu'une. `store.SchemaVersion` passe à 2. | Application de l'écart E-16, tranché par Tristan. Mesuré au démarrage : 2 horaires de Midway portent deux lignes chacun (la F et le tram, dédoublés par sens) ; une colonne unique aurait laissé « F - C.C. Hospital » et « Green Line - Eng » sans aucun train. Tristan a depuis fusionné ces lignes en jeu, mais garde le cas comme possible — ligne à fourche notamment. L'extrait figé le conserve, et c'est lui que la recette éprouve. **Conséquence** : un fichier projet créé avant F1 n'a pas la table et doit être recréé, la procédure de migration n'existant pas (M-07). Aucun fichier de ce type n'existe hors des tests, faute de point d'entrée. |
| D-57 | 23/12/2026 | **F2 est fondue dans F1.** | Tranché par Tristan (P-10). Ce que le lot 1 n'avait pas fait de F2 — la catégorie et la fusion des sources — se lit dans les instructions `travel_section` que F1 lit de toute façon. La PR de F1 ferme donc aussi #15, et ses recettes R-34 à R-38 sont jouées en F1. |
| D-58 | 23/12/2026 | **Un horaire se découpe en sections, une par `travel_section`, et les arrêts qui précèdent la première appartiennent à la dernière si l'horaire est cyclique.** La gare revendiquée par `IncludePreviousStation` s'ajoute en tête de section, sauf si la ligne la dessert déjà par une autre de ses sections. | Relevé sur Midway : 68 sections, dont la plupart **ne sont pas en tête d'horaire** — la ligne A commence par 7 arrêts avant sa première section. Sans le report cyclique, ces arrêts n'auraient appartenu à aucune ligne. `IncludePreviousStation` vaut 1 sur 41 sections : c'est la gare de départ du trajet. Le test d'appartenance remplace un premier critère, « la section précédente sert une autre ligne », qu'un test a pris en défaut : sur un horaire non cyclique à une section, la section précédente était elle-même, et la gare de départ se perdait. |
| D-59 | 23/12/2026 | **Une destination se résout par son nom exact, puis par le graphe du train ; si plusieurs quais restent candidats, la gare reste non résolue.** | Les 379 destinations des deux maps correspondent toutes exactement à un nom de gare, sans joker. Mais Midway compte 113 gares pour 91 noms, et **8 arrêts** (lignes A, B, C et D) désignent deux quais homonymes **du même graphe** : Create choisit alors en jeu le quai libre. Ce n'est pas une gare introuvable, et F5 devra les distinguer : `station_uuid` est nul dans les deux cas, mais seule l'absence de tout candidat est une incohérence. |
| D-60 | 23/12/2026 | **La déduction des lignes vit dans `internal/analysis`, appelée par `sync.Import` avant la reconstruction.** `extrait_line` et `extrait_line_stop` n'appartiennent plus à Navigator seul ; quand Navigator est sauté, ses lignes de l'import précédent sont rechargées dans le `World` avant la déduction, comme s'il les avait relues. | L'architecture range les lignes dans `analysis`, et la déduction a besoin de trois extractions à la fois : gares, trains, lignes de Navigator. L'extracteur de trains relève l'horaire tel quel. Conséquence sur D-47 : les lignes se relisent désormais dans les horaires, toujours disponibles, donc les préserver en bloc figerait une desserte périmée. Seul ce que Navigator apporte est rechargé. **Précision de la simplification** : un premier jet reportait ces champs après la déduction, dans la reconstruction, ce qui faisait une seconde fusion à côté de celle de `DeriveLines`. Les recharger avant fait de la déduction le seul lieu de fusion, et laisse la reconstruction à sa tâche d'écriture. Vérifié par mutation : sans le rechargement, le réimport sans Navigator signale des changements, ce que le test interdit désormais. |
| D-61 | 23/12/2026, **révisée le 23/12/2026** | **Le temps d'arrêt est converti en ticks à la lecture ; un délai illisible laisse l'entrée sans temps d'arrêt et la marque d'une anomalie, sans faire échouer l'import.** | `create:delay` porte une valeur et une unité : relevé sur les deux maps, 295 délais en secondes (unité 1) et 83 en minutes (unité 2). **Énoncé initial** : une unité inconnue faisait échouer l'import. La revue de code de F1 a montré que c'était disproportionné : une seule entrée étrange, venue d'un mod ou d'une future version de Create, faisait perdre gares, voies et trains de toute la sauvegarde. La règle D-07, qui fait échouer la lecture, vise la corruption, pas une valeur d'énumération inattendue. Convertir au hasard reste exclu, cela fausserait le temps d'arrêt sans le dire. `ScheduleEntry.Anomaly` garde la trace, et les incohérences de F5 la signaleront. Même traitement pour un groupe de conditions mal formé. |
| D-62 | 23/12/2026 | **Une section dont la ligne est absente ou vaut l'UUID nul ne désigne aucune ligne** : ses arrêts ne sont rattachés à rien, et le train garde les lignes de ses autres sections. | Trouvé par la revue de code de F1. Aucune des 68 sections de Midway n'est sans ligne, mais un UUID nul pris au mot créerait une ligne fantôme `00000000-…`, active et sans nom, à laquelle tous les trains concernés seraient rattachés. Verser ces arrêts dans la section précédente a été écarté : une section explicitement sans ligne — un trajet vers le dépôt, par exemple — n'a pas à grossir la desserte d'une ligne. F5 pourra les signaler. **Précision de la simplification** : la règle vit dans `nbt.GetUUIDOr`, et non dans l'extracteur de trains. Elle vaut ainsi pour tout identifiant facultatif, dont le graphe d'un train : un UUID nul y aurait violé la clé étrangère vers `extrait_rail_graph` et fait échouer l'import. Les identifiants obligatoires, lus par `GetUUID`, restent stricts. |
| D-63 | 23/12/2026 | **Une ligne déclarée par Navigator qu'aucun horaire n'emploie reste active**, sans desserte. Elle n'est pas passée en historique. | Tranché par Tristan, sur un constat de la revue de code de F1 : le document de lot annonçait « le statut confronté aux horaires » sans trancher ce cas. D-05 fait des horaires la source de vérité de la liste des lignes, mais une ligne encore déclarée n'est pas supprimée — c'est typiquement une ligne en construction, à laquelle aucun train n'est encore affecté. « Historique » ne désigne que les lignes que Navigator ne déclare plus et que seul le journal des départs cite. Le cas relève du signalement « ligne sans aucun train » de F5 (issue #18). |
| D-64 | 24/12/2026 | **Les projets vivent dans un dossier `metro-planner` à côté de l'exécutable, un fichier `<nom de la sauvegarde>.db` par map.** Le drapeau `-dir` le déplace. Le bandeau liste les projets du dossier, et le dernier modifié est rouvert au démarrage. | Tranché par Tristan au démarrage de F7. Le nom du dossier de sauvegarde est ce que le joueur reconnaît, et c'est déjà `meta.save_name`. Importer une sauvegarde ouvre ou crée son projet. Un projet créé pour un import qui échoue est effacé, pour ne pas rester vide dans le menu. Sous `go run`, l'exécutable est dans un dossier temporaire : passer `-dir`. |
| D-65 | 24/12/2026 | **Une sauvegarde se désigne par son chemin, avec la liste des sauvegardes trouvées dans le dossier `saves` de Minecraft.** Avant l'import, une vérification montre les mods détectés. Un dossier sans `level.dat` est refusé avec un message. | Tranché par Tristan au démarrage de F7. Le dossier par défaut est celui du lanceur officiel : `%APPDATA%\.minecraft\saves` sous Windows, `~/.minecraft/saves` ailleurs. Le drapeau `-saves` couvre les lanceurs tiers. Seuls les mods dont l'outil dépend sont détaillés ; la trentaine d'autres est repliée. |
| D-66 | 25/12/2026, **validée le 29/12/2026** | **F7 est livrée en trois PR** : F7a (accueil, import, rapport), F7b (YAML), F7c (conflits). | F7a suffit à rendre l'outil utilisable et à jouer les recettes manuelles. F7b n'ajoute que des écrans au moteur d'échange du lot 1, alors que F7c écrit la logique de résolution, qui n'existe pas encore. Les séparer garde chaque revue homogène et permet de fusionner sans attendre F7c. Découpage appliqué dès F7a sans accord explicite, puis **validé par Tristan le 29/12/2026**, sur le détail du contenu des trois PR. |
| D-67 | 25/12/2026 | **L'interface reçoit l'import de la commande, par l'interface `ui.Saves`.** `ui` n'importe pas `sync`. | `TestUIDoesNotReadSaves` est transitif : `sync` importe `reader`, donc l'importer depuis `ui` violerait la règle d'architecture. La commande relie les deux. La règle reste vérifiable, et l'interface se teste avec une fausse lecture. |
| D-68 | 25/12/2026, **caduque le 29/12/2026** | ~~**Le serveur refuse une requête dont l'hôte n'est pas `127.0.0.1` ou `localhost`, ou dont l'`Origin` est étrangère.**~~ **Caduque** : E-18 supprime le serveur réseau, et il n'y a donc plus rien à protéger. Le contrôle a été retiré du code. | Justification d'origine, pour mémoire : `choix-interface.md` prévoyait un jeton, et le `CLAUDE.md` exclut tout dispositif de sécurité dédié. Une page ouverte dans le même navigateur pouvait déclencher un import, directement ou par un nom de domaine pointé sur 127.0.0.1, et deux comparaisons fermaient ces deux voies. Tristan a préféré supprimer la cause : passer par le navigateur s'écartait du principe d'une application. |
| D-71 | 29/12/2026 | **La fenêtre vit dans le paquet `window`. Sous Windows, c'est Wails, compilé avec les étiquettes `desktop,production`. Sous Linux, c'est un liant `purego` vers GTK 3 et WebKit2GTK 4.1.** `ui` devient un simple `http.Handler` (`ui.Interface`), que la fenêtre appelle en mémoire. | Application d'E-18, voie B. **Linux** : les requêtes de la page passent par le schéma `app://`. Le handler tourne hors du fil GTK, pour qu'un import ne gèle pas la fenêtre, et la réponse revient par `g_idle_add`. Sans WebKit, l'outil s'arrête avec la commande d'installation ; sans affichage, avec un message. **Windows** : un exécutable compilé sans les étiquettes le dit au lieu d'échouer dans Wails. Il est construit sans console (`-H windowsgui`), et une erreur fatale s'affiche donc dans une boîte de dialogue. **Preuve d'exécution** (I-03 du lot 0) : `-selftest` ouvre la fenêtre et ne réussit que si la page a appelé l'API. Le test `TestWindowRoundTrip` vérifie un POST lent avec corps. La CI joue les deux sous Linux, sous écran virtuel ; sous Windows, ils sont joués à la main. |
| D-72 | 29/12/2026 | *Mécanisme remplacé par D-74 ②.* **`store.Open` refuse un fichier projet qu'il ne sait pas lire** : un autre `schema_version`, ou, pour un projet jamais importé, une table absente. Un fichier qui n'est pas un projet est refusé aussi. | Trouvé par la revue de code de F7a. Avec le dossier de projets et la réouverture au démarrage, un fichier antérieur à D-56 s'ouvrait sans erreur, puis chaque import échouait sur `no such table: extrait_train_line`. Le refus, au contraire, dit qu'il faut recréer le fichier, la migration n'existant pas (M-07). `meta.schema_version` n'étant écrit qu'au premier import, un projet vide se juge à ses tables. |
| D-73 | 29/12/2026 | **Trois défauts de F7a corrigés à la revue de code.** ① Une panique dans un gestionnaire fermait l'application : ni Wails ni le pont Linux ne la rattrapent, là où `net/http` le faisait. `ui.Interface` la convertit désormais en erreur 500, et le pont Linux répond 400 à une adresse illisible au lieu de paniquer. ② Sur un WebKitGTK antérieur à 2.40 ou une GLib antérieure à 2.68, l'outil paniquait au chargement d'une fonction absente, au lieu de s'arrêter avec un message. Chaque symbole est désormais cherché avant d'être lié (`ErrWebKitTooOld`). ③ Une simple lecture en cours faisait refuser un import ou un changement de projet par un faux « import déjà en cours ». Le refus repose désormais sur un indicateur d'import distinct du verrou. | Chaque correction a son test, et chacun a été vérifié en échec sans la correction, sauf ②, que le test atteint par un symbole inventé. Le pont Linux sert les requêtes en parallèle, ce qui rendait ③ facile à provoquer. |
| D-74 | 29/12/2026 | **Trois points de la simplification de F7a, tranchés par Tristan.** ① **La vérification avant import ne relève que les mods déclarés dans `level.dat`** (`mods.Declared`). Elle les affiche « déclarés », leurs données étant recherchées à l'import ; les états complets et leurs preuves restent à l'accueil. ② **La version du schéma s'écrit dans l'en-tête du fichier (`PRAGMA user_version`) dès sa création, et `store.Open` ne compare plus que cet entier.** Un fichier à 0 est refusé comme trop ancien, ou comme n'étant pas un projet s'il n'a pas de table `meta`. `meta.schema_version` reste écrit, à titre d'information. ③ **Le rapport et les conflits nomment une ligne retirée par son nom saisi**, que `saisi_line` garde après le retrait, et à défaut par le nom brut du rapport. ④ Non retenu : `/api/state` attend la fin d'un import, avec lequel il partage le verrou. | ① La vérification décodait `create_tracks.dat` (269 Mio sur la map principale), que l'import décodait de nouveau, et deux vérifications pouvaient tourner ensemble. On perd, avant l'import, le fait de savoir si un mod déclaré porte des données. ② La vérification par noms de tables de D-72 ne voyait pas un changement de colonnes, et l'entier est le point d'accroche des migrations (M-07). Les fichiers déjà créés sont des fichiers de test, régénérables par réimport. ③ Défaut latent : une ligne ajoutée ou modifiée prenait déjà le nom saisi, par `vue_line`. ④ La page ne l'appelle jamais pendant un import : la boîte d'import est modale, et un changement de projet est refusé tout de suite. À revoir si une vue de F7b ou F7c doit lire l'état pendant un import. La même simplification a déplacé le rattrapage des paniques (D-73 ①) de `ui.Interface` vers `window.Run`, où il couvre tout gestionnaire. |
| D-75 | 29/12/2026 | **L'échange YAML de F7b, tranché par Tristan au démarrage de F7b.** ① Le fichier vit à côté du projet, `metro-planner/<projet>.yaml`. L'export l'écrase, le réimport lit ce même fichier. ② Le réimport se fait en deux temps, comme l'import d'une sauvegarde : l'outil vérifie le fichier et liste ses anomalies, puis, s'il n'y a pas d'erreur, compare ce que contient le projet à ce que contient le fichier. Un bouton applique. ③ Export et réimport vivent dans une carte « Données saisies » de l'accueil, avec le chemin du fichier et les dix derniers échanges du journal (`sync_export`). | Un seul fichier par projet, à un endroit connu, suffit au joueur qui l'édite à la main. Le réimport remplaçant toutes les données saisies, il doit montrer ce qu'il fera avant de le faire. |
| D-76 | 29/12/2026 | **Cinq garde-fous de l'échange.** ① **Chaque anomalie porte sa ligne et sa colonne**, celles d'une erreur de lecture comme celles d'une erreur de validation (`exchange.Check`). Une anomalie sur un champ absent prend la position du plus proche parent présent, et le journal garde la position avec le chemin. ② **Le réimport refuse un fichier modifié depuis sa vérification**, reconnu par son empreinte SHA-256. ③ **Un fichier modifié depuis le dernier échange réussi est signalé**, et l'exporter demande confirmation, pour ne pas écraser des corrections non réimportées : c'est l'export qui refuse (412) tant que le joueur n'a pas confirmé, la carte affichée pouvant dater d'avant la retouche (revue de code de la PR #35). ④ **L'export écrit dans un fichier temporaire, puis le renomme** : un disque plein ne laisse pas un fichier tronqué. ⑤ **La marque d'ordre des octets en tête du fichier est ignorée**, celle qu'ajoutent des éditeurs Windows (revue de code de la PR #35). | ① R-28 attend la ligne et la colonne, alors que la validation du lot 1 ne donnait qu'un chemin (`reseaux[1].couleur`). ② Sans cela, le joueur appliquerait un fichier qu'il n'a pas vu vérifier. ③ La comparaison se fait à la seconde, celle du journal. ④ Le fichier d'échange peut être le seul exemplaire de corrections faites à la main. |
| D-77 | 30/12/2026 | **Résolution des conflits de F7c, tranchée par Tristan avant son démarrage.** ① **Rattacher sur une cible déjà annotée** : les appartenances aux groupes et aux réseaux se cumulent ; pour un champ à valeur unique (type forcé, nom ou couleur de ligne, rôle d'un wagon), la cible garde sa saisie et seuls ses champs vides sont remplis. La confirmation montre ce qui sera abandonné. ② **Seul un conflit en attente empêche d'en lever un nouveau** sur la même entité et pour la même raison ; une fois tranché, une nouvelle disparition lève un nouveau conflit. **D-46 du lot 1 est révisée en ce sens.** ③ **Les cibles proposées** sont toutes les entités du même type présentes dans la sauvegarde, avec en tête celles du même nom ou apparues au même import. ④ **Les rôles de wagons rattachés à une rame d'une autre longueur** sont reportés position par position dans la limite de la rame cible ; les autres sont abandonnés, et la confirmation l'indique. | ① Ne jamais effacer en silence ce que le joueur a saisi sur la cible. ② Avec D-46 telle quelle, une saisie gardée dont l'entité revient puis redisparaît n'était plus jamais signalée. Une entité gardée qui reste absente ne relève pas de nouveau conflit : l'import suivant ne la voit pas disparaître (D-45). ③ Une gare reconstruite change d'UUID, et peut changer de nom. ④ Create réassemble une rame rallongée sous un nouvel UUID : refuser forcerait à tout ressaisir. |
| D-82 | 30/12/2026 | **Les rôles « fourgon à bagages » et « fret » de F3 sont éprouvés sur des wagons construits dans les tests**, et non sur la map. Tranché par Tristan (P-14). | La map ne compte qu'un coffre et un tonneau sur 207 wagons : aucun cas réel. Un cas construit ne fait pas attendre F3. |
| D-83 | 30/12/2026 | **F5 : la vitesse maximale se saisit par train, et F5 calcule sans afficher.** ① Une vitesse par train, dans une table de saisie, exportée dans le fichier d'échange ; un défaut par composition pourra s'y ajouter en F4. ② F5 livre en base les temps mesurés, l'estimation de repli et les incohérences ; les horaires par ligne et par gare s'affichent en F6, avec les autres vues, et R-50 passe à F6. Tranché par Tristan. | ① Par composition, F5 attendrait F4, qui attend F3 ; E-14 laissait le choix entre les deux. ② F6 porte déjà les vues des lignes et des trains : y mettre les horaires garde un seul lot d'écrans. |
| D-84 | 30/12/2026 | **Les places d'un wagon se comptent sur ses blocs-sièges : sièges Create et banquettes Create: Interiors**, et non sur la liste `Seats` de la contraption. Tranché par Tristan (P-12). Les commandes de conduite se lisent sur `FrontControls` / `BackControls` (P-13), comme le propose l'issue #16. | Les deux décomptes coïncident sur `Elderland` (98) ; sur `Midway`, les blocs donnent 3 319 places contre 3 217 dans `Seats`. Tristan retient ce que le joueur a posé dans ses rames, banquettes Interiors comprises (CLAUDE.md). Pour P-13, un conducteur présent n'est pas un poste de conduite : 35 wagons ont un conducteur, 40 et 38 des commandes. |
| D-85 | 30/12/2026 | **Ce qui compte pour une place et pour un emplacement de stockage.** ① **Place** : un bloc de l'étiquette `create:seats` telle que la définissent Create 6.0.10 (les 16 `create:*_seat`) et Create: Interiors 0.6.1, qui y ajoute ses fauteuils `*_chair`, ses banquettes `*_floor_chair` et `kelp_seat`. Les coussins `*_cushion` et les blocs Copycats+ ne comptent pas. Une banquette Interiors est comptée sans consulter la détection du mod : elle ne peut figurer dans une contraption que si le mod est chargé. ② **Stockage** : les conteneurs que Create 6 monte sur une contraption (étiquettes `chest_mounted_storage` et `simple_mounted_storage`, plus le coffre-fort) : coffre, coffre piégé, tonneau et boîtes de Shulker à 27 emplacements par bloc, coffre-fort de Create (`create:item_vault`) à 20 par bloc. Un coffre double compte ses deux blocs. Boîtes à outils, présentoirs, distributeurs et réservoirs de fluide ne comptent pas. **À valider par Tristan**, pour la liste des conteneurs et la valeur du coffre-fort. | ① Vérifié dans les fichiers d'étiquettes des deux mods installés, et non deviné sur les noms : sur l'extrait figé, seules les banquettes `*_floor_chair` apparaissent, mais un fauteuil Interiors posé plus tard doit compter aussi. ② Le choix le plus prudent : ne compter que ce qui emporte un chargement, sans inventer de capacité pour un bloc dont le rôle à bord est autre. Aucun coffre-fort sur les deux maps ; sa valeur vient de la documentation de Create, non d'une mesure. |
| D-86 | 30/12/2026 | **Commandes et conduite automatique se lisent sur la contraption** (`Entity/Contraption`), en application de D-84 : `has_controls` sur `FrontControls` / `BackControls`, `auto_driven` sur `FrontBlazeConductor` / `BackBlazeConductor`. **D-21 du lot 1 est rectifiée** : les drapeaux `Blaze` existent bien, mais dans la contraption et non dans `Carriages[]`, où le lot 1 les avait cherchés. Les attendus de deux tests du lot 1 changent en conséquence : `TestControlsAreReadFromBothEnds` passe de 68 à **72 wagons** aux commandes sur Midway, et `TestAutoDrivenComesFromConductorFlags` devient `TestAutoDrivenComesFromBlazeConductors`, toujours à 35 trains. Au passage, `vue_carriage`, qui nommait encore la colonne `length` renommée `wheelbase` au lot 1 et ne se lisait plus, est corrigée ; elle reçoit la capacité comptée, et une vue `vue_train_capacity` s'y ajoute (D-87). **`store.SchemaVersion` passe à 3.** | Mesuré sur l'extrait figé (`exploration-maps.md` §11.13) : les drapeaux `FrontConductor` / `BackConductor` de `Carriages[]` coïncident wagon par wagon avec les drapeaux `Blaze` de la contraption sur les deux maps. Le lot 1 lisait donc la présence d'un blaze burner conducteur et l'appelait « commandes » : le nombre de trains automatiques ne bouge pas, celui des wagons à commandes si. SQLite crée sans erreur une vue qui nomme une colonne absente et n'échoue qu'à la lecture : un test lit désormais chaque vue. Un fichier projet antérieur est refusé et se recrée par réimport (D-74 ②). |
| D-87 | 30/12/2026 | **Déduction des rôles et capacité comptée.** ① **Le siège du conducteur** : sur un wagon à commandes, une place revient au conducteur, sauf si le train est conduit par un blaze burner (drapeau du train, et non du seul wagon). Un wagon à commandes dont l'unique siège est celui du conducteur n'a donc aucune place passager : c'est une **locomotive**. ② **Un wagon sans commande, sans place ni stockage reste sans rôle** : « technique » ne se pose qu'à la main, et aucun autre rôle ne lui convient. ③ **La déduction ne voit que la sauvegarde** : le choix fourgon ou fret regarde si le train a des places passagers selon les relevés, sans tenir compte des rôles corrigés à la main. ④ **La capacité comptée suit le rôle effectif**, dans `vue_carriage` (précisée le 30/12/2026, simplification de F3) : les places voyageurs, siège du conducteur retiré selon ①, sont calculées une seule fois à l'import, par `analysis.DeduceRoles`, et écrites dans `extrait_carriage.passenger_seats` ; la vue ne fait que choisir la colonne selon le rôle effectif : `passenger_seats` pour les voyageurs et les voitures pilotes, stockage compté en bagages pour les voyageurs et les fourgons, en fret pour le fret, rien pour la locomotive et le technique — le stockage d'une locomotive ou d'une voiture pilote n'est pas compté, la table du plan n'en disant rien. ⑤ **Un train est mixte** s'il a au moins un wagon de voyageurs ou une voiture pilote et au moins un wagon de fret, rôles effectifs (`vue_train_capacity.is_mixed`). **À valider par Tristan** : ①, ② et le stockage non compté de ④. | ① Sans cette lecture, le train « Maintenance » de Midway, un engin conduit à la main d'un seul siège avec un coffre et un tonneau, sortait en voiture pilote de zéro place. ② « Voyageurs » ou « fret » par défaut fausserait la capacité : c'est R-43. Un seul wagon est concerné, sur Elderland. ③ La déduction est une analyse pure, faite à l'import ; un rôle corrigé ne change donc la déduction des autres wagons qu'au calcul de la capacité. ④ Choisir dans la vue permet à une correction de rôle de changer la capacité sans réimport ; calculer les places en Go seulement évite d'écrire la règle du conducteur deux fois, en Go et en SQL. Conséquence : un wagon à commandes corrigé à la main en « voyageurs » perd lui aussi le siège du conducteur (`TestAManualPassengerWithControlsKeepsTheDriverSeat`), là où la première version de la vue lui comptait tous ses sièges. |
| D-69 | 25/12/2026 | **Le rapport de changements garde le nom d'une entité ajoutée ou retirée**, dans `new_value` ou `old_value` de `sync_change`. | Une gare retirée n'est plus en base : sans cette copie, le rapport et ses conflits ne la désigneraient que par son UUID. Le schéma ne change pas, ces colonnes étant nulles pour ces lignes. |
| D-70 | 25/12/2026 | **L'import affiche une attente simple, sans la barre de progression par étape de la maquette 07.** | L'import se joue en une requête et ne lit pas encore `region/` : il dure moins d'une seconde sur l'extrait figé de `Midway`. Une progression par étape demanderait un import découpé et suivi par l'interface, sans rien à montrer pour l'instant. Elle reviendra avec la lecture des blocs (lot 4). |

---

## 3. Écarts avec le plan initial

> Tout écart doit être validé par Tristan avant d'être appliqué.

| # | Écart | Statut |
| --- | --- | --- |
| E-13 | **Une septième fonctionnalité, le point d'entrée (F7), absente du plan et des issues.** Le lot 1 a laissé l'import et l'export injouables hors des tests (P-05), et a exclu l'écran des conflits « au profit du lot 2 », que le plan ne cite pas. Sans F7, quatre recettes reportées restent injouables et F6 n'a rien à afficher. | ✅ **Validé** le 23/12/2026 |
| E-14 | **La vitesse maximale d'un train n'existe pas dans la sauvegarde**, alors que le plan la liste parmi les données lues et en fait la base de l'estimation de repli (D-21 du lot 1). `Speed`, `TargetSpeed` et `Throttle` sont des instantanés. **Proposition** : ne pas inventer de valeur. La vitesse est **saisie** par train ou par composition, l'estimation s'affiche « non estimable » tant qu'elle manque, et la mesure de Navigator reste prioritaire. Alternative : une vitesse par défaut documentée, au risque qu'elle passe pour une mesure. | ✅ **Validé** le 24/12/2026 : vitesse saisie, « non estimable » sans elle |
| E-15 | **L'export JSON du modèle, annoncé au livrable du lot 1, perd sa raison d'être** (P-06) : il devait vérifier l'extraction en l'absence d'interface. **Proposition** : ne pas l'écrire et retirer la mention du plan, l'écran d'accueil de F7 et les vues de F6 remplissant ce rôle. Alternative : un export de diagnostic derrière un drapeau de ligne de commande. | ✅ **Validé** le 24/12/2026 : export abandonné, mention retirée du plan |
| E-16 | **Un train peut desservir plusieurs lignes**, une par section de son horaire : nouvelle table `extrait_train_line`, absente du schéma du lot 0. Mesuré au démarrage de F1 : 2 horaires de Midway portent deux lignes chacun. | ✅ **Validé** le 23/12/2026 — appliqué (D-56) |
| E-17 | **Les quais des groupes de gares Navigator ne sont jamais rattachés.** Le lot 1 lit les 27 groupes de `Midway`, mais `extrait_station_group_member.station_uuid` reste nul pour tous : Navigator ne stocke que le nom du quai, et le rattachement par nom annoncé dans `reader/navigator` n'est écrit nulle part. Sans lui, impossible de passer du quai à la gare : la carte montre un point par quai (7 pour Kalington), et L-07 (destination désignant un groupe) n'a pas de point d'appui. Relevé le 24/12/2026 en revoyant la maquette. **Second obstacle, dans le schéma** : un nom peut désigner plusieurs quais (« Kalington - platform D » et « … E » existent chacun en deux blocs voisins), mais la clé `(group_uuid, station_name)` n'admet qu'une ligne par nom. **Proposition** : rattacher par nom exact, à l'import, **tous** les quais qui portent le nom d'un membre, ce qui fait passer la clé à `(group_uuid, station_name, station_uuid)` ; un membre sans quai garde `station_uuid` nul et sera signalé par F5. À traiter dans F1, qui porte L-07, ou en correctif séparé avant F6. **Hors écart, pour mémoire** : 25 quais de `Midway` ne sont ni desservis ni groupés (dont 13 « Hangar A1 » à « A4 »). La maquette les montre à part, en mode technique, sous le constat « non desservi » ; aucune notion de dépôt n'est déduite du nom. | ✅ **Validé** le 24/12/2026 : règle proposée retenue telle quelle, traitée en correctif séparé (F8), après la fusion de F1 |
| E-18 | **L'interface passe dans une fenêtre d'application, sans navigateur ni serveur réseau.** Elle rouvre D-02 du lot 0, qui servait les écrans au navigateur du système depuis un serveur HTTP local. Soulevé le 29/12/2026 par Tristan à la revue de F7a (PR #33) : passer par le navigateur s'écarte du principe d'une application, et le serveur local appelle une protection (D-68) qu'une fenêtre rendrait sans objet. **Ce qui est conservé** : la page HTML, le JS et le CSS, l'API JSON et ses routes. Une webview les affiche dans la fenêtre, et un `http.Handler` Go les sert en interne, sans port ouvert. **Ce qui change** : le démarrage de la commande, l'ouverture du navigateur et l'écoute réseau de `ui`. **Deux voies, départagées par un prototype** compilé **et lancé** sous Windows et sous Linux : (A) Wails, qui demande cgo sous Linux, donc la levée de la règle « pas de cgo » du CLAUDE.md, avec GTK et WebKit2GTK chez l'utilisateur ; (B) une webview sans cgo, avec WebView2 sous Windows et WebKit chargé à l'exécution sous Linux, qui garde la règle si elle tient. La PR #33 attend la décision.<br><br>**Prototype du 29/12/2026** (branche `spike/2-fenetre`, jetable). La page de F7a est servie par son `http.Handler`, sans port ouvert. Chaque binaire s'auto-teste : la page doit, depuis la fenêtre, importer `Midway` par `POST /api/import` et relire le rapport (163 changements), sinon le binaire sort en erreur. Linux est testé dans un conteneur Debian 13 sous écran virtuel. **Résultats** : ① Windows, Wails : **compilé sans cgo** (comme au lot 0) et lancé, auto-test réussi, 24 Mo contre 17,5 Mo pour la version navigateur. ② Linux, voie A (Wails, cgo, WebKit2GTK 4.1) : auto-test réussi, 20 Mo ; la compilation demande un Linux avec compilateur C et paquets de développement GTK et WebKit, sans compilation croisée possible. ③ Linux, voie B (`purego`, sans cgo) : auto-test réussi, 15 Mo, **compilé depuis Windows** avec `CGO_ENABLED=0` ; aucun `runtime/cgo` n'est lié, `purego` embarquant son propre remplaçant. Le liant GTK et WebKit tient en environ 150 lignes à maintenir nous-mêmes. ④ Sur un Linux **sans** WebKit, les deux échouent au lancement. A produit une erreur du chargeur système (`libglib-2.0.so.0: cannot open shared object file`). B rend la main avec un message à nous, et pourrait **se replier sur le mode navigateur actuel**. Sous les deux voies, l'utilisateur Linux a besoin de GTK 3 et de WebKit2GTK 4.1. **Proposition** : voie B, avec Wails sous Windows (Go pur) et le liant `purego` sous Linux, par étiquettes de compilation. Elle garde la règle « pas de cgo » et la compilation croisée depuis une seule machine. Le repli sur le navigateur, quand WebKit manque, reste à décider. | ✅ **Validé** le 29/12/2026 : voie B. Si WebKit manque, l'outil refuse de démarrer et donne la commande d'installation, sans repli sur le navigateur. Paquets et mise à jour sont renvoyés à P-15. D-68 devient sans objet. |

---

## 4. Jeu de recette

Les issues ont été rédigées le 15/12, avant le lot 1, et numérotent leurs cas de R-19 à
R-42. Le lot 1 a depuis pris R-19 à R-28, et le lot 3 R-29 à R-32 : **les cas du lot 2
sont renumérotés à partir de R-33**. Le numéro de l'issue est donné pour qu'on s'y
retrouve.

Les cas chiffrés s'exécutent d'abord sur l'extrait figé `testdata/`, qui fait foi
plutôt que les relevés du lot 0, puis sur `Midway`.

### 4.1 Recette du lot 2

| # | Issue | Cas de test | Attendu | F | État |
| --- | --- | --- | --- | --- | --- |
| R-09 | R-09 | Lignes actives relevées sur `Midway` | 10 UUID conformes au relevé figé | F1 | ✅ 24/12 — tests : `TestMidwayLinesAndStatus` |
| R-10 | R-10 | Déduction d'une ligne sur `Elderland`, sans Navigator | Origine « horaires Create », 2 arrêts et 1 point de passage | F1 | ✅ 24/12 — tests : `TestElderlandLineIsDeducedFromItsSchedule` |
| R-11 | R-11 | Point de passage d'`Elderland` | `railways:waypoint_destination` lu comme point de passage sur le couple (ligne, station) | F1 | ✅ 24/12 — tests : `TestElderlandScheduleHasItsWaypoint`, `TestElderlandLineIsDeducedFromItsSchedule` |
| R-33 | — | Trains non rattachés | 2 sur `Elderland`, 8 sur `Midway` : les trains sans horaire. Le troisième train d'`Elderland` est rattaché à sa ligne déduite. Le signalement au niveau info est affiché en F6 | F1 | ✅ 24/12 — tests : `TestUnattachedTrainsAndCategories` (décompte ; l’affichage au niveau info est recetté en F6, R-56) |
| R-34 | R-19 | `TrainLines` sur `Midway` | 10 lignes nommées et colorées, UUID identiques à ceux de `travel_section` | F1 | ✅ 24/12 — tests : `TestMidwayLinesAndStatus` |
| R-35 | R-20 | Conversion des couleurs | `-65536` donne `#FF0000` | F1 | ✅ 24/12 — test : `TestHexColor` |
| R-36 | R-21 | `TrainLines` sur `Elderland` | 0 ligne sans erreur ; la ligne déduite garde l'origine « horaires Create » | F1 | ✅ 24/12 — tests : `TestElderlandLineIsDeducedFromItsSchedule` |
| R-37 | R-22 | Statut des lignes de `Midway` | 10 actives, 2 historiques (`107d1a27`, `8c7e99e8`) | F1 | ✅ 24/12 — tests : `TestMidwayLinesAndStatus` |
| R-38 | R-23 | Catégories | Les 2 catégories rattachées aux lignes par `travel_section` | F1 | ✅ 24/12 — tests : `TestUnattachedTrainsAndCategories` : DeltaSub sur 8 lignes, UTN sur 2 |
| R-39 | R-24 | Places sur `Elderland` | 98 places, sièges Create seuls | F3 | ⬜ — tests : `TestElderlandSeatsAreCreateSeatsOnly`, `TestCarriageCountsAreWritten` |
| R-40 | R-25 | Places sur `Midway` | Total conforme au relevé figé, banquettes Interiors comprises, écart entre sources tranché (P-12) | F3 | ⬜ — tests : `TestMidwaySeatsCountCreateAndInteriorsBlocks` (3 319 : 1 619 sièges Create, 1 700 banquettes Interiors), `TestCarriageCountsAreWritten` |
| R-41 | R-26 | Rôles sur `Midway` | Chaque wagon a un rôle ; commandes sans place → locomotive, commandes et places → voiture pilote | F3 | ⬜ — tests : `TestMidwayRoles` (71 voitures pilotes, 1 locomotive, 135 voitures de voyageurs), `TestDeduceRoles`, `TestControlsAreReadFromBothEnds` |
| R-42 | R-27 | Rôle forcé puis réimport | Le rôle forcé survit | F3 | ⬜ — tests : `TestAManualRoleSurvivesAReimport`, `TestAManualPassengerWithControlsKeepsTheDriverSeat` |
| R-43 | R-28 | Train sans place | Aucune capacité, aucun faux rôle « voyageurs » | F3 | ⬜ — tests : `TestATrainWithoutSeats`, `TestDeduceRoles` ; fourgon et fret sur wagons construits (D-82) : `TestDeduceRoles`, `TestDeduceRolesPerTrain` |
| R-44 | R-29 | Compositions sur `Midway` | Nombre et plus gros groupe conformes au relevé figé (ordre de grandeur : 10 et 26) | F4 | ⬜ |
| R-45 | R-30 | Compositions sur `Elderland` | 3 trains, 3 compositions, aucun faux regroupement | F4 | ⬜ |
| R-12 ter | R-12 ter | Réimport avec réattribution de l'identifiant d'une composition | Nom et livrées retrouvés par signature | F4 | ⬜ — rattachement à trancher (P-11) |
| R-46 | R-31 | Deux livrées sur une composition | Les deux coexistent | F4 | ⬜ |
| R-47 | R-32 | Temps mesurés sur `Midway` | 30 trains, 376 arrêts | F5 | 🟡 couvert par le lot 1 (R-24 du lot 1) |
| R-48 | R-33 | −1 sur `Elderland` | Reconnu « non mesuré », déclenche l'estimation, jamais une durée négative | F5 | ⬜ |
| R-49 | R-34 | Jointure desserte / temps mesurés | Clés non contiguës rattachées par `schedule_index` | F5 | ⬜ |
| R-50 | R-35 | Horaire d'une ligne et d'une gare | Les deux vues concordent | F6 (D-83) | ⬜ |
| R-51 | R-36 | Gare introuvable | Arrêt conservé avec sa destination brute, incohérence signalée | F5 | ⬜ |
| R-52 | R-37 | Affichage des 10 lignes de `Midway` | Nom, couleur, origine, statut, desserte, trains | F6 | ⬜ |
| R-53 | R-38 | Ligne déduite d'`Elderland` | Origine « horaires Create », nom à saisir | F6 | ⬜ |
| R-54 | R-39 | Saisie d'un nom et d'une couleur, puis réimport | La saisie survit, rattachée à l'UUID | F6 | ⬜ |
| R-55 | R-40 | Trafic potentiel d'une ligne de `Midway` | Cohérent avec capacité et durée du tour, mesuré ou estimé indiqué | F6 | ⬜ |
| R-56 | R-41 | Les 8 trains non rattachés de `Midway` | Listés au niveau info, non masqués | F6 | ⬜ |
| R-57 | R-42 | Horaire par gare | Tous les passages d'une gare multi-lignes | F6 | ⬜ |
| R-12 bis | — | Réimport après saisie, **rejoué à la main** | Saisie intacte, donnée orpheline convertie en conflit | F7 | ⬜ |
| R-12 quater | — | Export YAML puis réimport inchangé, **à la main** | Aucun changement, opération tracée | F7 | ✅ 30/12 — recette manuelle (PR #35) ; tests : `TestExportThenReimportUnchanged`, `TestImportThroughTheInterface` |
| R-12 quinquies | — | Réimport d'un YAML erroné, **à la main** | Rejet avec l'emplacement de l'erreur | F7 | ✅ 30/12 — recette manuelle (PR #35) ; test : `TestABrokenFileIsRefusedAndPlaced` |
| R-28 | — | Aller-retour YAML sur `Midway` après casse volontaire | Ligne et colonne des erreurs ; fichier corrigé revenu à l'identique | F7 | ✅ 30/12 — recette manuelle (PR #35) ; tests : `TestCheckPlacesEachIssue`, `TestCheckPlacesAnUnknownField`, `TestABrokenFileIsRefusedAndPlaced` |
| R-58 | — | Trancher un conflit `pending` depuis l'interface | Le choix est enregistré, le conflit n'est pas réinscrit à l'import suivant (D-46) | F7 | ⬜ |
| R-62 | — | Premier import de `Elderland` puis de `Midway` depuis l'interface, dossier `saves` désigné par `-saves` | Les deux sauvegardes proposées ; mods déclarés relevés avant l'import ; un projet par map dans le dossier de projets ; rapport « premier import » ; accueil : 113 quais, 12 lignes (10 actives, 2 historiques), 38 trains dont 8 sans ligne pour `Midway` | F7 | ✅ 29/12 — recette manuelle (PR #33) ; tests : `TestImportThroughTheInterface`, `TestImportCreatesTheProjectAndReportsChanges` |
| R-63 | — | Réimport de `Midway` sans changement | Rapport vide, aucune donnée saisie touchée | F7 | ✅ 29/12 — recette manuelle (PR #33) ; test : `TestImportThroughTheInterface` |
| R-64 | — | Chemin sans `level.dat`, puis import qui échoue | Refus avec un message ; aucun projet vide laissé dans le menu | F7 | ✅ 29/12 — recette manuelle (PR #33) ; tests : `TestImportThroughTheInterface`, `TestAFailedFirstImportLeavesNoProject` |
| R-65 | — | Fermer puis relancer l'outil ; changer de projet depuis le bandeau | Le dernier projet est rouvert ; l'accueil suit le projet choisi | F7 | ✅ 29/12 — recette manuelle (PR #33) |
| R-66 | — | Lancer l'exécutable sous Windows, puis sous Linux | L'outil s'ouvre dans sa propre fenêtre, sans navigateur ni port réseau ; un import depuis la fenêtre aboutit (E-18) | F7 | ✅ 29/12 — recette manuelle (PR #33) ; tests : `-selftest`, `TestWindowRoundTrip` (Linux en CI, Windows à la main) |
| R-67 | — | Lancer l'exécutable sur un Linux sans WebKit2GTK 4.1 | Refus de démarrer, avec la commande d'installation | F7 | ✅ 29/12 — recette manuelle (PR #33) ; vérifié aussi dans un conteneur Debian 13 |
| R-59 | — | Groupes de gares de `Midway` | Chaque membre est relié à **tous** les quais de son nom : Kalington compte ses 7 quais, dont les deux blocs de « platform D » et de « platform E » | F8 | ⬜ |
| R-60 | — | Membre de groupe sans quai correspondant | Conservé avec son nom et `station_uuid` nul, sans faire échouer l'import | F8 | ⬜ |
| R-61 | — | Réimport sans Navigator | Les rattachements du dernier import sont conservés (D-47) | F8 | ⬜ |
| R-07 | — | Horodatage des fichiers des deux maps avant et après import complet | **Identique** | toutes | 🟡 vérifié pour F7 le 29/12 (PR #33) ; à rejouer en fin de lot |

R-07, recette de la règle de lecture seule, se rejoue à chaque fin de lot.

### 4.2 Recette de non-régression

Restent exécutés en CI à chaque PR : R-01, R-02, R-07 bis, R-07 ter, R-13, R-14, R-15
du lot 0, et les tests des paquets du lot 1.

---

## 5. Points ouverts

| | Point | À trancher |
| --- | --- | --- |
| P-08 | ~~**Identifiant d'une ligne déduite sur une map sans Navigator.**~~ `travel_section` porte l'UUID d'une ligne Navigator. Sur `Elderland`, aucune instruction ne porte d'UUID : il faut en fabriquer un, **stable d'un import à l'autre** pour que la saisie reste rattachée. Candidats : empreinte de la suite des destinations (casse au moindre ajout d'arrêt) ; UUID du train porteur de l'horaire (casse à la suppression du train). | ✅ **Tranché le 23/12/2026 par Tristan** : empreinte de la desserte (D-55). |
| P-09 | ~~**Plusieurs trains sur une ligne.**~~ 30 horaires pour 10 lignes sur `Midway` : les trains d'une ligne ont-ils le même horaire ? La réponse décide d'où vient la desserte d'une ligne quand ses trains divergent. | ✅ **Mesuré le 23/12/2026** : un seul horaire par ligne, tous trains confondus (D-54). |
| P-10 | ~~**Fusion de F2 dans F1.**~~ Ce qui reste de F2 (catégorie, fusion des sources) tient en peu de code. | ✅ **Tranché le 23/12/2026 par Tristan** : fondue (D-57). |
| P-11 | **R-12 ter : lot 2 ou lot 3 ?** Le lot 0 l'assigne au lot 3, mais il porte sur la signature des compositions produite en F4. Question n° 2 de l'issue #13. | Au démarrage de F4. |
| P-12 | **Source des places sur `Midway`** : la liste `Seats` (3 217) ou les blocs-sièges (3 319), 102 d'écart. Position par défaut de l'issue #16 : `Seats` fait foi. Faut-il signaler l'écart ? Question n° 1 de l'issue #13. | ✅ **Tranché le 30/12/2026 par Tristan** : blocs-sièges, Create et Interiors (D-84). |
| P-13 | **Champ des commandes de conduite.** Le lot 1 lit `has_controls` sur `Carriages[].FrontConductor` / `BackConductor` (35 wagons à 1 sur `Midway`, D-21). L'issue #16 relève `Entity/Contraption/FrontControls` / `BackControls` sur **40 et 38 wagons**, et 78 blocs `create:controls` dans les palettes. Les deux champs ne disent donc pas la même chose : un conducteur présent n'est pas un poste de conduite. Le rôle « locomotive » ou « voiture pilote » se lit sur les commandes. | ✅ **Retenu le 30/12/2026** : `FrontControls` / `BackControls` (D-84). |
| P-14 | **Fourgon à bagages et fret sans cas réel** : un coffre et un tonneau sur 207 wagons. Recette sur un cas construit ou après enrichissement de la map de test. Question n° 3 de l'issue #13. | ✅ **Tranché le 30/12/2026 par Tristan** : cas construit en test (D-82). |
| P-15 | **Livraison en paquets et mise à jour de l'application.** Un paquet `.deb` ou `.rpm` déclarerait WebKit2GTK en dépendance, que le gestionnaire installerait avec l'outil, là où l'exécutable seul ne peut que la réclamer (E-18). Tristan envisage aussi une mise à jour de l'application depuis l'outil. Soulevé le 29/12/2026 lors du choix d'E-18. | Lot ultérieur, à placer au plan. |
| P-16 | **Revoir la liste des mods** affichée à l'accueil et avant l'import. Soulevé par Tristan le 30/12/2026, après la recette de F7b. | Avant la livraison du lot. |
