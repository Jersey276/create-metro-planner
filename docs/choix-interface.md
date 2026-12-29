# Choix de la technologie d'interface

Livrable de la fonctionnalité **F3** du [lot 0](lots/lot-0.md) · Mesures du 13/12/2026

> **Révisé par l'écart E-18 du [lot 2](lots/lot-2.md), validé le 29/12/2026.** Les
> pages HTML et l'API JSON choisies ici sont conservées. Elles ne sont plus servies
> au navigateur par un serveur local : elles s'affichent dans une fenêtre
> d'application, qui appelle le `http.Handler` en mémoire. Sous Windows, c'est
> Wails, en Go pur. Sous Linux, c'est GTK et WebKit2GTK chargés à l'exécution par
> `purego`, sans cgo. La règle « pas de cgo » tient donc toujours. Le prototype et
> ses mesures sont dans E-18.

Ce document tranche la **question ouverte n°1** du [plan](PLAN.md) et fonde la
décision **D-02**. Conformément à la décision D-01, le choix est pris *après*
l'exploration des maps (F1) et l'architecture (F2), avec des volumes réels.

La méthode est celle imposée par la spécification de F3 : **un prototype est construit
pour chaque candidat et sa compilation croisée est vérifiée avant de figer le choix.**
Les trois prototypes sont jetables et ne sont pas versionnés.

---

## 1. Ce que l'interface doit réellement faire

Avant de comparer, il faut délimiter la charge.

| Besoin | Volume mesuré sur Midway (F1) | Conséquence |
| --- | --- | --- |
| Tableaux de lignes et d'horaires (lot 2) | 10 lignes, 113 gares, 76 quais, 38 trains | Tableaux de quelques dizaines de lignes, triables |
| Liste des cantons (mode technique) | 3 334 cantons | Seul tableau volumineux, à paginer ou filtrer |
| Graphes de voies | 22 graphes | Négligeable |
| **Carte interactive du réseau, deux vues** | emprise 6 426 × 6 309 blocs, 113 gares | **Besoin réel de l'interface**, voir §1.1 |
| Fichiers du plan schématique (lot 5) | PNG + Tableau Minecraft | Produits par `render`, l'interface les affiche |
| Flux et occupation (lot 6) | Dérivés des 10 lignes | Graphiques simples |

### 1.1 Une carte interactive, distincte des fichiers du lot 5

Il faut distinguer deux choses que le plan ne séparait pas clairement.

**Les fichiers produits** (lot 5) : un datapack + resource pack (Tableau Minecraft) et
un PNG d'aperçu. Ce sont des artefacts fabriqués par le module `render` en Go.
L'interface les affiche et offre les commandes de sélection, mais ne les dessine pas.

**La carte interactive à l'écran** : c'est un besoin propre de l'interface, en plus des
fichiers ci-dessus. Décidé le 14/12/2026, avec **deux vues de nature différente** :

| Vue | Géométrie | Ce qu'elle porte |
| --- | --- | --- |
| **Schématique** | Déformée : segments à 0°, 45° ou 90°, lignes parallèles sur les tronçons partagés | Lecture du réseau : lignes, correspondances, dessertes |
| **Géographique** | Vraies coordonnées du monde | Ce qui n'a de sens qu'en place réelle : altitude, pentes, souterrain / sol / viaduc, électrification, cantons et aiguillages |

La vue géographique n'est pas une variante de la schématique : une carte schématique
déforme volontairement la géométrie, donc elle ne peut pas porter des données qui
dépendent des positions réelles. Le plan ne mentionnait le « rendu géographique
simplifié » qu'en *option* du plan schématique (lot 5) — c'est l'objet de l'écart
**E-07**.

L'interactivité est ce qui justifie ces vues plutôt qu'une image : cliquer une station
pour ouvrir sa fiche, survoler un tronçon pour lire son électrification, zoomer sur un
embranchement. Un PNG ne le permet pas.

