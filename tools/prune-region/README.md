# prune-region — élagage d'un fichier de région Anvil

Outil de préparation de l'extrait [`testdata/`](../../testdata/). Il n'est **pas**
livré avec l'application : son propre `go.mod` le tient hors du module principal.

## À quoi il sert

Les régions de `Elderland` pèsent 359 Mo pour 72 fichiers, et un `.mca` ne se
compresse pas — il est déjà compressé chunk par chunk. Les verser telles quelles
alourdirait le dépôt définitivement, y compris pour chaque clone.

Cet outil ne conserve que les chunks utiles. Sur l'extrait actuel : **29 Mo → 1,6 Mo**,
sans perdre un seul bloc Create.

## Comment il procède

Un fichier de région contient une table d'index de 4 096 octets — 1 024 entrées de
4 octets, chacune donnant un décalage en secteurs de 4 Kio et une taille — puis une
table d'horodatages, puis les chunks. Vider une entrée de la table suffit à déclarer
le chunk absent, et le fichier reste valide.

L'outil réécrit les chunks conservés à la suite, pour éliminer les trous laissés par
les chunks retirés.

## Usage

```sh
go run . <source.mca> <dest.mca> <cx,cz> [cx,cz ...]
```

Les coordonnées sont celles des **chunks**, en absolu (un chunk = 16 blocs, une
région = 32 × 32 chunks).

## Reconstituer l'extrait

1. Relever les positions des blocs Create dans les régions concernées.
2. Convertir en coordonnées de chunk, avec une marge d'un chunk autour.
3. Élaguer chaque région.
4. **Vérifier qu'aucun bloc n'a été perdu** en comparant les décomptes avant et
   après. C'est l'étape qui compte : un fichier de la bonne taille n'est pas
   nécessairement un fichier complet.
