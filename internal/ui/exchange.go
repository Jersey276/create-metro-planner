package ui

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Jersey276/create-metro-planner/internal/exchange"
	"github.com/Jersey276/create-metro-planner/internal/store"
)

// ExchangeState is the home screen's card for the entered data's YAML file.
type ExchangeState struct {
	Path     string `json:"path"`
	Exists   bool   `json:"exists"`
	Modified string `json:"modified,omitempty"`
	// Edited marque un fichier modifié depuis le dernier échange réussi : un
	// export l'écraserait, avec les corrections que le joueur n'a pas réimportées.
	Edited  bool         `json:"edited"`
	History []ExchangeAt `json:"history"`
}

// ExchangeAt is one past export or reimport.
type ExchangeAt struct {
	At        string `json:"at"`
	Direction string `json:"direction"`
	Status    string `json:"status"`
	Message   string `json:"message"`
	Issues    int    `json:"issues"`
}

// ReimportCheck is what a reimport would do, read before it is confirmed.
type ReimportCheck struct {
	Issues []Issue `json:"issues"`
	Fatal  bool    `json:"fatal"`
	// Digest identifie le fichier vérifié : le réimport refuse un fichier
	// modifié entre-temps, que le joueur n'aurait pas vu vérifier.
	Digest  string  `json:"digest"`
	File    []Count `json:"file"`
	Current []Count `json:"current"`
}