### 1.2 Ces détails appartiennent au lot 4, pas à un nouveau lot

Les données portées par la vue géographique — altitude, pentes, position
souterrain / sol / viaduc, tronçons électrifiés, signaux, sémaphores, aiguillages,
cantons, longueur utile des quais — sont **déjà** au périmètre du **lot 4**, qui précise
que le mode technique « change les options disponibles dans toutes les vues ».

F3 et F5 ne décident donc ni *quelles* données afficher, ni *dans quel lot* les lire :
seulement qu'elles disposent d'un **support cartographique** et dans quelle technologie
il est construit.

> **Conséquence d'ordonnancement à trancher** : le lot 4 précède le lot 5. Les détails
> du lot 4 auraient donc besoin d'un support que le lot 5 n'a pas encore produit. Deux
> issues possibles — soit la carte interactive est construite au lot 5 et le lot 4
> présente ses détails en tableaux d'abord, soit l'ordre des deux lots est revu. Le
> choix revient au démarrage du lot 4 ; il est hors du périmètre du lot 0.

### 1.3 Ce que la carte interactive exige de la technologie

La charge reste modérée, mais elle n'est plus négligeable comme je l'avais d'abord
écrit :

- **113 gares et une emprise de 6 426 × 6 309 blocs** : un SVG de quelques centaines
  d'éléments, avec zoom et déplacement. Largement dans les capacités d'un navigateur.
- Le tracé des voies est plus lourd que les gares, et son volume exact reste à mesurer
  au lot 1 ; la simplification en graphe de lignes (lot 5, étape 3) le réduit avant tout
  affichage.
- **Lacune non levée (L-04)** : la lecture du relief, nécessaire pour distinguer
  souterrain / sol / viaduc, n'est pas vérifiée. Elle ne conditionne pas le choix de
  technologie, mais bien la faisabilité de cette donnée.

### 1.4 Charge maximale des tableaux : 3 334 cantons

Le seul tableau qui sort de l'ordinaire est la liste des cantons en mode technique.
C'est un volume que n'importe quelle table paginée absorbe, et qui reste très loin des
volumes où le rendu HTML s'effondre.

---

## 2. Candidats et critères

Les candidats sont ceux de la spécification de F3 : **web locale servie par
l'exécutable** (serveur HTTP + `embed.FS`), ou **bureau natif** (Fyne, Wails).

Les critères viennent de la spécification de F3 et du `CLAUDE.md` :

1. **Pas de cgo** — règle absolue du projet, non négociable.
2. **Compilation croisée Windows et Linux simple** — exigence de livraison.
3. Rendu des tableaux d'horaires (lot 2).
4. Rendu du plan schématique (lot 5) — neutralisé par §1.1.
5. Nombre d'objets à afficher — modeste, voir §1.

Le critère 1 est éliminatoire : il ne se compense pas.

---

## 3. Résultats des prototypes

Trois prototypes construits et compilés le 13/12/2026, sur Go 1.25.6 windows/amd64,
avec `CGO_ENABLED=0`. Aucun compilateur C n'est installé sur la machine de
développement — ce qui est en soi une information : c'est l'état d'une machine qui
respecte la règle « pas de cgo ».

| Candidat | Windows sans cgo | Linux sans cgo | Modules | Taille |
| --- | --- | --- | --- | --- |
| **Web locale** (`net/http` + `embed.FS`) | ✅ 8,6 Mo | ✅ 8,5 Mo (+ arm64 8,0 Mo) | **1** | 8,0–8,6 Mo |
| **Fyne** | ❌ échec | ❌ échec | 65 | — |
| **Wails** | ✅ 16,0 Mo | ❌ échec | 111 | 16 Mo |

### 3.1 Web locale — succès complet

Le prototype sert une page depuis `embed.FS` et une API JSON. Vérifié **à
l'exécution**, pas seulement à la compilation :

