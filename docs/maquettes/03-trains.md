# 03 — Trains et compositions (lot 2)

## Liste des trains

```
│ ▾ TRAINS                   (38) │
│   Rame 1        ■ A    5 wag. ⚡ │
│   Rame 2        ■ A    5 wag. ⚡ │
│   Rame 7        ■ C    3 wag.    │
│   Fret Nord     ■ —    8 wag. ⚠ │
│   Draisine      ■ —    1 wag. ⚠ │
```

- `⚡` train électrique · `⚠` non rattaché à une ligne
- La couleur reprend celle de la ligne, ce qui relie les deux écrans sans texte.

Un train sans ligne est **signalé au niveau info**, pas comme une erreur : le plan le
prévoit ainsi, et c'est un état normal pour une draisine ou un convoi de service.

## Fiche d'un train

```
┌─────────────────────────────────────────────────────────────────┐
│ Rame 1                                                     [✕] │
├─────────────────────────────────────────────────────────────────┤
│  Ligne        ■ A                  Composition  [Rame courte ▾] │
│  Livrée       [Origine ▾]          Longueur     32,0 blocs      │
│  Vitesse max  1,5                  Écartement   standard        │
│  Électrique   oui — pantographe    Conduite     automatique     │
│                                                                 │
│  Capacité     48 places · 0 fret                                │
│                                                                 │
│  Wagons                                                         │
│  ─────────────────────────────────────────────────────────────  │
│  1  Voiture pilote    12 pl.   commandes            [modifier]  │
│  2  Voyageurs         12 pl.                        [modifier]  │
│  3  Voyageurs         12 pl.                        [modifier]  │
│  4  Voyageurs         12 pl.                        [modifier]  │
│  5  Voiture pilote    12 pl.   commandes   ✎ forcé  [modifier]  │
│  ─────────────────────────────────────────────────────────────  │
│  ✎ = rôle corrigé à la main, prioritaire sur la déduction       │
└─────────────────────────────────────────────────────────────────┘
```

**`✎ forcé` est visible sur le wagon concerné.** Un rôle corrigé à la main ne doit pas
se confondre avec un rôle déduit : sinon, après un réimport, le joueur ne sait plus ce
qu'il a lui-même ajusté. La vue `vue_carriage` du modèle expose déjà ce drapeau.

## Électrification : afficher le critère

Electro Energetics écrit `CEEPantographs` et `CEEHasElectricMotor` dans les trains de
Create **même sur une map où il n'est pas utilisé** (relevé en F1). En mode technique,
la fiche montre donc sur quoi la conclusion repose :

```
│  Électrique   oui — pantographe                                 │
│               ↳ 2 pantographes, moteur électrique sur 4 wagons  │
```

Sans cela, un « non électrique » sur une map sans Electro Energetics paraîtrait être
une lecture ratée, alors que c'est le résultat correct.

## Compositions

Elles sont **déduites par regroupement**, sans catalogue à remplir :

```
┌─────────────────────────────────────────────────────────────────┐
│ Compositions                                               [✕] │
├─────────────────────────────────────────────────────────────────┤
│  Nom              Structure            Places  Trains  Livrées  │
│  ─────────────────────────────────────────────────────────────  │
│  Rame courte      pilote+3×voy+pilote    48      12      2      │
│  Rame longue      pilote+6×voy+pilote    96       4      1      │
│  (sans nom)       loco+8×fret             0       3      —      │
│  ─────────────────────────────────────────────────────────────  │
│  Une composition regroupe les trains de structure identique.    │
│  Le nom et les livrées sont saisis.                             │
└─────────────────────────────────────────────────────────────────┘
```

`(sans nom)` est affiché tel quel plutôt que masqué : une composition non nommée
existe dès qu'un groupe de trains partage une structure, et l'inviter à la nommer vaut
mieux que de la cacher.

## Capacité : d'où elle vient

Les **places** sont pré-comptées par Create dans `Contraption/Seats` (F1 §7, corrigé le
15/12/2026). Le **stockage** demande, lui, de parcourir la contraption de chaque wagon
bloc par bloc. En mode technique, le détail du comptage est consultable, car c'est la
donnée la plus susceptible d'être contestée :

```
│  Capacité     48 places                                         │
│               ↳ 32 sièges Create + 16 banquettes Interiors      │
│                 blocs Copycats+ ignorés                         │
```
