package ui

import (
	"cmp"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Jersey276/create-metro-planner/internal/model"
)

// Summary is what the home screen shows of a project.
type Summary struct {
	Project    string     `json:"project"`
	SavePath   string     `json:"savePath"`
	LastImport string     `json:"lastImport"`
	Tool       string     `json:"toolVersion"`
	Counts     []Count    `json:"counts"`
	Mods       []Mod      `json:"mods"`
	Imports    []ImportAt `json:"imports"`
	Pending    int        `json:"pendingConflicts"`
}

// Count is one line of the home screen's inventory.
type Count struct {
	Label  string `json:"label"`
	Value  int    `json:"value"`
	Detail string `json:"detail,omitempty"`
}

// Mod is a mod's state and what decided it.
type Mod struct {
	ID       string `json:"id"`
	Version  string `json:"version"`
	State    string `json:"state"`
	Evidence string `json:"evidence"`
	// Used marque les mods dont une fonction de l'outil dépend : les autres,
	// une trentaine sur une map moddée, ne sont que déclarés.
	Used bool `json:"used"`
}

var usedMods = map[string]bool{
	model.ModCreate: true, model.ModNavigator: true, model.ModRailways: true,
	model.ModElectro: true, model.ModNumismatic: true, model.ModInteriors: true,
}

func newMod(id, version, state, evidence string) Mod {
	return Mod{ID: id, Version: version, State: state, Evidence: evidence, Used: usedMods[id]}
}

// ImportAt is one past import.
type ImportAt struct {
	ID       int64  `json:"id"`
	At       string `json:"at"`
	Status   string `json:"status"`
	Changes  int    `json:"changes"`
	Conflict int    `json:"conflicts"`
}

// inventory lists the home screen's counts, in display order.
//
// Ce sont des quais et non des gares : tant que les quais ne sont pas
// rattachés aux groupes de Navigator, compter des gares serait deviner.
var inventory = []struct {
	label, query, detail string
}{
	{"Quais", `SELECT COUNT(*) FROM extrait_station`,
		`SELECT COUNT(*) || ' en assemblage' FROM extrait_station WHERE assembling = 1`},
	{"Groupes de gares", `SELECT COUNT(*) FROM extrait_station_group`, ""},
	{"Lignes", `SELECT COUNT(*) FROM extrait_line`,
		`SELECT SUM(status = 'active') || ' actives · ' || SUM(status = 'historical') || ' historiques · ' ||
		        SUM(origin = 'schedule') || ' déduites d''un horaire' FROM extrait_line`},
	{"Trains", `SELECT COUNT(*) FROM extrait_train`,
		`SELECT COUNT(*) || ' sans ligne' FROM extrait_train t
		  WHERE NOT EXISTS (SELECT 1 FROM extrait_train_line l WHERE l.train_uuid = t.uuid)`},
	{"Wagons", `SELECT COUNT(*) FROM extrait_carriage`, ""},
	{"Graphes de voies", `SELECT COUNT(*) FROM extrait_rail_graph`, ""},
	{"Signaux", `SELECT COUNT(*) FROM extrait_signal`, ""},
}

