-- Create Metro Planner — schéma du fichier projet
--
-- Livrable de la fonctionnalité F4 du lot 0. Un fichier projet par map.
-- Moteur : SQLite via modernc.org/sqlite (Go pur, règle « pas de cgo »).
--
-- Trois familles de données, jamais mélangées :
--   extrait_*  régénéré à chaque import, jamais édité à la main
--   saisi_*    saisi par le joueur, jamais écrasé par un import
--   sync_*     rapport de changements et conflits d'un import
--
-- Règle structurante : les données saisies référencent les UUID stables de Create,
-- jamais les noms, qui changent (plan, lot 1). Un renommage en jeu ne doit donc rien
-- casser. Les noms ne vivent que dans les tables extraites.

PRAGMA foreign_keys = ON;

-- ---------------------------------------------------------------------------
-- Métadonnées
-- ---------------------------------------------------------------------------

-- Une seule ligne, verrouillée par la contrainte sur id.
CREATE TABLE meta (
    id                 INTEGER PRIMARY KEY CHECK (id = 1),
    schema_version     INTEGER NOT NULL,
    tool_version       TEXT    NOT NULL,
    save_name          TEXT    NOT NULL, -- nom du dossier de sauvegarde
    save_path          TEXT,             -- dernier chemin connu, purement indicatif
    minecraft_version  TEXT,
    data_version       INTEGER,          -- level.dat → DataVersion (3955 en 1.21.1)
    created_at         TEXT    NOT NULL,
    last_import_at     TEXT
) STRICT;

-- État des mods, sur les trois niveaux de la décision D-03 : la liste déclarée par
-- NeoForge ne suffit pas, c'est le contenu qui tranche.
CREATE TABLE extrait_mod (
    mod_id     TEXT PRIMARY KEY,
    version    TEXT,
    state      TEXT NOT NULL CHECK (state IN ('absent', 'declared', 'active')),
    -- Ce qui a permis de trancher : sert à expliquer un état dans l'interface
    -- plutôt que de l'asséner.
    evidence   TEXT
) STRICT;

-- Les dimensions sont référencées par index dans la sauvegarde (DimensionPalette).
CREATE TABLE extrait_dimension (
    idx    INTEGER PRIMARY KEY,
    name   TEXT NOT NULL UNIQUE   -- par exemple minecraft:overworld
) STRICT;

-- ---------------------------------------------------------------------------
-- Réseau de voies
-- ---------------------------------------------------------------------------

-- RailGraphs : graphes de voies indépendants (22 sur Midway).
CREATE TABLE extrait_rail_graph (
    uuid   TEXT PRIMARY KEY,
    color  INTEGER            -- couleur du graphe, pas celle d'une ligne (L-03)
) STRICT;

-- Gares : create_tracks.dat → RailGraphs[].Points["create:station"].
-- Ce sont des quais, pas des gares au sens voyageur : « Kalington - platform C ».
-- Le regroupement en gare passe par extrait_station_group (Navigator) ou par saisie.
CREATE TABLE extrait_station (
    uuid              TEXT PRIMARY KEY,
    name              TEXT NOT NULL,
    graph_uuid        TEXT REFERENCES extrait_rail_graph(uuid) ON DELETE SET NULL,
    -- Position du bloc create:track_station : c'est le lien vers region/.
    block_x           INTEGER,
    block_y           INTEGER,
    block_z           INTEGER,
    dimension_idx     INTEGER REFERENCES extrait_dimension(idx),
    assembling        INTEGER NOT NULL DEFAULT 0 CHECK (assembling IN (0, 1)),
    -- Longueur utile : voie disponible jusqu'au signal ou à l'aiguillage suivant
    -- (lot 4). Mesure physique du quai laissée à part, elle est optionnelle.
    usable_length     REAL,
    platform_length   REAL
) STRICT;

CREATE INDEX idx_station_graph ON extrait_station(graph_uuid);
CREATE INDEX idx_station_name  ON extrait_station(name);

-- Groupes de gares Navigator : StationTags. Absent si Navigator n'est pas actif,
-- auquel cas le regroupement se fait à la main (saisi_station_group_member).
CREATE TABLE extrait_station_group (
    uuid   TEXT PRIMARY KEY,
    name   TEXT NOT NULL          -- nom de la gare : « Admin Office »
) STRICT;