// Issue is a problem of the YAML file, placed for the player to fix it by hand.
type Issue struct {
	Severity string `json:"severity"`
	Location string `json:"location"`
	Message  string `json:"message"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
}

// errNoExchange is returned for a reimport before any export.
var errNoExchange = errors.New("aucun fichier d'échange, exportez d'abord les données saisies")

// errStale is returned for a reimport of a file changed since its check.
var errStale = errors.New("le fichier a changé depuis la vérification : vérifiez-le de nouveau")

// errEdited is returned for an export over a file edited since the last
// exchange, until the player confirms it.
var errEdited = errors.New("le fichier a été modifié depuis le dernier échange : l'exporter de nouveau effacera ces modifications")

func (a *app) getExchange(w http.ResponseWriter, _ *http.Request) {
	replyDB(a, w, func(db *store.DB) (*ExchangeState, error) { return a.exchangeState(db) })
}

func (a *app) postExport(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Overwrite bool `json:"overwrite"`
	}
	if !decode(w, r, &req) {
		return
	}
	replyDB(a, w, func(db *store.DB) (*ExchangeState, error) {
		// Décidé au moment de l'export, et non d'après la carte affichée : le
		// joueur a pu retoucher le fichier depuis qu'elle a été dessinée.
		st, err := a.exchangeState(db)
		if err != nil {
			return nil, err
		}
		if st.Edited && st.Exists && !req.Overwrite {
			return nil, errEdited
		}
		path := st.Path
		f, err := exchange.Export(db.SQL())
		if err != nil {
			return nil, err
		}
		data, err := exchange.Render(f)
		if err != nil {
			return nil, err
		}
		if err := writeFile(path, data); err != nil {
			return nil, err
		}
		if err := exchange.LogExport(db.SQL(), path, a.version); err != nil {
			return nil, err
		}
		return a.exchangeState(db)
	})
}

func (a *app) postReimportCheck(w http.ResponseWriter, _ *http.Request) {
	replyDB(a, w, func(db *store.DB) (*ReimportCheck, error) {
		_, data, err := a.readExchange()
		if err != nil {
			return nil, err
		}
		f, issues := exchange.Check(data)
		c := &ReimportCheck{Issues: toIssues(issues), Fatal: f == nil || exchange.Fatal(issues), Digest: digest(data)}
		cur, err := exchange.Export(db.SQL())
		if err != nil {
			return nil, err
		}
		c.Current = enteredCounts(cur)
		if f != nil {
			c.File = enteredCounts(f)
		}
		return c, nil
	})
}

func (a *app) postReimport(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Digest string `json:"digest"`
	}
	if !decode(w, r, &req) {
		return
	}
	replyDB(a, w, func(db *store.DB) (*ExchangeState, error) {
		path, data, err := a.readExchange()
		if err != nil {
			return nil, err
		}
		if digest(data) != req.Digest {
			return nil, errStale
		}
		f, issues := exchange.Check(data)
		if f == nil || exchange.Fatal(issues) {
			_ = exchange.LogRejection(db.SQL(), path, a.version, exchange.ErrRejected.Error(), issues)
			return nil, fmt.Errorf("%w : %d anomalie(s)", exchange.ErrRejected, len(issues))
		}
		if err := exchange.Apply(db.SQL(), f, path, a.version); err != nil {
			return nil, err
		}
		return a.exchangeState(db)
	})
}

// readExchange reads the open project's YAML file. mu must be held.
func (a *app) readExchange() (string, []byte, error) {
	path, err := a.folder.ExchangePath(a.current)
	if err != nil {
		return "", nil, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil, fmt.Errorf("%w : %s", errNoExchange, filepath.Base(path))
	}
	if err != nil {
		return "", nil, fmt.Errorf("lecture de %s : %w", filepath.Base(path), err)
	}
	return path, data, nil
}

// exchangeState reads the card of the open project. mu must be held.
func (a *app) exchangeState(db *store.DB) (*ExchangeState, error) {
	path, err := a.folder.ExchangePath(a.current)
	if err != nil {
		return nil, err
	}
	s := &ExchangeState{Path: path}
	if s.History, err = readExchanges(db.SQL()); err != nil {
		return nil, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return s, nil
	}
	s.Exists, s.Modified = true, info.ModTime().UTC().Format(time.RFC3339)
	// L'horodatage du journal est à la seconde : comparer à la seconde évite de
	// dire modifié un fichier écrit dans la même seconde que l'export.
	var last sql.NullString
	if err := db.SQL().QueryRow(`SELECT MAX(performed_at) FROM sync_export WHERE status = 'ok'`).Scan(&last); err != nil {
		return nil, fmt.Errorf("lecture du journal des échanges : %w", err)
	}
	s.Edited = !last.Valid || s.Modified > last.String
	return s, nil
}

func readExchanges(db *sql.DB) ([]ExchangeAt, error) {
	return queryAll(db, "du journal des échanges", `
		SELECT e.performed_at, e.direction, e.status, COALESCE(e.message, ''),
		       (SELECT COUNT(*) FROM sync_export_issue i WHERE i.export_id = e.id)
		  FROM sync_export e ORDER BY e.id DESC LIMIT 10`,
		func(rows *sql.Rows, e *ExchangeAt) error {
			return rows.Scan(&e.At, &e.Direction, &e.Status, &e.Message, &e.Issues)
		})
}

// enteredCounts lists what an exchange file holds, section by section.
func enteredCounts(f *exchange.File) []Count {
	rules := 0
	for _, n := range f.Networks {
		rules += len(n.Rules)
	}
	return []Count{
		{Label: "Réseaux", Value: len(f.Networks)},
		{Label: "Règles", Value: rules},
		{Label: "Lignes", Value: len(f.Lines)},
		{Label: "Gares", Value: len(f.Stations)},
		{Label: "Préfixes", Value: len(f.Prefixes)},
		{Label: "Groupes de quais", Value: len(f.Groups)},
		{Label: "Rames", Value: len(f.Trains)},
		{Label: "Compositions", Value: len(f.Compos)},
	}
}

func toIssues(is []exchange.Issue) []Issue {
	out := make([]Issue, 0, len(is))
	for _, i := range is {
		out = append(out, Issue{Severity: i.Severity, Location: i.Location, Message: i.Message, Line: i.Line, Column: i.Column})
	}
	return out
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// writeFile replaces path by data through a temporary file, so that a failed
// write never leaves a truncated exchange file in place of the previous one.
func writeFile(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*")
	if err != nil {
		return fmt.Errorf("écriture de %s : %w", filepath.Base(path), err)
	}
	_, err = tmp.Write(data)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("écriture de %s : %w", filepath.Base(path), err)
	}
	return nil
}