func readSummary(db *sql.DB, project string) (*Summary, error) {
	s := &Summary{Project: project}
	var path, last, tool sql.NullString
	err := db.QueryRow(`SELECT save_path, last_import_at, tool_version FROM meta WHERE id = 1`).
		Scan(&path, &last, &tool)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("lecture des métadonnées : %w", err)
	}
	s.SavePath, s.LastImport, s.Tool = path.String, last.String, tool.String

	for _, c := range inventory {
		n := Count{Label: c.label}
		if err := db.QueryRow(c.query).Scan(&n.Value); err != nil {
			return nil, fmt.Errorf("décompte %s : %w", c.label, err)
		}
		if c.detail != "" && n.Value > 0 {
			var d sql.NullString
			if err := db.QueryRow(c.detail).Scan(&d); err != nil {
				return nil, fmt.Errorf("détail %s : %w", c.label, err)
			}
			n.Detail = d.String
		}
		s.Counts = append(s.Counts, n)
	}

	if s.Mods, err = readMods(db); err != nil {
		return nil, err
	}
	if s.Imports, err = readImports(db); err != nil {
		return nil, err
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM sync_conflict WHERE resolution = 'pending'`).
		Scan(&s.Pending); err != nil {
		return nil, fmt.Errorf("décompte des conflits : %w", err)
	}
	return s, nil
}

func readMods(db *sql.DB) ([]Mod, error) {
	rows, err := db.Query(`SELECT mod_id, COALESCE(version, ''), state, COALESCE(evidence, '')
	                       FROM extrait_mod ORDER BY mod_id`)
	if err != nil {
		return nil, fmt.Errorf("lecture des mods : %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []Mod{}
	for rows.Next() {
		var id, version, state, evidence string
		if err := rows.Scan(&id, &version, &state, &evidence); err != nil {
			return nil, fmt.Errorf("lecture des mods : %w", err)
		}
		out = append(out, newMod(id, version, state, evidence))
	}
	return out, rows.Err()
}

func readImports(db *sql.DB) ([]ImportAt, error) {
	rows, err := db.Query(`
		SELECT i.id, COALESCE(i.finished_at, i.started_at), i.status,
		       (SELECT COUNT(*) FROM sync_change c WHERE c.import_id = i.id),
		       (SELECT COUNT(*) FROM sync_conflict k WHERE k.import_id = i.id)
		  FROM sync_import i ORDER BY i.id DESC LIMIT 10`)
	if err != nil {
		return nil, fmt.Errorf("lecture des imports : %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []ImportAt{}
	for rows.Next() {
		var i ImportAt
		if err := rows.Scan(&i.ID, &i.At, &i.Status, &i.Changes, &i.Conflict); err != nil {
			return nil, fmt.Errorf("lecture des imports : %w", err)
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

// Report is what one import changed, grouped by entity.
type Report struct {
	ImportID  int64      `json:"importId"`
	At        string     `json:"at"`
	First     bool       `json:"first"`
	Changes   []Changed  `json:"changes"`
	Conflicts []Conflict `json:"conflicts"`
}

// Changed is one entity the import added, removed or modified.
type Changed struct {
	Type   string  `json:"type"`
	UUID   string  `json:"uuid"`
	Name   string  `json:"name"`
	Change string  `json:"change"`
	Fields []Field `json:"fields,omitempty"`
}

// Field is one modified field.
type Field struct {
	Name string `json:"name"`
	Old  string `json:"old"`
	New  string `json:"new"`
}

// Conflict is entered data whose entity left the save.
type Conflict struct {
	ID       int64  `json:"id"`
	ImportID int64  `json:"importId"`
	Type     string `json:"type"`
	UUID     string `json:"uuid"`
	Name     string `json:"name"`
	Reason   string `json:"reason"`
}

// errNoImport is returned for a report asked of a project never imported.
var errNoImport = errors.New("aucun import dans ce projet")

// readReport reads the report of import id, or of the last import when id is 0.
//
// Le nom d'une entité modifiée est relu en base ; celui d'une entité ajoutée
// ou retirée vient du rapport, la seconde n'étant plus en base.
func readReport(db *sql.DB, id int64) (*Report, error) {
	r := &Report{Changes: []Changed{}, Conflicts: []Conflict{}}
	err := db.QueryRow(`
		SELECT id, COALESCE(finished_at, started_at),
		       NOT EXISTS (SELECT 1 FROM sync_import p WHERE p.id < i.id AND p.status = 'ok')
		  FROM sync_import i
		 WHERE status = 'ok' AND (id = ? OR ? = 0)
		 ORDER BY id DESC LIMIT 1`, id, id).Scan(&r.ImportID, &r.At, &r.First)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errNoImport
	}
	if err != nil {
		return nil, fmt.Errorf("lecture de l'import : %w", err)
	}

	rows, err := db.Query(`
		SELECT c.entity_type, c.entity_uuid, c.change_type,
		       COALESCE(c.field, ''), COALESCE(c.old_value, ''), COALESCE(c.new_value, ''),
		       COALESCE(CASE c.entity_type
		           WHEN 'station' THEN (SELECT name FROM extrait_station WHERE uuid = c.entity_uuid)
		           WHEN 'line'    THEN (SELECT name FROM vue_line WHERE uuid = c.entity_uuid)
		           WHEN 'train'   THEN (SELECT name FROM extrait_train WHERE uuid = c.entity_uuid)
		       END, '')
		  FROM sync_change c
		 WHERE c.import_id = ?
		 ORDER BY c.id`, r.ImportID)
	if err != nil {
		return nil, fmt.Errorf("lecture du rapport : %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var c Changed
		var f Field
		if err := rows.Scan(&c.Type, &c.UUID, &c.Change, &f.Name, &f.Old, &f.New, &c.Name); err != nil {
			return nil, fmt.Errorf("lecture du rapport : %w", err)
		}
		switch c.Change {
		case "added":
			c.Name = cmp.Or(c.Name, f.New)
		case "removed":
			c.Name = f.Old
		case "modified":
			// Les champs d'une même entité se suivent : sync les écrit triés par UUID.
			if n := len(r.Changes); n > 0 && r.Changes[n-1].UUID == c.UUID && r.Changes[n-1].Change == "modified" {
				r.Changes[n-1].Fields = append(r.Changes[n-1].Fields, f)
				continue
			}
			c.Fields = []Field{f}
		}
		r.Changes = append(r.Changes, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("lecture du rapport : %w", err)
	}

	r.Conflicts, err = readPendingConflicts(db)
	return r, err
}

// readPendingConflicts lists every conflict still awaiting a decision, whatever import raised it.
func readPendingConflicts(db *sql.DB) ([]Conflict, error) {
	rows, err := db.Query(`
		SELECT k.id, k.import_id, k.entity_type, k.entity_uuid, k.reason,
		       COALESCE((SELECT c.old_value FROM sync_change c
		                  WHERE c.entity_uuid = k.entity_uuid AND c.change_type = 'removed'
		                  ORDER BY c.import_id DESC LIMIT 1), '')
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
	return out, rows.Err()
}