-- Un quai dans un groupe, avec son libellé court (« A », « South », « Tram »).
CREATE TABLE extrait_station_group_member (
    group_uuid     TEXT NOT NULL REFERENCES extrait_station_group(uuid) ON DELETE CASCADE,
    station_uuid   TEXT REFERENCES extrait_station(uuid) ON DELETE CASCADE,
    -- Navigator ne stocke que le nom du quai : si aucune gare ne correspond, on
    -- garde le nom pour pouvoir le signaler au lieu de perdre l'information.
    station_name   TEXT NOT NULL,
    platform_label TEXT,
    PRIMARY KEY (group_uuid, station_name)
) STRICT;

-- Autres points d'infrastructure du graphe : aiguillages, heurtoirs, attelages,
-- ancres de pénalité Navigator. Une seule table, le type distingue.
--
-- # Table volontairement vide à l'issue du lot 1 (écart E-09)
--
-- Les clés de Points qui alimenteraient cette table — railways:switch,
-- railways:buffer, railways:coupler, create:observer et le penalty_anchor de
-- Navigator — existent dans la structure de create_tracks.dat mais sont à ZÉRO
-- élément sur les deux maps (relevé du 16/12/2026) : aucun aiguillage ni
-- heurtoir nommé n'y a été posé.
--
-- Les nœuds de RailGraphs[]/Nodes[] ne peuvent pas la remplir à leur place : ils
-- n'ont ni identifiant — leurs seules clés sont Location, Normal et Connections
-- — ni type, donc rien pour uuid ni pour kind. Leur fabriquer un UUID donnerait
-- une clé instable d'un import à l'autre, et F7 verrait 6 135 points détruits
-- puis recréés à chaque réimport. Ils sont de toute façon déjà portés par les
-- extrémités d'extrait_track_edge.
--
-- Tranché par Tristan le 16/12/2026 : la table attend une map qui pose ces
-- points. Son absence de contenu n'est donc pas un oubli de F4a.
CREATE TABLE extrait_track_point (
    uuid            TEXT PRIMARY KEY,
    kind            TEXT NOT NULL,   -- railways:switch, railways:buffer, ...
    graph_uuid      TEXT REFERENCES extrait_rail_graph(uuid) ON DELETE CASCADE,
    block_x         INTEGER,
    block_y         INTEGER,
    block_z         INTEGER,
    dimension_idx   INTEGER REFERENCES extrait_dimension(idx)
) STRICT;

CREATE INDEX idx_track_point_kind ON extrait_track_point(kind);

-- Tronçons de voie, issus de la liste d'adjacence (Nodes[].To). Ils portent le
-- matériau, d'où découle l'écartement (L-05) : l'écartement n'est pas un champ.
CREATE TABLE extrait_track_edge (
    id              INTEGER PRIMARY KEY,
    graph_uuid      TEXT NOT NULL REFERENCES extrait_rail_graph(uuid) ON DELETE CASCADE,
    from_x          INTEGER NOT NULL,
    from_y          INTEGER NOT NULL,
    from_z          INTEGER NOT NULL,
    to_x            INTEGER NOT NULL,
    to_y            INTEGER NOT NULL,
    to_z            INTEGER NOT NULL,
    dimension_idx   INTEGER REFERENCES extrait_dimension(idx),
    material        TEXT,             -- create:andesite, railways:monorail, ...
    length          REAL,             -- distance, pour les lots 5 et 6
    -- EdgeData/Signals/SignalGroup, et PassiveGroup en repli. Les deux clés ne
    -- coexistent jamais (relevé du 16/12/2026 : 11 304 contre 590 sur Midway).
    signal_group    TEXT,
    -- Électrification (lot 4) : renseignée seulement si Electro Energetics est actif.
    electrified     INTEGER CHECK (electrified IN (0, 1)),
    power_system    TEXT CHECK (power_system IN ('catenary', 'third_rail'))
) STRICT;

CREATE INDEX idx_edge_graph    ON extrait_track_edge(graph_uuid);
CREATE INDEX idx_edge_material ON extrait_track_edge(material);

