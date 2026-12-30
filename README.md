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

Go 1.27 ou plus récent. Aucune autre dépendance : ni compilateur C, ni Node.

```sh
git clone https://github.com/Jersey276/create-metro-planner.git
cd create-metro-planner
go build -tags desktop,production ./cmd/metro-planner   # Windows
go build ./cmd/metro-planner                            # Linux
```

Sous Windows, la fenêtre passe par Wails, qui exige les étiquettes
`desktop,production`. Un exécutable compilé sans elles refuse de démarrer et le
dit.

### Compilation croisée

`CGO_ENABLED=0` est une règle du projet, ce qui rend la compilation croisée
triviale, y compris pour la fenêtre Linux, qui charge GTK et WebKit à
l'exécution :

```sh
CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -o dist/metro-planner ./cmd/metro-planner
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -tags desktop,production -ldflags "-H windowsgui" -o dist/metro-planner.exe ./cmd/metro-planner
```

### Tests

```sh
go test ./...
go test ./internal/window -window   # ouvre une vraie fenêtre (Linux : xvfb-run devant)
```

## Utiliser

L'outil s'ouvre dans sa propre fenêtre. Il n'ouvre aucun port réseau et ne lance
aucun navigateur : les pages sont embarquées dans l'exécutable et servies en
mémoire.

```sh
./metro-planner
```

Ce qu'il faut sur la machine :

- **Windows** : le runtime WebView2, présent sur Windows 11 et sur un Windows 10
  à jour.
- **Linux** : GTK 3 et WebKit2GTK 4.1. S'ils manquent, l'outil refuse de démarrer
  et donne la commande d'installation (`sudo apt install libwebkit2gtk-4.1-0` sur
  Debian et Ubuntu).

Les projets, un fichier par map, vont dans un dossier `metro-planner` à côté de
l'exécutable. Les données saisies s'y exportent en YAML, dans `<projet>.yaml`,
pour être corrigées à la main puis réimportées depuis l'accueil.

| Option | Effet |
| --- | --- |
| `-dir` | Dossier des projets |
| `-saves` | Dossier où chercher les sauvegardes Minecraft (par défaut, celui du lanceur officiel) |
| `-version` | Afficher la version et quitter |
| `-selftest` | Ouvrir la fenêtre, vérifier que la page appelle l'API, puis quitter (CI) |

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
