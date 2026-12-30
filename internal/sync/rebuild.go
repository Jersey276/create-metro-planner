package sync

import (
	"database/sql"
	"fmt"

	"github.com/Jersey276/create-metro-planner/internal/model"
)

// rebuildExtracted empties the extrait_* tables and refills them from w.
//
// L'appelant fournit la transaction : la reconstruction n'est qu'une étape d'un
// import, qui doit réussir ou échouer d'un bloc avec le rapport qui l'accompagne.
func rebuildExtracted(tx *sql.Tx, w *model.World) error {
	keep := preserved(w)
	if err := stashCascaded(tx, keep); err != nil {
		return err
	}
	if err := stashMembers(tx, keep); err != nil {
		return err
	}
	if err := clearExtracted(tx, keep); err != nil {
		return err
	}
	for _, fill := range fillers {
		if keep[fill.table] {
			continue
		}
		if err := fill.write(tx, w); err != nil {
			return err
		}
	}
	if err := relinkMembers(tx, keep); err != nil {
		return err
	}
	return restoreCascaded(tx, keep)
}

// clearExtracted empties every extracted table, children before parents.
//
// Les tables de keep sont laissées telles quelles : leur extracteur n'a pas
// tourné, et les réécrire depuis un World qui les ignore les viderait.
func clearExtracted(tx *sql.Tx, keep map[string]bool) error {
	for i := len(extractedTables) - 1; i >= 0; i-- {
		table := extractedTables[i]
		if keep[table] {
			continue
		}
		// Le nom vient d'une constante du paquet, jamais d'une entrée : il n'y a
		// pas de paramètre possible pour un nom de table en SQL.
		if _, err := tx.Exec("DELETE FROM " + table); err != nil {
			return fmt.Errorf("vidage de %s : %w", table, err)
		}
	}
	return nil
}

// filler writes one slice of the World into its table.
//
// La table est nommée pour que la reconstruction sache sauter le remplisseur
// d'une table préservée. Le saut ne change aujourd'hui aucun résultat — un
// extracteur sauté ne verse rien, et insertEach sort sur zéro ligne — mais il
// dit l'intention, et couvre le cas d'un remplisseur qui écrirait autre chose
// que le contenu d'une tranche.
type filler struct {
	table string
	write func(tx *sql.Tx, w *model.World) error
}

// fillers runs in the order of extractedTables, parents first.
var fillers = []filler{
	{"extrait_mod", fillMods},
	{"extrait_dimension", fillDimensions},
	{"extrait_rail_graph", fillGraphs},
	{"extrait_station", fillStations},
	{"extrait_station_group", fillGroups},
	{"extrait_station_group_member", fillGroupMembers},
	{"extrait_track_edge", fillEdges},
	{"extrait_signal", fillSignals},
	{"extrait_signal_block", fillSignalBlocks},
	{"extrait_line", fillLines},
	{"extrait_line_stop", fillLineStops},
	{"extrait_train", fillTrains},
	{"extrait_carriage", fillCarriages},
	{"extrait_train_line", fillTrainLines},
	{"extrait_measured_time", fillMeasured},
	{"extrait_train_service", fillServices},
}

// insertEach prepares one statement and runs it over n rows.
//
// Une requête préparée et non n requêtes distinctes : les tronçons et les
// cantons se comptent par milliers, que SQLite analyserait autant de fois.
func insertEach(tx *sql.Tx, what, query string, n int, args func(i int) []any) error {
	if n == 0 {
		return nil
	}
	stmt, err := tx.Prepare(query)
	if err != nil {
		return fmt.Errorf("%s : %w", what, err)
	}
	defer func() { _ = stmt.Close() }()
	for i := range n {
		if _, err := stmt.Exec(args(i)...); err != nil {
			return fmt.Errorf("%s, ligne %d : %w", what, i, err)
		}
	}
	return nil
}

// nullString turns an empty string into NULL.
//
// Une chaîne vide et une absence ne disent pas la même chose : « pas de nom
// relevé » doit rester distinguable d'un nom vide, et les colonnes concernées
// sont nullables pour cela.
func nullString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// nullFloat turns a zero length into NULL.
//
// Zéro n'est pas une longueur plausible pour un train ni un tronçon : la relever
// à zéro voudrait dire qu'elle n'a pas été mesurée.
func nullFloat(f float64) any {
	if f == 0 {
		return nil
	}
	return f
}

func fillMods(tx *sql.Tx, w *model.World) error {
	return insertEach(tx, "mods",
		`INSERT INTO extrait_mod (mod_id, version, state, evidence) VALUES (?, ?, ?, ?)`,
		len(w.Mods), func(i int) []any {
			m := w.Mods[i]
			return []any{m.ID, nullString(m.Version), string(m.State), nullString(m.Evidence)}
		})
}

