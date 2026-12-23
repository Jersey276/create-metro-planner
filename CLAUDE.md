# Create Metro Planner

Outil de planification du réseau ferroviaire d'une map Minecraft utilisant le mod Create.
Le plan complet est dans `docs/PLAN.md`. Lis-le avant toute tâche.

## Règles absolues

- **Lecture seule** : l'outil ne modifie JAMAIS la map (ni `data/`, ni `region/`, ni `level.dat`).
  Tout ce qu'il produit (tableaux, recommandations, exports) va dans un dossier de sortie.
- **Langage** : Go, livré sous forme d'exécutable pour Windows et Linux.
- **Pas de cgo** : SQLite en Go pur (par exemple `modernc.org/sqlite`) pour garder la compilation croisée simple.

## Environnement de jeu

- Minecraft 1.21.1, NeoForge 21.1.264, Create 6.0.10
- Create Railways Navigator 1.21.1-beta-0.10-C6 : lignes, groupes de gares, alias. Les trains sont rattachés aux lignes via Navigator.
- Create: Steam 'n' Rails 0.2.0-beta : écartements, types de voies, points de passage (instruction d'horaire), sémaphores, voies entre dimensions.
- Create Electro Energetics 1.21.1-beta-3.0.28 : électrification des voies (caténaire ou 3e rail), pantographe ou patin sur les trains.
- Create: Numismatics 1.0.19 : tarification et billets (lot 7).
- Create: Interiors 0.6.1 : banquettes, comptées dans la capacité des trains.
- Create Copycats+ 3.0.4 : décoratif, ignoré.
- Create Aeronautics 1.1.3 : ignoré pour l'instant.
- La présence de chaque mod est détectée par projet ; les fonctions dépendantes ne s'activent que si le mod est présent.
- Map solo : les flux sont ceux des trains, pas des passagers.

## Méthode de travail

- Suivi : projet GitHub n° 4 « Metro planner », seul outil de suivi. Une issue par lot, une sous-issue par fonctionnalité.
- **Toute issue créée par Claude est d'abord un brouillon (draft item du projet GitHub)**, validé et converti manuellement par Tristan. Le lien parent/sous-issue est fait après conversion, via le champ `Parent issue`.
- Corps d'un brouillon : il décrit la fonctionnalité et rien d'autre. Pas de lot parent (le champ `Parent issue` le porte), pas de nom de branche (la convention ci-dessous suffit), pas d'auteur. Les décisions tranchées par Tristan restent mentionnées comme telles, datées, au titre de la traçabilité.
- Branches : le lot 0 se fait sur `main`. Pour les lots suivants, une branche de lot (`lot/N-nom`) créée à la rédaction du lot, et une branche par fonctionnalité créée depuis la branche du lot (`feat/N-nom`).
- PR fonctionnalité → lot : CI (tests + lint), case à cocher de recette manuelle dans la PR, revue de code (`/code-review`) et simplification (`/simplify`) avant fusion.
- PR lot → main : CI avec tous les tests + build Windows et Linux.
- Pas de dispositif de sécurité dédié.
- Chaque lot est développé fonctionnalité par fonctionnalité, l'essentiel d'abord.

## Documents de lot

Chaque lot a son document `docs/lots/lot-N.md`, créé au démarrage du lot, avec 4 parties :
1. Spécifications (périmètre, tâches, choix techniques)
2. Décisions (datées et justifiées)
3. Écarts avec le plan initial (toujours à faire valider par Tristan avant de les appliquer)
4. Jeu de recette (map de test d'abord, puis map à 5 lignes)

## Données de test

- Map de test : 1 ligne, 1 station, peu de signaux. Versionnée dans le dépôt et enrichie au besoin.
- Map principale : 5 lignes, avec des données Navigator (groupes de gares, alias, lignes).

## Langue

- **Échanges et documents en français** : conversations, documents de lot, plan,
  documentation, et les commentaires du code.
- **Dépôt en anglais** : titres et corps des PR, messages de commit, noms de branches,
  identifiants du code (paquets, types, fonctions, champs). Les issues et les brouillons
  du projet GitHub restent en français, étant des documents de travail.

Tranché le 16/12/2026 par Tristan, après les PR #20 et #21 rédigées en anglais. La
frontière est celle du lecteur : ce que lit un contributeur de passage sur GitHub est en
anglais, ce qui sert à conduire le projet est en français.

## Commentaires du code

Un commentaire dit **ce que le code ne peut pas dire lui-même** : pourquoi un
pointeur plutôt qu'un zéro, pourquoi un rattachement par nom, quel piège guette
le prochain lecteur. Il ne paraphrase pas la ligne suivante.

Avant d'écrire un commentaire, vérifier qu'il n'est pas :

- **une paraphrase du nom** : `// Retard accumulé, en ticks` au-dessus de
  `DelayOffset int64` n'apprend rien. Si le nom ne suffit pas, c'est le nom
  qu'il faut changer.
- **une redite** : la même raison donnée sur le type, sur la fonction et dans
  le corps. Une fois, à l'endroit le plus utile.
- **une sur-justification** : huit lignes pour défendre un booléen, cinq pour
  un tampon. Deux phrases suffisent presque toujours.

N'ont rien à faire dans le code non plus :

- **les relevés chiffrés et datés** (« 19 des 379 arrêts », « relevé le 18/12/2026 ») :
  ils périment dès que la map change, et personne ne pense à les relire. Ils vont
  dans `docs/exploration-maps.md`, par sujet.
- **les renvois aux décisions** (`D-26`, `écart E-05`, `lot-0 §I`) : le document de
  lot les porte déjà, et le code en devient illisible pour qui ne l'a pas ouvert.
- **l'historique des corrections** (« corrigé après la revue de F4b ») : c'est ce que
  dit `git log`.

Tranché le 18/12/2026 par Tristan, après un lot 1 où les commentaires occupaient
80 à 90 % de certaines modifications. Les `doc.go` font exception : leur rôle est
d'exposer le contrat d'un paquet, ils sont donc faits de prose.