-- Signaux et cantons (lot 4). 227 signaux et 3 334 cantons sur Midway.
--
-- Un signal Create est BIDIRECTIONNEL : il porte Type1/Type2, State1/State2 et
-- Group1/Group2, soit un jeu complet de champs par sens de circulation. Relevé
-- le 16/12/2026 sur Midway : 183 ENTRY_SIGNAL et 44 CROSS_SIGNAL en sens 1,
-- 184 et 43 en sens 2 — certains signaux n'ont donc pas le même type des deux
-- côtés. Les colonnes _reverse portent le sens 2 (écart E-10, tranché par
-- Tristan le 16/12/2026). Un signal reste une ligne : doubler les lignes aurait
-- changé la clé primaire pour un gain qui n'arrive qu'au lot 4, quand les états
-- seront exploités.
CREATE TABLE extrait_signal (
    uuid                 TEXT PRIMARY KEY,
    graph_uuid           TEXT REFERENCES extrait_rail_graph(uuid) ON DELETE CASCADE,
    -- Position du point de signal sur la voie (Edge), convertie en blocs.
    block_x              INTEGER,
    block_y              INTEGER,
    block_z              INTEGER,
    -- Position du bloc create:track_signal réellement posé, lue dans
    -- Tiles1/Tiles2. Elle diffère de la précédente de 4 à 12 blocs en général —
    -- un signal se pose à côté du rail qu'il protège — et c'est elle qui dit
    -- quelle région ouvrir au lot 6. Relevé le 17/12/2026 : 219 des 227 signaux
    -- de Midway en ont une, les 8 autres n'écrivant que [0 0 0]. Nullable pour
    -- cette raison : Elderland n'en a aucune, même défaut d'écriture que les
    -- BlockEntityPos de ses gares (P-01).
    tile_x               INTEGER,
    tile_y               INTEGER,
    tile_z               INTEGER,
    dimension_idx        INTEGER REFERENCES extrait_dimension(idx),
    -- Sens 1 : Type1 et Group1.
    kind                 TEXT,   -- ENTRY_SIGNAL, CROSS_SIGNAL
    signal_group         TEXT,
    -- Sens 2 : Type2 et Group2. Nullable comme le sens 1 — un signal posé en
    -- bout de voie peut n'avoir qu'un côté utile.
    kind_reverse         TEXT,
    signal_group_reverse TEXT
) STRICT;

CREATE TABLE extrait_signal_block (
    uuid         TEXT PRIMARY KEY,
    graph_uuid   TEXT REFERENCES extrait_rail_graph(uuid) ON DELETE CASCADE
) STRICT;

-- ---------------------------------------------------------------------------
-- Lignes
-- ---------------------------------------------------------------------------

-- Une ligne = un UUID, deux sens dans un horaire cyclique (F1, confirmé par la
-- refonte de la ligne D). Pas de rapprochement de sens à faire.
--
-- origin : les trois origines de l'écart E-04, par ordre de priorité.
--   navigator  référencée par Navigator
--   schedule   déduite des horaires Create, seule source sur une map sans Navigator
--   manual     créée à la main
--
-- status : le journal des départs conserve des lignes supprimées (décision D-05),
-- d'où « historical » plutôt qu'une suppression qui perdrait les données saisies.
CREATE TABLE extrait_line (
    uuid       TEXT PRIMARY KEY,
    origin     TEXT NOT NULL CHECK (origin IN ('navigator', 'schedule', 'manual')),
    status     TEXT NOT NULL CHECK (status IN ('active', 'historical')),
    -- Nom et couleur tels que Navigator les porte, dans TrainLines : les 10 lignes
    -- de Midway en ont (L-01, L-03, révisées le 15/12/2026). Ils sont nuls
    -- pour une ligne d'origine schedule ou manual, que la sauvegarde ne nomme pas.
    -- La valeur affichée se prend dans vue_line : saisi_line d'abord, ces champs en
    -- repli.
    raw_name   TEXT,
    raw_color  TEXT,                 -- #RRGGBB, depuis TrainLines/Color
    category   TEXT                  -- travel_section → TrainCategory
) STRICT;