func fillDimensions(tx *sql.Tx, w *model.World) error {
	return insertEach(tx, "dimensions",
		`INSERT INTO extrait_dimension (idx, name) VALUES (?, ?)`,
		len(w.Dimensions), func(i int) []any {
			d := w.Dimensions[i]
			return []any{d.Idx, d.Name}
		})
}

func fillGraphs(tx *sql.Tx, w *model.World) error {
	return insertEach(tx, "graphes",
		`INSERT INTO extrait_rail_graph (uuid, color) VALUES (?, ?)`,
		len(w.Graphs), func(i int) []any {
			g := w.Graphs[i]
			return []any{g.UUID, g.Color}
		})
}

func fillStations(tx *sql.Tx, w *model.World) error {
	return insertEach(tx, "gares",
		`INSERT INTO extrait_station
		 (uuid, name, graph_uuid, block_x, block_y, block_z, dimension_idx,
		  assembling, usable_length, platform_length)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		len(w.Stations), func(i int) []any {
			s := w.Stations[i]
			return []any{
				s.UUID, s.Name, nullString(s.GraphUUID),
				s.BlockPos.X, s.BlockPos.Y, s.BlockPos.Z, s.BlockPos.DimensionIdx,
				s.Assembling, nullFloat(s.UsableLength), nullFloat(s.PlatformLength),
			}
		})
}

func fillGroups(tx *sql.Tx, w *model.World) error {
	return insertEach(tx, "groupes de gares",
		`INSERT INTO extrait_station_group (uuid, name) VALUES (?, ?)`,
		len(w.Groups), func(i int) []any {
			g := w.Groups[i]
			return []any{g.UUID, g.Name}
		})
}

// fillGroupMembers writes the platforms of every group, each member linked to
// every platform that bears its name.
//
// Le LEFT JOIN depuis une ligne unique rend une ligne par quai trouvé, ou une
// seule ligne à station_uuid nul si aucun ne porte le nom : le membre est gardé.
// Le nom doit être identique, casse comprise ; un rapprochement plus souple
// rattacherait des quais que le joueur n'a pas groupés.
func fillGroupMembers(tx *sql.Tx, w *model.World) error {
	type row struct {
		group  string
		member model.StationGroupMember
	}
	var rows []row
	for _, g := range w.Groups {
		for _, m := range g.Members {
			rows = append(rows, row{group: g.UUID, member: m})
		}
	}
	return insertEach(tx, "quais des groupes",
		`INSERT INTO extrait_station_group_member
		 (group_uuid, station_uuid, station_name, platform_label)
		 SELECT ?1, s.uuid, ?2, ?3
		 FROM (SELECT 1) LEFT JOIN extrait_station s ON s.name = ?2
		 ORDER BY s.uuid`,
		len(rows), func(i int) []any {
			r := rows[i]
			return []any{r.group, r.member.StationName, nullString(r.member.PlatformLabel)}
		})
}

// memberStash holds the group members across a rebuild that skips Navigator.
const memberStash = "stash_extrait_station_group_member"

// stashMembers sets aside the members of the preserved groups, by name only.
//
// Préserver la table telle quelle ne suffit pas : le vidage des quais, dont
// l'extracteur tourne toujours, emporterait par cascade chaque membre rattaché.
// On garde donc ce que Navigator a fourni — groupe, nom, libellé — et le
// rattachement est refait sur les quais relus, par relinkMembers.
func stashMembers(tx *sql.Tx, keep map[string]bool) error {
	if !keep["extrait_station_group_member"] {
		return nil
	}
	if _, err := tx.Exec(`CREATE TEMP TABLE ` + memberStash + ` AS
		SELECT group_uuid, station_name, platform_label FROM extrait_station_group_member
		GROUP BY group_uuid, station_name, platform_label ORDER BY min(rowid)`); err != nil {
		return fmt.Errorf("mise de côté des quais des groupes : %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM extrait_station_group_member`); err != nil {
		return fmt.Errorf("vidage des quais des groupes : %w", err)
	}
	return nil
}

