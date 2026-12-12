# Metro planner : plan du projet

Dec 12, 2026 · @Tristan

## Résumé

Metro planner est un exécutable en Go qui lit une map Minecraft utilisant Create pour gérer les lignes et horaires, les réseaux, la carte du réseau et les flux de trains. Le travail est découpé en un lot de préparation suivi de 7 lots, dans l'ordre de priorité : lignes et horaires d'abord, puis carte, puis flux.

**Contraintes**

- **Lecture seule** : l'outil ne modifie jamais la map. Tout ce qu'il produit (tableaux, recommandations) est appliqué à la main par le joueur.
- **Versions** : Minecraft 1.21.1, NeoForge 21.1.264, Create 6.0.10.
- **Mods pris en compte** : Create Railways Navigator (lignes, groupes de gares, alias), Steam 'n' Rails (écartements, types de voies, points de passage, sémaphores), Electro Energetics (électrification par caténaire ou 3e rail), Numismatics (tarification et billets), Interiors (banquettes), Copycats+ (décoratif). Create Aeronautics est ignoré pour l'instant.
- **Map solo** : les flux sont ceux des trains, pas des passagers.
- **Interface** : organisée en onglets, avec un interrupteur vers le mode technique.
- **Données de test** : une map à 1 ligne, puis une map à 5 lignes.

**Ordre des lots**

0. Préparation : architecture, interface, modèle de données
1. Fondations : lecture des données et fichier projet
2. Lignes, horaires et trains
3. Réseaux et règles
4. Mode technique et infrastructure
5. Carte du réseau
6. Flux et optimiseur de ligne
7. Tarification

## Méthode de travail

Le développement se fait sur le poste de Tristan, dans un dépôt GitHub organisé en lots et en fonctionnalités.

- **Suivi** : un projet GitHub, une issue par lot et une sous-issue par fonctionnalité.
- **Branches** : une branche par lot (par exemple `lot/1-fondations`) et une branche par fonctionnalité, créée depuis la branche du lot (par exemple `feat/1-lecture-nbt`).
- **Fonctionnalité vers lot** : la CI lance les tests et le lint, et la PR contient une case à cocher pour la recette manuelle quand il y en a une. Revue de code et simplification avant fusion.
- **Lot vers main** : la CI lance tous les tests et produit le build de l'exécutable.
- **Découpage** : un lot est développé fonctionnalité par fonctionnalité, l'essentiel d'abord. Les fonctionnalités secondaires peuvent être reportées, en tant qu'écart à valider.
- **Sécurité** : pas de dispositif dédié.

## Structure des documents de lot

Chaque lot est détaillé dans son propre document, créé au démarrage du lot et relié depuis ce plan. Chaque document suit la même structure :

1. **Spécifications** : périmètre, tâches et choix techniques du lot.
2. **Décisions** : chaque décision prise pendant le lot, avec sa date et sa justification.
3. **Écarts avec le plan initial** : chaque écart est listé et reste à valider par Tristan avant d'être appliqué.
4. **Jeu de recette** : les cas de test qui prouvent que le lot fonctionne, exécutés sur la map de test puis sur la map à 5 lignes.

## Lot 0 : Préparation

Ce lot prépare l'application avant d'écrire le code des fonctionnalités. Il se termine quand l'architecture et les maquettes sont validées.

- **Exploration des maps** : examen des deux sauvegardes pour confirmer quelles données Create, Navigator et les autres mods enregistrent réellement, et sous quelle forme.
- **Choix de l'interface** : application de bureau ou interface web locale intégrée à l'exécutable.
- **Architecture** : découpage de l'application en modules (lecture de la map, modèle de données, stockage, analyses, rendu des cartes, interface) et règles de dépendance entre eux.
- **Modèle de données** : schéma du fichier projet SQLite (données extraites, données saisies, préréglages).
- **Design de l'interface** : maquettes des onglets principaux et du mode technique.
- **Mise en place** : dépôt de code, conventions, outils de build de l'exécutable, tests automatiques sur la map de test.

## Lot 1 : Fondations

Ce lot lit la sauvegarde sans la modifier et construit le fichier projet sur lequel reposent tous les autres lots. Il est validé d'abord sur la map de test (1 ligne), puis sur la map à 5 lignes.

**Lecture des données**

- Données ferroviaires de Create (NBT du dossier `data/`) : réseau de voies, gares, signaux, trains, wagons et horaires.
- Données de Create Railways Navigator : lignes, groupes de gares, alias.
- Blocs du monde (fichiers `region/`) : caténaires et 3e rail, quais, équipements autour des gares, altitude et relief.
- Données spécifiques à Steam 'n' Rails : écartements, types de voies, instructions de point de passage, voies entre dimensions.