```
GET /            → la page HTML embarquée est servie
GET /api/lignes  → [{"nom":"A","quais":15},{"nom":"C","quais":14},{"nom":"B","quais":12}]
```

Un seul module (le module lui-même) : **aucune dépendance externe**. La bibliothèque
standard suffit. Les deux binaires sont produits par un simple `GOOS=... go build`.

### 3.2 Fyne — bloqué sur les deux cibles

Échec identique pour Windows et Linux :

```
imports fyne.io/fyne/v2/internal/painter/gl
imports github.com/go-gl/gl/v2.1/gl:
    build constraints exclude all Go files
```

Fyne dessine via OpenGL, dont la liaison Go est entièrement en cgo. Avec
`CGO_ENABLED=0`, le paquet n'a **aucun fichier compilable**. Ce n'est pas un défaut de
configuration : c'est l'architecture de Fyne.

Avec `CGO_ENABLED=1`, l'échec se déplace sans disparaître :

```
cgo: C compiler "gcc" not found
```

Il faudrait installer une chaîne C sur la machine de développement **et** un
cross-compilateur pour viser Linux depuis Windows. Fyne est donc écarté deux fois : par
la règle « pas de cgo », et par la complexité de la compilation croisée.

### 3.3 Wails — le piège du faux positif

Wails mérite un développement, car un test naïf **conclut à tort au succès**.

Un premier prototype minimal a compilé pour Windows *et* Linux sans cgo. Le résultat
était trompeur. Vérification des paquets réellement liés :

```
CGO_ENABLED=0 GOOS=linux  go list -deps .  → 0 paquet frontend/desktop
CGO_ENABLED=0 GOOS=windows go list -deps . → 1 paquet frontend/desktop
```

Sur Linux, **aucun pilote graphique n'était embarqué**. Le binaire se compilait en ne
contenant pas d'interface. La cause est dans le choix du pilote par tag de build :

| Fichier | Tag |
| --- | --- |
| `app_default_unix.go` | `!dev && !production && !bindings && (linux \|\| darwin)` |
| `app_production.go` | `production` ← celui qui lie le vrai pilote |

Sans le tag `production`, la variante « default » est compilée et ne lie rien sur Linux.
Avec le tag, le vrai test apparaît :

```
$ CGO_ENABLED=0 GOOS=linux go build -tags production
# .../internal/frontend/desktop/linux
browser.go:12:10: undefined: Frontend
notifications.go:48:10: undefined: Frontend
[...]
```

Le type `Frontend` est déclaré dans les fichiers cgo du paquet, exclus faute de
compilateur C. Le pilote Linux de Wails déclare en effet :

```go
/*
#cgo linux pkg-config: gtk+-3.0
#cgo !webkit2_41 pkg-config: webkit2gtk-4.0
#include "webkit2/webkit2.h"
*/
import "C"
```

Construire pour Linux exigerait donc une chaîne C, **plus** GTK+3 et WebKitGTK
installés et visibles de `pkg-config`. C'est exactement ce que la règle « pas de cgo »
vise à éviter.

> **Leçon de méthode, à retenir pour la CI du lot 0 (F6)** : sur un projet « sans
> cgo », un `go build` qui réussit ne prouve pas que le binaire est fonctionnel. Un
> paquet peut être silencieusement exclu par contrainte de build. La CI devra donc
> **exécuter** les binaires produits, et pas seulement les compiler.

---

## 4. Décision D-02

**Interface web locale servie par l'exécutable** : serveur HTTP sur `127.0.0.1`,
ressources embarquées par `embed.FS`, navigateur du système comme afficheur.

### 4.1 Justification

1. **Seul candidat compatible avec la règle « pas de cgo »** sur les deux cibles. Ce
   critère est éliminatoire et il élimine effectivement les deux autres. Fyne échoue
   partout ; Wails échoue sur Linux.
2. **Compilation croisée triviale** : deux `go build`, aucun outil hors de Go, rien à
   installer sur la machine de développement.