// relinkMembers writes the stashed members back, linked to the platforms just
// rewritten, under the same rule as fillGroupMembers.
func relinkMembers(tx *sql.Tx, keep map[string]bool) error {
	if !keep["extrait_station_group_member"] {
		return nil
	}
	if _, err := tx.Exec(`INSERT INTO extrait_station_group_member
		(group_uuid, station_uuid, station_name, platform_label)
		SELECT m.group_uuid, s.uuid, m.station_name, m.platform_label
		FROM ` + memberStash + ` m LEFT JOIN extrait_station s ON s.name = m.station_name
		ORDER BY m.rowid, s.uuid`); err != nil {
		return fmt.Errorf("rattachement des quais des groupes : %w", err)
	}
	if _, err := tx.Exec(`DROP TABLE ` + memberStash); err != nil {
		return fmt.Errorf("nettoyage de %s : %w", memberStash, err)
	}
	return nil
}

func fillEdges(tx *sql.Tx, w *model.World) error {
	return insertEach(tx, "tronçons",
		`INSERT INTO extrait_track_edge
		 (graph_uuid, from_x, from_y, from_z, to_x, to_y, to_z, dimension_idx,
		  material, length, signal_group, electrified, power_system)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		len(w.Edges), func(i int) []any {
			e := w.Edges[i]
			return []any{
				e.GraphUUID,
				e.From.X, e.From.Y, e.From.Z,
				e.To.X, e.To.Y, e.To.Z,
				e.From.DimensionIdx,
				nullString(e.Material), nullFloat(e.Length), nullString(e.SignalGroup),
				e.Electrified, nullString(string(e.PowerSystem)),
			}
		})
}

func fillSignals(tx *sql.Tx, w *model.World) error {
	return insertEach(tx, "signaux",
		`INSERT INTO extrait_signal
		 (uuid, graph_uuid, block_x, block_y, block_z, tile_x, tile_y, tile_z,
		  dimension_idx, kind, signal_group, kind_reverse, signal_group_reverse)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		len(w.Signals), func(i int) []any {
			s := w.Signals[i]
			return []any{
				s.UUID, nullString(s.GraphUUID),
				s.BlockPos.X, s.BlockPos.Y, s.BlockPos.Z,
				s.TilePos.X, s.TilePos.Y, s.TilePos.Z,
				s.BlockPos.DimensionIdx,
				nullString(s.Kind), nullString(s.Group),
				nullString(s.KindReverse), nullString(s.GroupReverse),
			}
		})
}

func fillSignalBlocks(tx *sql.Tx, w *model.World) error {
	return insertEach(tx, "cantons",
		`INSERT INTO extrait_signal_block (uuid, graph_uuid) VALUES (?, ?)`,
		len(w.SignalBlocks), func(i int) []any {
			b := w.SignalBlocks[i]
			return []any{b.UUID, nullString(b.GraphUUID)}
		})
}

func fillLines(tx *sql.Tx, w *model.World) error {
	return insertEach(tx, "lignes",
		`INSERT INTO extrait_line (uuid, origin, status, raw_name, raw_color, category)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		len(w.Lines), func(i int) []any {
			l := w.Lines[i]
			return []any{
				l.UUID, string(l.Origin), string(l.Status),
				nullString(l.RawName), nullString(l.RawColor), nullString(l.Category),
			}
		})
}

func fillLineStops(tx *sql.Tx, w *model.World) error {
	type row struct {
		line string
		stop model.LineStop
	}
	var rows []row
	for _, l := range w.Lines {
		for _, s := range l.Stops {
			rows = append(rows, row{line: l.UUID, stop: s})
		}
	}
	return insertEach(tx, "arrêts de ligne",
		`INSERT INTO extrait_line_stop
		 (line_uuid, seq, station_uuid, destination, is_waypoint, dwell_ticks, schedule_index)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		len(rows), func(i int) []any {
			r := rows[i]
			return []any{
				r.line, r.stop.Seq, nullString(r.stop.StationUUID), r.stop.Destination,
				r.stop.IsWaypoint, r.stop.DwellTicks, r.stop.ScheduleIndex,
			}
		})
}

func fillTrains(tx *sql.Tx, w *model.World) error {
	return insertEach(tx, "trains",
		`INSERT INTO extrait_train
		 (uuid, name, graph_uuid, line_uuid, carriage_count, length, carriage_spacing,
		  max_speed, backwards, double_ended, is_handcar, auto_driven, electric, pickup_type)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		len(w.Trains), func(i int) []any {
			t := w.Trains[i]
			return []any{
				t.UUID, nullString(t.Name), nullString(t.GraphUUID), soleLine(t.LineUUIDs),
				len(t.Carriages), nullFloat(t.Length), nullFloat(t.CarriageSpacing),
				nullFloat(t.MaxSpeed),
				t.Backwards, t.DoubleEnded, t.IsHandcar, t.AutoDriven, t.Electric,
				nullString(string(t.PickupType)),
			}
		})
}

func fillCarriages(tx *sql.Tx, w *model.World) error {
	type row struct {
		train    string
		carriage model.Carriage
	}
	var rows []row
	for _, t := range w.Trains {
		for _, c := range t.Carriages {
			rows = append(rows, row{train: t.UUID, carriage: c})
		}
	}
	return insertEach(tx, "wagons",
		`INSERT INTO extrait_carriage
		 (train_uuid, position, role, has_controls, seats, storage_slots,
		  has_electric_motor, wheelbase)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		len(rows), func(i int) []any {
			r := rows[i]
			c := r.carriage
			return []any{
				r.train, c.Position, nullString(string(c.Role)), c.HasControls,
				c.Seats, c.StorageSlots, c.HasElectricMotor, nullFloat(c.Wheelbase),
			}
		})
}