**Détection des mods**

À l'import, l'outil identifie les mods utilisés par la map et n'active que les fonctions correspondantes. La méthode fiable (liste enregistrée par NeoForge ou présence de données et de blocs) sera choisie après examen des deux maps.

**Fichier projet**

- Un fichier par map, au format SQLite, intégré à l'exécutable sans dépendance externe.
- Deux familles de données : celles extraites de la map, régénérées à chaque import, et celles saisies par le joueur (réseaux, règles, types de stations, noms de compositions, livrées).
- Les données saisies sont rattachées aux identifiants stables de Create, pas aux noms.
- Structure prévue pour gérer plus tard plusieurs projets et l'export d'un projet.

**Synchronisation**

- On garde uniquement le dernier état, sans historique complet.
- Chaque import produit un rapport de changements : ajouts, modifications, suppressions.
- Un changement qui touche une donnée saisie (gare détruite, renommée, parcours modifié) devient un conflit à résoudre : garder, rattacher ailleurs ou supprimer.

**Livrable** : un import fonctionnel des deux maps, avec export JSON du modèle pour vérification.

## Lot 2 : Lignes, horaires et trains

C'est le lot prioritaire : il donne une vue claire de chaque ligne, de ses horaires et des trains qui la desservent.

**Lignes et horaires**

- Les lignes viennent de Navigator, et chaque train est rattaché à une ligne via Navigator. Un train sans ligne est signalé « non rattaché » (niveau info).
- Chaque ligne distingue ses **arrêts** (avec temps d'arrêt) et ses **points de passage** (traversés sans arrêt, via l'instruction de Steam 'n' Rails).
- Horaires affichés par ligne et par gare.
- Temps de parcours estimés à partir de la longueur des voies et de la vitesse des trains.
- Détection des incohérences : gare introuvable, horaire qui boucle mal, etc.

**Trains**

- Données lues par train : nom, nombre de wagons, longueur, écartement, vitesse maximale, places, capacité de fret, électrique ou non (pantographe ou patin), conduite automatique (blaze burner).
- Rôle de chaque wagon, déduit automatiquement et corrigeable à la main :

| Rôle | Critère | Capacité comptée |
| --- | --- | --- |
| Locomotive | Commandes de conduite, aucune place passager | Aucune |
| Voiture pilote | Commandes de conduite et places passagers | Places, moins le siège conducteur (sauf conduite automatique) |
| Voyageurs | Places, avec ou sans stockage | Places + stockage compté comme bagages |
| Fourgon à bagages | Stockage seul, dans un train qui a des voyageurs | Bagages |
| Fret | Stockage seul, sans voyageurs dans le train | Fret |
| Technique | Marqué à la main | Aucune |

- Un train est « mixte » seulement s'il combine voyageurs et fret.
- Les sièges Create et les banquettes Interiors sont comptés. Les blocs Copycats+ sont ignorés.

**Compositions**

L'outil regroupe automatiquement les trains de même structure (même suite de wagons par rôle, longueur, places et stockage), sans catalogue à remplir. Le joueur leur donne un nom et, si besoin, une ou plusieurs livrées.

**Métrique** : trafic potentiel par ligne = capacité par trajet × nombre de trajets par heure.

## Lot 3 : Réseaux et règles

Ce lot regroupe les lignes en réseaux et vérifie que chaque réseau respecte ses propres règles.

**Réseaux**

- Un réseau est un regroupement défini par le joueur (par exemple Métro, Intercité, Fret). Une suggestion automatique viendra plus tard.
- Une ligne appartient à un seul réseau.
- Une gare peut appartenir à plusieurs réseaux (gare nationale ou intermodale).
- Plusieurs réseaux peuvent partager les mêmes voies (lignes intercités ou internationales).

**Règles**

- Chaque réseau a ses règles, réparties en trois familles : stations, rails, correspondances.
- Exemples de règles possibles : longueur de quai minimale, train plus long que le quai, écartement imposé, type de rail, électrification requise (et système : caténaire ou 3e rail), compatibilité entre train électrique et voie, conduite automatique, temps de correspondance minimal.
- La liste définitive des règles sera établie au démarrage du lot.

**Signalement**

Une règle non respectée n'est jamais bloquante. Elle est signalée selon trois niveaux : info, avertissement, erreur. Les erreurs sont mises en évidence, mais la décision reste au joueur.

## Lot 4 : Mode technique et infrastructure

Le mode technique est un onglet-interrupteur qui change les options disponibles dans toutes les vues et affiche les détails avancés du réseau.

**Types de stations**

Le type est détecté par un préfixe dans le nom de la station. Les préfixes sont réglés dans un préréglage par projet, et chaque station peut être forcée à la main.

