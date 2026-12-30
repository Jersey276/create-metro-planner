package conflict

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
)

// Entity is a tracked entity type, with the entered columns that reference it.
type Entity struct {
	Type string
	// Reason est la raison sous laquelle sync inscrit sa disparition.
	Reason string
	Refs   []Ref
	// named lit l'entité avec son nom affiché : là où se cherchent les cibles.
	named string
}

// Ref is an entered column holding the UUID of an extracted entity.
type Ref struct {
	Table, Column string
	plan          planner
}

// planner plans carrying the rows of one entered table from the vanished entity over to the target.
type planner func(tx *sql.Tx, p *plan, from, to string) error

// entered is the list Entered exposes.
//
// Une table saisie oubliée ici ne lèverait aucun conflit ; listée sans
// planificateur, un rattachement l'effacerait sans l'avoir reportée.
var entered = []Entity{
	{Type: Station, Reason: "station_removed", named: "extrait_station", Refs: []Ref{
		{"saisi_station_type", "station_uuid", planStationType},
		{"saisi_station_group_member", "station_uuid", planGroups},
		{"saisi_network_station", "station_uuid", planNetworks},
	}},
	{Type: Line, Reason: "line_removed", named: "vue_line", Refs: []Ref{
		{"saisi_line", "line_uuid", planLine},
	}},
	{Type: Train, Reason: "train_removed", named: "extrait_train", Refs: []Ref{
		{"saisi_carriage_role", "train_uuid", planTrain},
	}},
}

// Entered lists, per tracked type, the entered columns that reference it.
func Entered() []Entity { return entered }

func entityOf(kind string) *Entity {
	for i := range entered {
		if entered[i].Type == kind {
			return &entered[i]
		}
	}
	return nil
}

// step is one write of a resolution, planned before being run.
type step struct {
	query string
	args  []any
}

// plan is a reassignment: what it shows the player, and the writes behind it.
type plan struct {
	Transfer
	steps []step
}

func (p *plan) move(it Item, s ...step) {
	p.Moved = append(p.Moved, it)
	p.steps = append(p.steps, s...)
}

func (p *plan) drop(it Item) { p.Dropped = append(p.Dropped, it) }

// field plans one single-valued field: the target keeps its own, only an empty one is filled.
func (p *plan) field(it Item, target string) (value string) {
	switch {
	case it.Value == "" || it.Value == target:
		return target
	case target == "":
		p.move(it)
		return it.Value
	default:
		it.Kept = target
		p.drop(it)
		return target
	}
}

// deleteEntered removes every entered row of the conflict's entity.
func deleteEntered(c *pendingConflict) []step {
	var out []step
	for _, r := range c.kind.Refs {
		out = append(out, step{"DELETE FROM " + r.Table + " WHERE " + r.Column + " = ?", []any{c.uuid}})
	}
	return out
}