// fillMeasured writes Navigator's measured times.
//
// LegTicks est un pointeur : −1 dans la sauvegarde veut dire « jamais
// chronométré », et la colonne est nullable pour que l'interface puisse
// montrer qu'un temps est estimé plutôt que mesuré.
func fillMeasured(tx *sql.Tx, w *model.World) error {
	return insertEach(tx, "temps mesurés",
		`INSERT INTO extrait_measured_time
		 (train_uuid, schedule_index, station_name, dwell_ticks, leg_ticks, visits)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		len(w.Measured), func(i int) []any {
			m := w.Measured[i]
			return []any{
				m.TrainUUID, m.ScheduleIndex, nullString(m.StationName),
				m.DwellTicks, m.LegTicks, m.Visits,
			}
		})
}

func fillServices(tx *sql.Tx, w *model.World) error {
	return insertEach(tx, "services",
		`INSERT INTO extrait_train_service
		 (train_uuid, total_duration, service_state, delay_offset)
		 VALUES (?, ?, ?, ?)`,
		len(w.Services), func(i int) []any {
			s := w.Services[i]
			return []any{s.TrainUUID, s.TotalDuration, nullString(s.State), s.DelayOffset}
		})
}

// stashCascaded copies the preserved tables a train wipe would cascade away.
//
// Une table temporaire plutôt qu'un relevé en mémoire : les colonnes sont ainsi
// celles du schéma, quelles qu'elles deviennent, et rien n'est à tenir à jour
// ici quand une colonne s'ajoute. Elle vit le temps de la transaction.
func stashCascaded(tx *sql.Tx, keep map[string]bool) error {
	for _, table := range cascadeFromTrains {
		if !keep[table] {
			continue
		}
		// Les noms viennent de constantes du paquet, jamais d'une entrée.
		if _, err := tx.Exec(`CREATE TEMP TABLE stash_` + table + ` AS SELECT * FROM ` + table); err != nil {
			return fmt.Errorf("mise de côté de %s : %w", table, err)
		}
	}
	return nil
}

// restoreCascaded puts the stashed rows back, once the trains are rewritten.
//
// Une ligne dont le train a disparu de la sauvegarde ne revient pas : la clé
// étrangère la refuserait, et c'est le comportement voulu — ce train-là a bien
// été retiré, par un extracteur qui a tourné.
func restoreCascaded(tx *sql.Tx, keep map[string]bool) error {
	for _, table := range cascadeFromTrains {
		if !keep[table] {
			continue
		}
		stash := `stash_` + table
		if _, err := tx.Exec(
			`INSERT INTO ` + table + ` SELECT * FROM ` + stash +
				` WHERE train_uuid IN (SELECT uuid FROM extrait_train)`); err != nil {
			return fmt.Errorf("restauration de %s : %w", table, err)
		}
		if _, err := tx.Exec(`DROP TABLE ` + stash); err != nil {
			return fmt.Errorf("nettoyage de %s : %w", stash, err)
		}
	}
	return nil
}

func fillTrainLines(tx *sql.Tx, w *model.World) error {
	type row struct{ train, line string }
	var rows []row
	for _, t := range w.Trains {
		for _, l := range t.LineUUIDs {
			rows = append(rows, row{train: t.UUID, line: l})
		}
	}
	return insertEach(tx, "lignes des trains",
		`INSERT INTO extrait_train_line (train_uuid, line_uuid) VALUES (?, ?)`,
		len(rows), func(i int) []any { return []any{rows[i].train, rows[i].line} })
}

// soleLine is the train's line when it serves exactly one, NULL otherwise.
//
// extrait_train.line_uuid ne peut porter qu'une ligne ; un train qui en dessert
// plusieurs n'est rattaché que par extrait_train_line.
func soleLine(lines []string) any {
	if len(lines) != 1 {
		return nil
	}
	return lines[0]
}
