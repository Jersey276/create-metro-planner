package sync

import (
	"cmp"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/Jersey276/create-metro-planner/internal/store"
)

// The player's decisions on a pending conflict.
const (
	Kept       = "kept"
	Reassigned = "reassigned"
	Deleted    = "deleted"
)

var (
	// ErrNoConflict is returned for a conflict id the project does not hold.
	ErrNoConflict = errors.New("conflit introuvable")
	// ErrSettled is returned for a conflict already decided.
	ErrSettled = errors.New("conflit déjà tranché")
	// ErrBadResolution is returned for an unknown decision or an unusable target.
	ErrBadResolution = errors.New("résolution impossible")
)

// Candidate is an entity the entered data of a conflict can be moved to.
type Candidate struct {
	UUID string
	Name string
	// SameName et Appeared désignent les cibles probables : une gare
	// reconstruite change d'UUID, et parfois de nom.
	SameName bool
	Appeared bool
}

// Item is one entered value a reassignment moves or drops.
//
// Field vaut type, notes, group, platform_label, network, name, color,
// line_network ou role. Group nomme le groupe d'un libellé de quai, Position le
// wagon d'un rôle. Kept est la valeur que la cible garde à la place ; un rôle
// abandonné sans Kept tombait au-delà de la longueur de la rame cible.
type Item struct {
	Field    string
	Group    string
	Position int
	Value    string
	Kept     string
}

// Transfer is what reassigning a conflict to a target would do.
type Transfer struct {
	Moved   []Item
	Dropped []Item
}

