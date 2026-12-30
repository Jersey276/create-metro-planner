package conflict

import (
	"cmp"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Jersey276/create-metro-planner/internal/store"
)

// Entity types, as sync_change and sync_conflict store them.
const (
	Station = "station"
	Line    = "line"
	Train   = "train"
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

// Conflict is a conflict awaiting the player's decision.
type Conflict struct {
	ID       int64  `json:"id"`
	ImportID int64  `json:"importId"`
	Type     string `json:"type"`
	UUID     string `json:"uuid"`
	Name     string `json:"name"`
	Reason   string `json:"reason"`
}

// Candidate is an entity the entered data of a conflict can be moved to.
type Candidate struct {
	UUID     string `json:"uuid"`
	Name     string `json:"name"`
	SameName bool   `json:"sameName"`
	Appeared bool   `json:"appeared"`
	// Likely vaut SameName ou Appeared : une gare reconstruite change d'UUID,
	// et parfois de nom.
	Likely bool `json:"likely"`
}

// Item is one entered value a reassignment moves or drops.
//
// Field vaut type, notes, group, platform_label, network, name, color,
// line_network ou role. Group nomme le groupe d'un libellé de quai, Position le
// wagon d'un rôle. Kept est la valeur que la cible garde à la place ; un rôle
// abandonné sans Kept tombait au-delà de la longueur de la rame cible.
type Item struct {
	Field    string `json:"field"`
	Group    string `json:"group,omitempty"`
	Position int    `json:"position"`
	Value    string `json:"value"`
	Kept     string `json:"kept,omitempty"`
}

// Transfer is what reassigning a conflict to a target would do.
type Transfer struct {
	Moved   []Item `json:"moved"`
	Dropped []Item `json:"dropped"`
}

// removedName is the name the player knew the vanished entity of the conflict row k by.
//
// Une ligne garde son nom saisi ; sinon, l'entité n'étant plus en base, son nom
// vient du rapport de l'import qui l'a retirée.
const removedName = `COALESCE(
	CASE k.entity_type WHEN '` + Line + `' THEN
	     (SELECT display_name FROM saisi_line WHERE line_uuid = k.entity_uuid) END,
	(SELECT c.old_value FROM sync_change c
	  WHERE c.entity_type = k.entity_type AND c.entity_uuid = k.entity_uuid AND c.change_type = 'removed'
	  ORDER BY c.import_id DESC LIMIT 1),
	'')`

// Pending lists every conflict still awaiting a decision, whatever import raised it.
func Pending(db *sql.DB) ([]Conflict, error) {
	rows, err := db.Query(`
		SELECT k.id, k.import_id, k.entity_type, k.entity_uuid, k.reason, ` + removedName + `
		  FROM sync_conflict k
		 WHERE k.resolution = 'pending'
		 ORDER BY k.id`)
	if err != nil {
		return nil, fmt.Errorf("lecture des conflits : %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []Conflict{}
	for rows.Next() {
		var k Conflict
		if err := rows.Scan(&k.ID, &k.ImportID, &k.Type, &k.UUID, &k.Reason, &k.Name); err != nil {
			return nil, fmt.Errorf("lecture des conflits : %w", err)
		}
		out = append(out, k)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("lecture des conflits : %w", err)
	}
	return out, nil
}

// pendingConflict is the conflict row a resolution works on.
type pendingConflict struct {
	id       int64
	importID int64
	kind     *Entity
	uuid     string
	name     string
}

// Candidates lists the entities of the conflict's type present in the save, likely ones first.
func Candidates(db *store.DB, conflictID int64) ([]Candidate, error) {
	var out []Candidate
	err := inTx(db, false, func(tx *sql.Tx) error {
		c, err := loadPending(tx, conflictID)
		if err != nil {
			return err
		}
		rows, err := tx.Query(`
			SELECT e.uuid, COALESCE(e.name, ''),
			       EXISTS (SELECT 1 FROM sync_change s
			                WHERE s.import_id = ? AND s.entity_type = ? AND s.entity_uuid = e.uuid
			                  AND s.change_type = 'added')
			  FROM `+c.kind.named+` e
			 WHERE e.uuid <> ?`, c.importID, c.kind.Type, c.uuid)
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
			k.SameName = c.name != "" && strings.EqualFold(strings.TrimSpace(k.Name), strings.TrimSpace(c.name))
			k.Likely = k.SameName || k.Appeared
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
	slices.SortFunc(out, func(a, b Candidate) int {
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
			resolution, nullString(target), time.Now().UTC().Format(time.RFC3339), c.id)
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

func loadPending(tx *sql.Tx, id int64) (*pendingConflict, error) {
	c := &pendingConflict{id: id}
	var kind string
	var resolution sql.NullString
	err := tx.QueryRow(`
		SELECT k.import_id, k.entity_type, k.entity_uuid, k.resolution, `+removedName+`
		  FROM sync_conflict k WHERE k.id = ?`, id,
	).Scan(&c.importID, &kind, &c.uuid, &resolution, &c.name)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, fmt.Errorf("%w : %d", ErrNoConflict, id)
	case err != nil:
		return nil, fmt.Errorf("lecture du conflit : %w", err)
	case resolution.String != "pending":
		return nil, fmt.Errorf("%w : %d", ErrSettled, id)
	}
	if c.kind = entityOf(kind); c.kind == nil {
		return nil, fmt.Errorf("%w : type d'entité inconnu %q", ErrBadResolution, kind)
	}
	return c, nil
}

func nullString(s string) any {
	if s == "" {
		return nil
	}
	return s
}