-- Desserte d'une ligne, dans l'ordre de l'horaire.
--
-- is_waypoint porte sur le couple (ligne, station) et non sur la station : une même
-- station peut être un arrêt pour une ligne et un point de passage pour une autre,
-- « c'est l'horaire qui décide » (plan, lot 4). Relevé le 14/12/2026 : le critère
-- de lecture est l'Id de l'instruction, railways:waypoint_destination, et non
-- l'absence de condition create:delay, qui n'en est qu'une conséquence.
CREATE TABLE extrait_line_stop (
    line_uuid       TEXT    NOT NULL REFERENCES extrait_line(uuid) ON DELETE CASCADE,
    -- Rang dans l'horaire. Les clés de Stops ne sont pas contiguës côté Navigator :
    -- on stocke le rang réel, et schedule_index garde l'index d'origine.
    seq             INTEGER NOT NULL,
    station_uuid    TEXT REFERENCES extrait_station(uuid) ON DELETE SET NULL,
    -- Destination telle qu'écrite dans l'horaire. Conservée même quand la gare est
    -- introuvable : c'est ce qui permet de signaler l'incohérence (lot 2) au lieu de
    -- perdre l'arrêt. Peut désigner un groupe de gares (L-07).
    destination     TEXT    NOT NULL,
    is_waypoint     INTEGER NOT NULL DEFAULT 0 CHECK (is_waypoint IN (0, 1)),
    -- Temps d'arrêt prévu par l'horaire : condition create:delay.
    dwell_ticks     INTEGER,
    schedule_index  INTEGER,
    -- Longueur de voie, en blocs, depuis l'entrée précédente de l'horaire :
    -- base de l'estimation de repli. NULL quand le parcours n'a pu être établi.
    -- Mesurée sur les cordes des tronçons, elle minore les courbes.
    leg_length      REAL,
    PRIMARY KEY (line_uuid, seq)
) STRICT;

CREATE INDEX idx_line_stop_station ON extrait_line_stop(station_uuid);

-- ---------------------------------------------------------------------------
-- Trains, wagons, compositions
-- ---------------------------------------------------------------------------

CREATE TABLE extrait_train (
    uuid              TEXT PRIMARY KEY,
    name              TEXT,
    graph_uuid        TEXT REFERENCES extrait_rail_graph(uuid) ON DELETE SET NULL,
    line_uuid         TEXT REFERENCES extrait_line(uuid) ON DELETE SET NULL,
    carriage_count    INTEGER NOT NULL DEFAULT 0,
    length            REAL,
    carriage_spacing  REAL,
    max_speed         REAL,
    backwards         INTEGER CHECK (backwards IN (0, 1)),
    double_ended      INTEGER CHECK (double_ended IN (0, 1)),
    is_handcar        INTEGER CHECK (is_handcar IN (0, 1)),
    -- Conduite automatique : présence d'un blaze burner conducteur.
    auto_driven       INTEGER CHECK (auto_driven IN (0, 1)),
    -- Électrification : tranchée sur le CONTENU des champs CEE*, qui existent même
    -- quand Electro Energetics n'est pas utilisé (F1 §7).
    electric          INTEGER CHECK (electric IN (0, 1)),
    pickup_type       TEXT CHECK (pickup_type IN ('pantograph', 'shoe')),
    -- Composition reconnue automatiquement par structure identique (lot 2).
    composition_id    INTEGER REFERENCES extrait_composition(id) ON DELETE SET NULL
) STRICT;

CREATE INDEX idx_train_line        ON extrait_train(line_uuid);
CREATE INDEX idx_train_composition ON extrait_train(composition_id);

-- Rôle déduit automatiquement (lot 2). La correction manuelle va dans
-- saisi_carriage_role : un import ne doit jamais l'écraser.
CREATE TABLE extrait_carriage (
    train_uuid        TEXT    NOT NULL REFERENCES extrait_train(uuid) ON DELETE CASCADE,
    position          INTEGER NOT NULL,     -- rang dans le train, à partir de 0
    role              TEXT CHECK (role IN ('locomotive', 'driving_trailer',
                                           'passenger', 'baggage', 'freight',
                                           'technical')),
    has_controls      INTEGER CHECK (has_controls IN (0, 1)),
    -- seats : relevé depuis la liste Contraption/Seats, pré-constituée par Create
    -- (3 217 places sur Midway) — c'est une longueur de liste, pas un parcours.
    -- storage_slots : demande, lui, de parcourir Contraption/Blocks. Lot 2 (F1 §7).
    seats             INTEGER,
    storage_slots     INTEGER,
    has_electric_motor INTEGER CHECK (has_electric_motor IN (0, 1)),
    -- Empattement : la distance entre les deux bogies du wagon
    -- (Carriages[]/Spacing). Ce n'est PAS la longueur hors tout, qui exigerait
    -- de parcourir la contraption (lot 2) : la colonne s'appelait « length », ce
    -- qui laissait croire le contraire. La longueur du train, elle, est dans
    -- extrait_train.length — somme des empattements ET des écarts entre wagons.
    wheelbase         REAL,
    PRIMARY KEY (train_uuid, position)
) STRICT;