// pendingConflict is the conflict row a resolution works on.
type pendingConflict struct {
	id       int64
	importID int64
	kind     string
	uuid     string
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

// Candidates lists the entities of the conflict's type present in the save, likely ones first.
func Candidates(db *store.DB, conflictID int64) ([]Candidate, error) {
	var out []Candidate
	err := inTx(db, false, func(tx *sql.Tx) error {
		c, err := loadPending(tx, conflictID)
		if err != nil {
			return err
		}
		name, err := removedName(tx, c)
		if err != nil {
			return err
		}
		rows, err := tx.Query(`
			SELECT e.uuid, COALESCE(e.name, ''),
			       EXISTS (SELECT 1 FROM sync_change s
			                WHERE s.import_id = ? AND s.entity_type = ? AND s.entity_uuid = e.uuid
			                  AND s.change_type = 'added')
			  FROM `+namedTable(c.kind)+` e
			 WHERE e.uuid <> ?`, c.importID, c.kind, c.uuid)
		if err != nil {
			return fmt.Errorf("lecture des cibles : %w", err)
		}
		defer func() { _ = rows.Close() }()
		out = []Candidate{}
		for rows.Next() {
			var k Candidate
			if err := rows.Scan(&k.UUID, &k.Name, &k.Appeared); err != nil {
				return fmt.Errorf("lecture des cibles : %w", err)
			}
			k.SameName = name != "" && strings.EqualFold(strings.TrimSpace(k.Name), strings.TrimSpace(name))
			out = append(out, k)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	rank := func(k Candidate) int {
		r := 0
		if k.SameName {
			r -= 2
		}
		if k.Appeared {
			r--
		}
		return r
	}
	slices.SortStableFunc(out, func(a, b Candidate) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(a.Name, b.Name), cmp.Compare(a.UUID, b.UUID))
	})
	return out, nil
}

// Preview tells what reassigning the conflict to target would move and drop, without writing.
func Preview(db *store.DB, conflictID int64, target string) (*Transfer, error) {
	var t *Transfer
	err := inTx(db, false, func(tx *sql.Tx) error {
		c, err := loadPending(tx, conflictID)
		if err != nil {
			return err
		}
		p, err := planReassign(tx, c, target)
		if err != nil {
			return err
		}
		t = &p.Transfer
		return nil
	})
	return t, err
}

// Resolve records the player's decision on a pending conflict, and applies it to the entered data.
//
// Garder ne touche à rien ; supprimer efface la saisie de l'entité disparue ;
// rattacher la reporte sur target, comme Preview l'annonce, puis l'efface de
// l'entité disparue.
func Resolve(db *store.DB, conflictID int64, resolution, target string) error {
	return inTx(db, true, func(tx *sql.Tx) error {
		c, err := loadPending(tx, conflictID)
		if err != nil {
			return err
		}
		var steps []step
		switch resolution {
		case Kept:
			target = ""
		case Deleted:
			target = ""
			steps = deleteEntered(c)
		case Reassigned:
			p, err := planReassign(tx, c, target)
			if err != nil {
				return err
			}
			steps = append(p.steps, deleteEntered(c)...)
		default:
			return fmt.Errorf("%w : décision inconnue %q", ErrBadResolution, resolution)
		}
		for _, s := range steps {
			if _, err := tx.Exec(s.query, s.args...); err != nil {
				return fmt.Errorf("résolution du conflit : %w", err)
			}
		}
		_, err = tx.Exec(
			`UPDATE sync_conflict SET resolution = ?, resolved_to = ?, resolved_at = ? WHERE id = ?`,
			resolution, nullString(target), stamp(now()), c.id)
		if err != nil {
			return fmt.Errorf("résolution du conflit : %w", err)
		}
		return nil
	})
}

// inTx runs f in a transaction, committed only when write is set.
func inTx(db *store.DB, write bool, f func(*sql.Tx) error) error {
	tx, err := db.SQL().Begin()
	if err != nil {
		return fmt.Errorf("ouverture de la transaction : %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := f(tx); err != nil {
		return err
	}
	if !write {
		return nil
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("validation de la résolution : %w", err)
	}
	return nil
}

func loadPending(tx *sql.Tx, id int64) (pendingConflict, error) {
	c := pendingConflict{id: id}
	var resolution sql.NullString
	err := tx.QueryRow(
		`SELECT import_id, entity_type, entity_uuid, resolution FROM sync_conflict WHERE id = ?`, id,
	).Scan(&c.importID, &c.kind, &c.uuid, &resolution)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return c, fmt.Errorf("%w : %d", ErrNoConflict, id)
	case err != nil:
		return c, fmt.Errorf("lecture du conflit : %w", err)
	case resolution.String != "pending":
		return c, fmt.Errorf("%w : %d", ErrSettled, id)
	case refsOf(c.kind) == nil:
		return c, fmt.Errorf("%w : type d'entité inconnu %q", ErrBadResolution, c.kind)
	}
	return c, nil
}

// removedName is the name the player knew the vanished entity by.
//
// Une ligne garde son nom saisi ; sinon, l'entité n'étant plus en base, son nom
// vient du rapport de l'import qui l'a retirée.
func removedName(tx *sql.Tx, c pendingConflict) (string, error) {
	var name string
	err := tx.QueryRow(`
		SELECT COALESCE(
		         CASE ? WHEN 'line' THEN (SELECT display_name FROM saisi_line WHERE line_uuid = ?) END,
		         (SELECT old_value FROM sync_change
		           WHERE entity_type = ? AND entity_uuid = ? AND change_type = 'removed'
		           ORDER BY import_id DESC LIMIT 1),
		         '')`, c.kind, c.uuid, c.kind, c.uuid).Scan(&name)
	if err != nil {
		return "", fmt.Errorf("nom de l'entité disparue : %w", err)
	}
	return name, nil
}

// namedTable reads an entity type with its displayed name.
func namedTable(kind string) string {
	switch kind {
	case entityStation:
		return "extrait_station"
	case entityLine:
		return "vue_line"
	default:
		return "extrait_train"
	}
}

func refsOf(kind string) []enteredRef {
	for _, e := range entered {
		if e.kind == kind {
			return e.refs
		}
	}
	return nil
}

// deleteEntered removes every entered row of the conflict's entity.
func deleteEntered(c pendingConflict) []step {
	var out []step
	for _, r := range refsOf(c.kind) {
		out = append(out, step{"DELETE FROM " + r.table + " WHERE " + r.column + " = ?", []any{c.uuid}})
	}
	return out
}

// planReassign plans moving the conflict's entered data to target.
//
// Les appartenances se cumulent ; un champ à valeur unique reste celui de la
// cible quand elle en a un. Rien de ce que la cible porte n'est effacé.
func planReassign(tx *sql.Tx, c pendingConflict, target string) (*plan, error) {
	if target == "" || target == c.uuid {
		return nil, fmt.Errorf("%w : cible invalide", ErrBadResolution)
	}
	var found bool
	if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM `+namedTable(c.kind)+` WHERE uuid = ?)`, target).
		Scan(&found); err != nil {
		return nil, fmt.Errorf("lecture de la cible : %w", err)
	}
	if !found {
		return nil, fmt.Errorf("%w : %s absent de la sauvegarde", ErrBadResolution, target)
	}
	p := &plan{Transfer: Transfer{Moved: []Item{}, Dropped: []Item{}}}
	var err error
	switch c.kind {
	case entityStation:
		err = planStation(tx, p, c.uuid, target)
	case entityLine:
		err = planLine(tx, p, c.uuid, target)
	case entityTrain:
		err = planTrain(tx, p, c.uuid, target)
	}
	if err != nil {
		return nil, fmt.Errorf("préparation du rattachement : %w", err)
	}
	return p, nil
}

func planStation(tx *sql.Tx, p *plan, from, to string) error {
	if err := planStationType(tx, p, from, to); err != nil {
		return err
	}
	if err := planGroups(tx, p, from, to); err != nil {
		return err
	}
	return planNetworks(tx, p, from, to)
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
			p.Moved = append(p.Moved, Item{Field: "notes", Value: srcNotes})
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
				p.Moved = append(p.Moved, Item{Field: "platform_label", Group: m.name, Value: m.label})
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