// planReassign plans moving the conflict's entered data to target.
func planReassign(tx *sql.Tx, c *pendingConflict, target string) (*plan, error) {
	if target == "" || target == c.uuid {
		return nil, fmt.Errorf("%w : cible invalide", ErrBadResolution)
	}
	var found bool
	if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM `+c.kind.named+` WHERE uuid = ?)`, target).
		Scan(&found); err != nil {
		return nil, fmt.Errorf("lecture de la cible : %w", err)
	}
	if !found {
		return nil, fmt.Errorf("%w : %s absent de la sauvegarde", ErrBadResolution, target)
	}
	p := &plan{Transfer: Transfer{Moved: []Item{}, Dropped: []Item{}}}
	for _, r := range c.kind.Refs {
		if err := r.plan(tx, p, c.uuid, target); err != nil {
			return nil, fmt.Errorf("préparation du rattachement : %w", err)
		}
	}
	return p, nil
}

func planStationType(tx *sql.Tx, p *plan, from, to string) error {
	const q = `SELECT forced_type, COALESCE(notes, '') FROM saisi_station_type WHERE station_uuid = ?`
	var srcType, srcNotes, dstType, dstNotes string
	switch err := tx.QueryRow(q, from).Scan(&srcType, &srcNotes); {
	case errors.Is(err, sql.ErrNoRows):
		return nil
	case err != nil:
		return err
	}
	switch err := tx.QueryRow(q, to).Scan(&dstType, &dstNotes); {
	case errors.Is(err, sql.ErrNoRows):
		p.move(Item{Field: "type", Value: srcType}, step{
			`INSERT INTO saisi_station_type (station_uuid, forced_type, notes) VALUES (?, ?, ?)`,
			[]any{to, srcType, nullString(srcNotes)}})
		if srcNotes != "" {
			p.move(Item{Field: "notes", Value: srcNotes})
		}
		return nil
	case err != nil:
		return err
	}
	p.field(Item{Field: "type", Value: srcType}, dstType)
	if notes := p.field(Item{Field: "notes", Value: srcNotes}, dstNotes); notes != dstNotes {
		p.steps = append(p.steps, step{
			`UPDATE saisi_station_type SET notes = ? WHERE station_uuid = ?`, []any{notes, to}})
	}
	return nil
}

func planGroups(tx *sql.Tx, p *plan, from, to string) error {
	type member struct {
		group int64
		name  string
		label string
	}
	read := func(uuid string) ([]member, error) {
		rows, err := tx.Query(`
			SELECT m.group_id, g.name, COALESCE(m.platform_label, '')
			  FROM saisi_station_group_member m JOIN saisi_station_group g ON g.id = m.group_id
			 WHERE m.station_uuid = ? ORDER BY g.name`, uuid)
		if err != nil {
			return nil, err
		}
		defer func() { _ = rows.Close() }()
		var out []member
		for rows.Next() {
			var m member
			if err := rows.Scan(&m.group, &m.name, &m.label); err != nil {
				return nil, err
			}
			out = append(out, m)
		}
		return out, rows.Err()
	}
	src, err := read(from)
	if err != nil {
		return err
	}
	dst, err := read(to)
	if err != nil {
		return err
	}
	for _, m := range src {
		i := slices.IndexFunc(dst, func(d member) bool { return d.group == m.group })
		if i < 0 {
			p.move(Item{Field: "group", Value: m.name}, step{
				`INSERT INTO saisi_station_group_member (group_id, station_uuid, platform_label) VALUES (?, ?, ?)`,
				[]any{m.group, to, nullString(m.label)}})
			if m.label != "" {
				p.move(Item{Field: "platform_label", Group: m.name, Value: m.label})
			}
			continue
		}
		label := p.field(Item{Field: "platform_label", Group: m.name, Value: m.label}, dst[i].label)
		if label != dst[i].label {
			p.steps = append(p.steps, step{
				`UPDATE saisi_station_group_member SET platform_label = ? WHERE group_id = ? AND station_uuid = ?`,
				[]any{label, m.group, to}})
		}
	}
	return nil
}

func planNetworks(tx *sql.Tx, p *plan, from, to string) error {
	rows, err := tx.Query(`
		SELECT n.id, n.name,
		       EXISTS (SELECT 1 FROM saisi_network_station t WHERE t.network_id = n.id AND t.station_uuid = ?)
		  FROM saisi_network_station s JOIN saisi_network n ON n.id = s.network_id
		 WHERE s.station_uuid = ? ORDER BY n.name`, to, from)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id int64
		var name string
		var already bool
		if err := rows.Scan(&id, &name, &already); err != nil {
			return err
		}
		if !already {
			p.move(Item{Field: "network", Value: name}, step{
				`INSERT INTO saisi_network_station (network_id, station_uuid) VALUES (?, ?)`, []any{id, to}})
		}
	}
	return rows.Err()
}

// enteredLine is a saisi_line row; the network is read by name, for the preview.
type enteredLine struct {
	name, color, notes string
	network            sql.NullInt64
	networkName        string
}

func readEnteredLine(tx *sql.Tx, uuid string) (*enteredLine, error) {
	var l enteredLine
	err := tx.QueryRow(`
		SELECT COALESCE(l.display_name, ''), COALESCE(l.color, ''), COALESCE(l.notes, ''),
		       l.network_id, COALESCE(n.name, '')
		  FROM saisi_line l LEFT JOIN saisi_network n ON n.id = l.network_id
		 WHERE l.line_uuid = ?`, uuid).Scan(&l.name, &l.color, &l.notes, &l.network, &l.networkName)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func planLine(tx *sql.Tx, p *plan, from, to string) error {
	src, err := readEnteredLine(tx, from)
	if err != nil || src == nil {
		return err
	}
	dst, err := readEnteredLine(tx, to)
	if err != nil {
		return err
	}
	exists := dst != nil
	if !exists {
		dst = &enteredLine{}
	}
	before := *dst
	dst.name = p.field(Item{Field: "name", Value: src.name}, dst.name)
	dst.color = p.field(Item{Field: "color", Value: src.color}, dst.color)
	if p.field(Item{Field: "line_network", Value: src.networkName}, dst.networkName) != dst.networkName {
		dst.network, dst.networkName = src.network, src.networkName
	}
	dst.notes = p.field(Item{Field: "notes", Value: src.notes}, dst.notes)
	if *dst == before {
		return nil
	}
	args := []any{nullString(dst.name), nullString(dst.color), dst.network, nullString(dst.notes), to}
	if exists {
		p.steps = append(p.steps, step{
			`UPDATE saisi_line SET display_name = ?, color = ?, network_id = ?, notes = ? WHERE line_uuid = ?`, args})
	} else {
		p.steps = append(p.steps, step{
			`INSERT INTO saisi_line (display_name, color, network_id, notes, line_uuid) VALUES (?, ?, ?, ?, ?)`, args})
	}
	return nil
}

// planTrain carries the carriage roles over, position by position, within the target train's length.
func planTrain(tx *sql.Tx, p *plan, from, to string) error {
	var count int
	if err := tx.QueryRow(`SELECT carriage_count FROM extrait_train WHERE uuid = ?`, to).Scan(&count); err != nil {
		return err
	}
	rows, err := tx.Query(`
		SELECT s.position, s.role, COALESCE(t.role, '')
		  FROM saisi_carriage_role s
		  LEFT JOIN saisi_carriage_role t ON t.train_uuid = ? AND t.position = s.position
		 WHERE s.train_uuid = ? ORDER BY s.position`, to, from)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		it := Item{Field: "role"}
		var kept string
		if err := rows.Scan(&it.Position, &it.Value, &kept); err != nil {
			return err
		}
		switch {
		case it.Position >= count:
			p.drop(it)
		case kept == "":
			p.move(it, step{
				`INSERT INTO saisi_carriage_role (train_uuid, position, role) VALUES (?, ?, ?)`,
				[]any{to, it.Position, it.Value}})
		default:
			p.field(it, kept)
		}
	}
	return rows.Err()
}