-- Rattachement d'un train aux lignes que dessert son horaire, une par section
-- travel_section. Un horaire peut en desservir plusieurs (ligne à fourche, ou
-- deux sens portés par deux lignes) ; extrait_train.line_uuid n'est renseigné
-- que s'il n'y en a qu'une.
CREATE TABLE extrait_train_line (
    train_uuid  TEXT NOT NULL REFERENCES extrait_train(uuid) ON DELETE CASCADE,
    line_uuid   TEXT NOT NULL REFERENCES extrait_line(uuid) ON DELETE CASCADE,
    PRIMARY KEY (train_uuid, line_uuid)
) STRICT;

CREATE INDEX idx_train_line_line ON extrait_train_line(line_uuid);

-- Compositions : regroupement automatique des trains de même structure, sans
-- catalogue à remplir (plan, lot 2). signature est la clé de regroupement.
CREATE TABLE extrait_composition (
    id          INTEGER PRIMARY KEY,
    signature   TEXT    NOT NULL UNIQUE,  -- suite de rôles + longueurs + places
    carriages   INTEGER NOT NULL,
    seats       INTEGER,
    freight     INTEGER
) STRICT;

-- ---------------------------------------------------------------------------
-- Temps mesurés par Navigator (écart E-05)
-- ---------------------------------------------------------------------------

-- Les temps mesurés et estimés coexistent : la mesure prime, l'estimation est un
-- repli. Les deux sont conservées pour pouvoir les comparer.
CREATE TABLE extrait_measured_time (
    train_uuid      TEXT    NOT NULL REFERENCES extrait_train(uuid) ON DELETE CASCADE,
    schedule_index  INTEGER NOT NULL,   -- index dans l'horaire, non contigu
    station_name    TEXT,
    dwell_ticks     INTEGER,            -- Stops[].Dwell
    leg_ticks       INTEGER,            -- Stops[].Leg.Reference
    visits          INTEGER,
    PRIMARY KEY (train_uuid, schedule_index)
) STRICT;

CREATE TABLE extrait_train_service (
    train_uuid     TEXT PRIMARY KEY REFERENCES extrait_train(uuid) ON DELETE CASCADE,
    total_duration INTEGER,            -- durée du tour complet, en ticks
    service_state  TEXT,
    delay_offset   INTEGER
) STRICT;

-- ---------------------------------------------------------------------------
-- Incohérences des lignes, horaires et trains (lot 2)
-- ---------------------------------------------------------------------------

-- Recalculées à chaque import, jamais bloquantes. Pas de clé étrangère :
-- l'entité visée est une ligne ou un train selon entity_type.
CREATE TABLE extrait_inconsistency (
    id              INTEGER PRIMARY KEY,
    kind            TEXT    NOT NULL CHECK (kind IN (
                        'station_not_found', 'destination_is_group',
                        'schedule_not_cyclic', 'schedule_divergent',
                        'schedule_entry_anomaly', 'section_without_line',
                        'line_without_train', 'train_without_line',
                        'line_unmeasured')),
    severity        TEXT    NOT NULL CHECK (severity IN ('info', 'warning', 'error')),
    entity_type     TEXT    NOT NULL CHECK (entity_type IN ('line', 'train')),
    entity_uuid     TEXT    NOT NULL,
    schedule_index  INTEGER,
    detail          TEXT
) STRICT;

CREATE INDEX idx_inconsistency_entity ON extrait_inconsistency(entity_type, entity_uuid);

