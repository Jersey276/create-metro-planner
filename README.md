# Create Metro Planner

Outil de planification du réseau ferroviaire d'une map Minecraft utilisant le mod
[Create](https://github.com/Creators-of-Create/Create). Il lit une sauvegarde et
produit des tableaux, des recommandations et des plans de réseau.

> **L'outil ne modifie jamais la map.** Ni `data/`, ni `region/`, ni `level.dat`.
> Tout ce qu'il produit va dans un dossier de sortie. Cette règle est structurelle,
> pas déclarative : les paquets `nbt` et `reader` n'exposent aucune fonction
> d'écriture, et un test de non-régression compare l'empreinte de chaque fichier de
> la sauvegarde avant et après exécution.

## État d'avancement

Le projet est au **lot 0 (préparation)**. Aucune fonctionnalité utilisateur n'est
encore livrée.

| Lot | Objet | État |
| --- | --- | --- |
| 0 | Préparation : architecture, interface, modèle de données | **livré**, recette complète |
| 1 | Fondations : lecture des données et fichier projet | à faire |
| 2 | Lignes, horaires et trains | à faire |
| 3 | Réseaux et règles | à faire |
| 4 | Mode technique et infrastructure | à faire |
| 5 | Carte du réseau | à faire |
| 6 | Flux et optimiseur de ligne | à faire |
| 7 | Tarification | à faire |

Le plan complet est dans [`docs/PLAN.md`](docs/PLAN.md).

## Construire

Go 1.25 ou plus récent. Aucune autre dépendance : ni compilateur C, ni Node.

```sh
git clone https://github.com/Jersey276/create-metro-planner.git
cd create-metro-planner
go build ./cmd/metro-planner
```

### Compilation croisée

`CGO_ENABLED=0` est une règle du projet, ce qui rend la compilation croisée
triviale :

```sh
CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -o dist/metro-planner     ./cmd/metro-planner
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o dist/metro-planner.exe ./cmd/metro-planner
```

### Tests

```sh
go test ./...
```

## Utiliser

L'interface est une page web servie par l'exécutable lui-même, sur l'interface
locale uniquement. Il n'y a rien à installer à côté : les ressources sont
embarquées dans le binaire.

```sh
./metro-planner
# Interface disponible sur http://127.0.0.1:54321/
```

Le navigateur s'ouvre automatiquement. L'adresse est affichée dans tous les cas :
c'est le seul moyen de connaître le port, attribué par le système pour éviter tout
conflit avec un service existant.

| Option | Effet |
| --- | --- |
| `-addr` | Imposer l'adresse d'écoute, par exemple `127.0.0.1:8080` |
| `-no-browser` | Ne pas ouvrir le navigateur (script, session distante, CI) |
| `-version` | Afficher la version et quitter |

## Environnement de jeu visé

Minecraft 1.21.1, NeoForge 21.1.264, Create 6.0.10. Les mods pris en compte sont
listés dans [`CLAUDE.md`](CLAUDE.md).

La présence de chaque mod est détectée **par projet** : une fonction dépendante
d'un mod ne s'active que si ce mod est déclaré **et** porteur de données
exploitables. L'outil reste utilisable sur une map Create sans aucun de ces mods
— notamment sans Create Railways Navigator, les lignes étant alors déduites des
horaires Create.

## Documentation

| Document | Objet |
| --- | --- |
| [`docs/PLAN.md`](docs/PLAN.md) | Plan d'ensemble, lots 0 à 7 |
| [`docs/architecture.md`](docs/architecture.md) | Modules et règles de dépendance |
| [`docs/modele-donnees.md`](docs/modele-donnees.md) | Modèle du fichier projet |
| [`internal/store/schema.sql`](internal/store/schema.sql) | Schéma SQLite, exécutable |
| [`docs/choix-interface.md`](docs/choix-interface.md) | Choix de la technologie d'interface |
| [`docs/exploration-maps.md`](docs/exploration-maps.md) | Relevé des données réelles des maps |
| [`docs/maquettes/`](docs/maquettes/) | Maquettes des écrans |
| [`docs/lots/`](docs/lots/) | Un document par lot |

## Organisation du dépôt

| Dossier | Contenu |
| --- | --- |
| `cmd/metro-planner/` | Point d'entrée |
| `internal/` | Code de l'outil : `model`, `nbt`, `reader`, `store`, `analysis`, `render`, `ui` |
| `testdata/` | Extrait figé des deux maps, pour des tests reproductibles |
| `tools/` | Outils de préparation, hors du module principal |

## Conventions

- **Code en anglais**, commentaires et documents **en français**.
- Pas de cgo, nulle part, y compris en CI.
- Pas de cadriciel JavaScript ni d'étape de construction front : le dépôt reste
  un projet Go pur.

## Licence

GNU General Public License v3 — voir [`LICENSE`](LICENSE).