| Type | Préfixe par défaut | Visible hors mode technique |
| --- | --- | --- |
| Commerciale | aucun | Oui |
| Retournement (après un terminus) | \[R\] | Non, mais comptée dans les temps de parcours |
| Point de passage (jamais un arrêt) | \[P\] | Non |
| Technique (garage, atelier) | \[T\] | Non |

Une station peut être un arrêt pour une ligne et un point de passage pour une autre : c'est l'horaire qui décide. Le préfixe \[P\] ne sert qu'aux stations qui ne sont jamais un arrêt.

**Détails affichés**

- Stations techniques (garages, ateliers).
- Signaux, sémaphores, aiguillages, cantons.
- Longueur des quais : longueur utile (voie disponible entre la station et le signal ou l'aiguillage suivant) et, en option, quai physique mesuré en parcourant les blocs le long de la voie.
- Équipements des stations, cherchés dans une zone réglable autour de chaque station, via un catalogue configurable de blocs : affichages, ascenseurs, vendeurs de billets, portes palières, escalators et portiques (à préciser).
- Hauteur des lignes : altitude, pentes, et position souterrain / au sol / viaduc par comparaison avec le relief.
- Tronçons électrifiés et système utilisé.

D'autres détails pourront s'ajouter pendant le lot.

## Lot 5 : Carte du réseau

Ce lot produit un plan schématique du réseau, sous forme de PNG et de Tableau Minecraft à poser dans le monde.

**Principe**

1. Partir des vraies positions des gares et du tracé des voies.
2. Filtrer selon la sélection : réseau, lignes et stations à afficher. Les stations non commerciales sont masquées hors mode technique.
3. Simplifier en graphe de lignes : stations et embranchements reliés par des segments.
4. Schématiser façon plan de métro : segments horizontaux, verticaux ou à 45°, orientation générale conservée, lignes parallèles côte à côte sur les tronçons partagés. Un rendu géographique simplifié est proposé en option.
5. Calculer la taille en blocs selon le réseau (par exemple 4×5), ou utiliser une taille imposée (jusqu'à 16×16).
6. Dessiner : une couleur par ligne, des points pour les stations, des points plus gros pour les correspondances, pas de noms de stations.

**Fichiers produits**

- **Tableau Minecraft** : un datapack qui déclare la variante de tableau et sa taille, plus un resource pack qui contient l'image (32 ou 64 pixels par bloc). Le joueur les installe, puis obtient le tableau avec une commande `/give`. Un tableau par sélection, chacun avec son nom.
- **PNG d'aperçu** en grand format, avec noms de stations et légende.

Le format exact des fichiers pour la 1.21.1 sera vérifié au démarrage du lot.

## Lot 6 : Flux et optimiseur de ligne

Ce lot mesure l'occupation du réseau et cherche à faire circuler le plus de rames possible sur chaque ligne. Toutes ses sorties sont des recommandations que le joueur applique en jeu.

**Analyse des flux**

- Trafic simulé à partir des horaires, des longueurs de voies et des vitesses.
- Occupation des tronçons et des cantons, conflits et goulets d'étranglement, y compris sur les voies partagées entre réseaux.

**Optimiseur de ligne**

- Intervalle minimal entre deux trains pour chaque tronçon, fixé par le canton le plus lent à libérer (longueur du canton + longueur du train, divisée par la vitesse) et par les temps d'arrêt.
- Vitesse nécessaire entre chaque arrêt et point de passage.
- Espacement idéal des signaux, avec les signaux à ajouter et leurs coordonnées recommandées.
- Temps d'arrêt optimal à chaque arrêt.
- Nombre maximal de rames simultanées = durée d'un tour complet ÷ intervalle minimal.

Les réglages de vitesse réellement possibles avec Create et Steam 'n' Rails seront vérifiés au lot 1.

## Lot 7 : Tarification et suite

Le dernier lot ajoute la tarification avec Numismatics : tarifs par réseau ou par zone, intégrés aux règles de réseau, et repérage des points de vente autour des gares.

**Pour plus tard**

- Suggestion automatique de réseaux.
- Création de projets pour d'autres maps et export d'un projet.
- Gestion des escalators et des portiques.
- Create Aeronautics, mis de côté pour l'instant.

## Questions ouvertes

- [ ] Type d'interface pour les onglets : application de bureau ou interface web locale intégrée à l'exécutable ?
- [ ] Les données saisies doivent-elles pouvoir s'éditer à la main hors de l'outil ?
- [ ] Dépôt des deux maps (dossiers `data/` et `region/` au minimum) pour démarrer le lot 1.
- [ ] Blocs ou mods utilisés pour les escalators et les portiques.
- [ ] Liste définitive des règles de réseau (au lot 3).