3. **Aucune dépendance externe** : 1 module contre 65 et 111. Sur un outil qui lit un
   format de jeu versionné, réduire la surface de dépendances est un gain durable.
4. **Bien adaptée à la carte interactive** (§1.1 et §1.3) : SVG, zoom et déplacement
   sont natifs au navigateur, sans bibliothèque. Pour les 113 gares et l'emprise
   mesurée, c'est un terrain favorable — et non un compromis, comme je l'avais d'abord
   écrit en jugeant le besoin graphique « faible ».
5. **Binaire deux fois plus petit** que Wails (8,6 Mo contre 16 Mo).
6. **Tableaux**, qui sont le gros du besoin des lots 2, 3 et 6 : c'est le point fort du
   HTML, tri et filtrage compris, sans bibliothèque.

### 4.2 Inconvénients acceptés

Ils sont réels et je les consigne plutôt que de les passer sous silence.

| Inconvénient | Portée | Atténuation |
| --- | --- | --- |
| Ce n'est pas une fenêtre d'application | Confort | L'exécutable ouvre le navigateur sur la bonne adresse au démarrage |
| Un port local est ouvert | Sécurité | Écoute sur `127.0.0.1` uniquement, port éphémère, jeton de session. Le `CLAUDE.md` ne prévoit « pas de dispositif de sécurité dédié » : on reste au strict nécessaire |
| Dépend d'un navigateur installé | Prérequis | Vrai sur Windows comme sur Linux en pratique |
| Nécessite du HTML/CSS/JS | Développement | Sans cadriciel ni étape de construction : pas de `node_modules`, pas de chaîne de compilation front |

### 4.3 Règles de mise en œuvre

Pour que le module `ui` reste remplaçable comme l'exige F2 :

1. **Pas de cadriciel JavaScript ni d'étape de construction front.** HTML, CSS et JS
   écrits à la main, embarqués par `embed.FS`. Le dépôt reste un projet Go pur, sans
   `npm`.
2. **Écoute sur `127.0.0.1` et port éphémère** (port 0, attribué par le système), pour
   ne pas entrer en conflit avec un service existant.
3. **L'interface ne parle au reste que par une API JSON**, servie depuis `analysis` et
   `store`. Elle ne lit jamais la sauvegarde — c'est la règle de F2.
4. **Aucun appel réseau sortant.** L'outil fonctionne hors ligne ; aucune ressource
   n'est chargée depuis un CDN, ce qui va aussi dans le sens de la règle de
   lecture seule et de l'absence de télémétrie.
5. **Le SVG est produit côté serveur** quand il faut afficher un schéma, pour que la
   logique reste en Go et testable.

---

## 5. Points ouverts renvoyés à d'autres fonctionnalités

| # | Point | Renvoyé à |
| --- | --- | --- |
| I-01 | Faut-il ouvrir le navigateur automatiquement, ou afficher l'URL ? | **Tranché** en F5 : ouverture automatique, drapeau `-no-browser`, URL toujours affichée |
| I-02 | Pagination ou filtrage pour les 3 334 cantons | **Tranché** en F5 : filtrage d'abord, pagination en recours |
| I-03 | La CI doit **exécuter** les binaires, pas seulement les compiler (§3.3) | **Fait** en F6 : étape « Exécuter le binaire Linux » du workflow |
| I-04 | Forme exacte de l'API JSON | lot 1 |
| I-05 | Les deux vues de la carte sont-elles deux onglets, ou un interrupteur dans un même onglet « Carte » ? | **Tranché** en F5 : commutateur dans la carte permanente |
| I-06 | Ordonnancement des lots 4 et 5 : la carte interactive est requise par le lot 4 mais produite au lot 5 (§1.2) | démarrage du lot 4 |
| I-07 | Volume réel du tracé des voies à afficher, et seuil de simplification | lot 1 puis lot 5 |