-- ---------------------------------------------------------------------------
-- Données saisies
-- ---------------------------------------------------------------------------
-- Ces tables ne sont JAMAIS touchées par un import. Elles référencent des UUID :
-- un renommage en jeu ne les casse pas. La suppression d'un objet en jeu ne les
-- supprime pas non plus — elle devient un conflit (voir sync_conflict).
--
-- INVARIANT : aucune table saisi_* ne porte de clé étrangère vers une table
-- extrait_*. C'est volontaire et c'est ce qui fait tenir tout le reste. Une telle
-- clé, avec ON DELETE CASCADE, détruirait les données saisies au premier réimport ;
-- avec RESTRICT, elle empêcherait de régénérer les tables extraites. Le rattachement
-- est donc vérifié par requête (voir les orphelins détectés à l'import) et non par
-- le moteur. Toute clé étrangère ajoutée ici serait une régression.

-- Nom affiché et couleur d'une ligne, saisis par le joueur. Ils priment sur
-- extrait_line.raw_name et .raw_color quand ils sont renseignés, et sont la seule
-- source pour une ligne que Navigator ne décrit pas : origine schedule ou manual.
CREATE TABLE saisi_line (
    line_uuid    TEXT PRIMARY KEY,
    display_name TEXT,
    color        TEXT,                -- #RRGGBB
    network_id   INTEGER REFERENCES saisi_network(id) ON DELETE SET NULL,
    notes        TEXT
) STRICT;

-- Un réseau : regroupement défini par le joueur (Métro, Intercité, Fret).
-- Une ligne appartient à un seul réseau, d'où network_id porté par saisi_line.
CREATE TABLE saisi_network (
    id      INTEGER PRIMARY KEY,
    name    TEXT    NOT NULL UNIQUE,
    color   TEXT,
    notes   TEXT
) STRICT;

-- Règles d'un réseau, en trois familles (lot 3). La liste définitive des règles
-- sera établie au démarrage du lot 3 : le paramètre reste donc libre.
CREATE TABLE saisi_rule (
    id          INTEGER PRIMARY KEY,
    network_id  INTEGER NOT NULL REFERENCES saisi_network(id) ON DELETE CASCADE,
    family      TEXT    NOT NULL CHECK (family IN ('station', 'track', 'transfer')),
    rule_key    TEXT    NOT NULL,
    param       TEXT,
    -- Jamais bloquant : trois niveaux de signalement, la décision reste au joueur.
    severity    TEXT    NOT NULL CHECK (severity IN ('info', 'warning', 'error')),
    enabled     INTEGER NOT NULL DEFAULT 1 CHECK (enabled IN (0, 1)),
    UNIQUE (network_id, rule_key)
) STRICT;

-- Type de station. Détecté par préfixe dans le nom, et forçable à la main : c'est
-- le forçage qui est stocké ici, la détection étant recalculée à chaque import.
CREATE TABLE saisi_station_type (
    station_uuid  TEXT PRIMARY KEY,
    forced_type   TEXT NOT NULL CHECK (forced_type IN ('commercial', 'turnback',
                                                       'waypoint', 'technical')),
    notes         TEXT
) STRICT;

-- Préréglage des préfixes, par projet (plan, lot 4).
CREATE TABLE saisi_station_prefix (
    station_type  TEXT PRIMARY KEY CHECK (station_type IN ('commercial', 'turnback',
                                                           'waypoint', 'technical')),
    prefix        TEXT NOT NULL
) STRICT;

-- Regroupement manuel de quais en gare, pour les maps sans Navigator : il remplace
-- alors extrait_station_group, qui n'existe pas.
CREATE TABLE saisi_station_group (
    id     INTEGER PRIMARY KEY,
    name   TEXT    NOT NULL UNIQUE
) STRICT;

CREATE TABLE saisi_station_group_member (
    group_id      INTEGER NOT NULL REFERENCES saisi_station_group(id) ON DELETE CASCADE,
    station_uuid  TEXT    NOT NULL,
    platform_label TEXT,
    PRIMARY KEY (group_id, station_uuid)
) STRICT;

-- Un réseau peut desservir plusieurs gares, et une gare appartenir à plusieurs
-- réseaux (gare nationale ou intermodale, plan lot 3).
CREATE TABLE saisi_network_station (
    network_id    INTEGER NOT NULL REFERENCES saisi_network(id) ON DELETE CASCADE,
    station_uuid  TEXT    NOT NULL,
    PRIMARY KEY (network_id, station_uuid)
) STRICT;

-- Correction manuelle du rôle d'un wagon, prioritaire sur la déduction.
CREATE TABLE saisi_carriage_role (
    train_uuid  TEXT    NOT NULL,
    position    INTEGER NOT NULL,
    role        TEXT    NOT NULL CHECK (role IN ('locomotive', 'driving_trailer',
                                                 'passenger', 'baggage', 'freight',
                                                 'technical')),
    PRIMARY KEY (train_uuid, position)
) STRICT;

-- Vitesse maximale d'un train, en blocs par seconde. La sauvegarde n'en porte
-- aucune : sans saisie, la durée d'un trajet non mesuré reste non estimable.
CREATE TABLE saisi_train_speed (
    train_uuid  TEXT PRIMARY KEY,
    max_speed   REAL NOT NULL CHECK (max_speed > 0)
) STRICT;

-- Nom et livrées d'une composition. La composition étant reconnue par structure,
-- la clé est sa signature : elle survit à un import, là où un identifiant numérique
-- serait réattribué.
CREATE TABLE saisi_composition (
    signature  TEXT PRIMARY KEY,
    name       TEXT,
    notes      TEXT
) STRICT;

CREATE TABLE saisi_livery (
    id                   INTEGER PRIMARY KEY,
    composition_signature TEXT   NOT NULL REFERENCES saisi_composition(signature) ON DELETE CASCADE,
    name                 TEXT    NOT NULL,
    color                TEXT,
    UNIQUE (composition_signature, name)
) STRICT;

-- ---------------------------------------------------------------------------
-- Synchronisation
-- ---------------------------------------------------------------------------
-- « On garde uniquement le dernier état, sans historique complet » (plan, lot 1).
-- Les imports sont donc conservés comme en-têtes, mais pas les états successifs
-- des objets.

CREATE TABLE sync_import (
    id            INTEGER PRIMARY KEY,
    started_at    TEXT    NOT NULL,
    finished_at   TEXT,
    tool_version  TEXT,
    status        TEXT    NOT NULL CHECK (status IN ('running', 'ok', 'failed')),
    message       TEXT
) STRICT;

-- Rapport de changements d'un import : ajouts, modifications, suppressions.
CREATE TABLE sync_change (
    id           INTEGER PRIMARY KEY,
    import_id    INTEGER NOT NULL REFERENCES sync_import(id) ON DELETE CASCADE,
    entity_type  TEXT    NOT NULL,   -- station, line, train, ...
    entity_uuid  TEXT    NOT NULL,
    change_type  TEXT    NOT NULL CHECK (change_type IN ('added', 'modified', 'removed')),
    field        TEXT,
    old_value    TEXT,
    new_value    TEXT
) STRICT;

CREATE INDEX idx_change_import ON sync_change(import_id);
CREATE INDEX idx_change_entity ON sync_change(entity_type, entity_uuid);

-- Un changement qui touche une donnée saisie devient un conflit à résoudre :
-- garder, rattacher ailleurs ou supprimer (plan, lot 1). Tant qu'il est non résolu,
-- la donnée saisie est conservée : l'outil ne décide pas à la place du joueur.
CREATE TABLE sync_conflict (
    id             INTEGER PRIMARY KEY,
    import_id      INTEGER NOT NULL REFERENCES sync_import(id) ON DELETE CASCADE,
    entity_type    TEXT    NOT NULL,
    entity_uuid    TEXT    NOT NULL,
    reason         TEXT    NOT NULL,  -- station_removed, line_rerouted, ...
    resolution     TEXT CHECK (resolution IN ('pending', 'kept', 'reassigned', 'deleted')),
    resolved_to    TEXT,              -- UUID de remplacement en cas de reassigned
    resolved_at    TEXT
) STRICT;

CREATE INDEX idx_conflict_pending ON sync_conflict(resolution) WHERE resolution = 'pending';

-- ---------------------------------------------------------------------------
-- Vues de confort
-- ---------------------------------------------------------------------------

-- Une ligne telle que l'interface l'affiche : nom saisi si présent, sinon repli sur
-- le nom technique, sinon rien. Une ligne déduite d'un horaire n'a ni nom ni
-- couleur d'origine (écart E-04), et l'interface doit le montrer.
CREATE VIEW vue_line AS
SELECT
    l.uuid,
    l.origin,
    l.status,
    COALESCE(s.display_name, l.raw_name)    AS name,
    COALESCE(s.display_name, l.raw_name) IS NULL AS name_is_missing,
    COALESCE(s.color, l.raw_color)          AS color,
    s.color IS NOT NULL                     AS color_is_manual,
    s.network_id,
    (SELECT COUNT(*) FROM extrait_line_stop ls
      WHERE ls.line_uuid = l.uuid AND ls.is_waypoint = 0) AS stop_count,
    (SELECT COUNT(*) FROM extrait_train t
      WHERE t.line_uuid = l.uuid)                          AS train_count
FROM extrait_line l
LEFT JOIN saisi_line s ON s.line_uuid = l.uuid;

-- Rôle effectif d'un wagon : la correction manuelle prime sur la déduction.
CREATE VIEW vue_carriage AS
SELECT
    c.train_uuid,
    c.position,
    COALESCE(r.role, c.role) AS role,
    r.role IS NOT NULL       AS role_is_manual,
    c.seats,
    c.storage_slots,
    c.length
FROM extrait_carriage c
LEFT JOIN saisi_carriage_role r
       ON r.train_uuid = c.train_uuid AND r.position = c.position;

-- Temps de parcours de chaque train sur chaque entrée de la desserte de ses
-- lignes : la mesure de Navigator, et l'estimation de repli à côté, pour les
-- comparer. La jointure se fait sur schedule_index, jamais sur le rang : les
-- index mesurés ne sont pas contigus.
--
-- L'estimation est la longueur de voie divisée par la vitesse saisie, convertie
-- en ticks (20 par seconde) ; elle ignore accélérations et arrêts aux signaux.
-- leg_source dit laquelle des deux fait foi : la mesure d'abord.
CREATE VIEW vue_travel_time AS
SELECT
    tl.train_uuid,
    s.line_uuid,
    s.seq,
    s.schedule_index,
    s.destination,
    s.is_waypoint,
    s.dwell_ticks                                        AS scheduled_dwell_ticks,
    m.dwell_ticks                                        AS measured_dwell_ticks,
    m.leg_ticks                                          AS measured_leg_ticks,
    s.leg_length,
    sp.max_speed,
    CAST(round(s.leg_length * 20 / sp.max_speed) AS INTEGER) AS estimated_leg_ticks,
    COALESCE(m.leg_ticks,
             CAST(round(s.leg_length * 20 / sp.max_speed) AS INTEGER)) AS leg_ticks,
    CASE
        WHEN m.leg_ticks IS NOT NULL                          THEN 'measured'
        WHEN s.leg_length IS NOT NULL AND sp.max_speed IS NOT NULL THEN 'estimated'
        ELSE 'not_estimable'
    END                                                  AS leg_source
FROM extrait_train_line tl
JOIN extrait_line_stop s       ON s.line_uuid = tl.line_uuid
LEFT JOIN extrait_measured_time m
       ON m.train_uuid = tl.train_uuid AND m.schedule_index = s.schedule_index
LEFT JOIN saisi_train_speed sp ON sp.train_uuid = tl.train_uuid;

-- ---------------------------------------------------------------------------
-- Export et réimport des données saisies (décision D-04)
-- ---------------------------------------------------------------------------
-- Les données saisies s'exportent en YAML, s'éditent à la main et se réimportent.
-- SQLite reste la source de vérité : le YAML est un format d'échange, pas un second
-- entrepôt. Le réimport est donc toujours explicite, jamais automatique.

CREATE TABLE sync_export (
    id            INTEGER PRIMARY KEY,
    direction     TEXT    NOT NULL CHECK (direction IN ('export', 'import')),
    file_path     TEXT,
    performed_at  TEXT    NOT NULL,
    tool_version  TEXT,
    -- Version du format d'échange, distincte de celle du schéma : un fichier écrit
    -- par une version antérieure doit pouvoir être relu, ou refusé avec un message
    -- clair plutôt qu'une erreur de contrainte.
    format_version INTEGER NOT NULL,
    status        TEXT    NOT NULL CHECK (status IN ('ok', 'failed', 'partial')),
    message       TEXT
) STRICT;

-- Problèmes rencontrés au réimport d'un fichier édité à la main. Un fichier n'est
-- jamais appliqué partiellement en silence : soit il passe, soit les rejets sont
-- listés ici et consultables dans l'interface.
CREATE TABLE sync_export_issue (
    id          INTEGER PRIMARY KEY,
    export_id   INTEGER NOT NULL REFERENCES sync_export(id) ON DELETE CASCADE,
    severity    TEXT    NOT NULL CHECK (severity IN ('warning', 'error')),
    location    TEXT,                 -- chemin dans le YAML, par exemple lines[3].color
    message     TEXT    NOT NULL
) STRICT;

CREATE INDEX idx_export_issue ON sync_export_issue(export_id);
