package ui

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/Jersey276/create-metro-planner/internal/store"
)

// Conflicts resolves the conflicts of a project, supplied by the command.
//
// La résolution vit dans sync, que ce paquet n'a pas le droit d'importer : la
// commande la relie ici, comme la lecture des sauvegardes. Ses erreurs
// enveloppent ErrUnknownConflict, ErrSettled ou ErrBadResolution.
type Conflicts interface {
	Candidates(db *store.DB, id int64) ([]Candidate, error)
	// Preview tells what Resolve would move to target and drop, without writing.
	Preview(db *store.DB, id int64, target string) (*Transfer, error)
	Resolve(db *store.DB, id int64, resolution, target string) error
}

var (
	// ErrUnknownConflict is wrapped for a conflict the project does not hold.
	ErrUnknownConflict = errors.New("conflit introuvable")
	// ErrSettled is wrapped for a conflict already decided.
	ErrSettled = errors.New("conflit déjà tranché")
	// ErrBadResolution is wrapped for an unknown decision or an unusable target.
	ErrBadResolution = errors.New("résolution impossible")
)

// Candidate is an entity a conflict's entered data can be moved to.
type Candidate struct {
	UUID     string `json:"uuid"`
	Name     string `json:"name"`
	SameName bool   `json:"sameName"`
	Appeared bool   `json:"appeared"`
}

// Item is one entered value a reassignment moves or drops.
//
// Kept est la valeur que la cible garde à la place ; un rôle abandonné sans
// Kept dépassait la longueur de la rame cible.
type Item struct {
	Field    string `json:"field"`
	Group    string `json:"group,omitempty"`
	Position int    `json:"position"`
	Value    string `json:"value"`
	Kept     string `json:"kept,omitempty"`
}

// Transfer is what reassigning a conflict would move and drop.
type Transfer struct {
	Moved   []Item `json:"moved"`
	Dropped []Item `json:"dropped"`
}

func (a *app) getCandidates(w http.ResponseWriter, r *http.Request) {
	id, ok := conflictID(w, r)
	if !ok {
		return
	}
	replyDB(a, w, func(db *store.DB) ([]Candidate, error) { return a.conflicts.Candidates(db, id) })
}

func (a *app) postPreview(w http.ResponseWriter, r *http.Request) {
	id, ok := conflictID(w, r)
	if !ok {
		return
	}
	var req struct {
		Target string `json:"target"`
	}
	if !decode(w, r, &req) {
		return
	}
	replyDB(a, w, func(db *store.DB) (*Transfer, error) { return a.conflicts.Preview(db, id, req.Target) })
}

// postResolve answers with the conflicts still pending, which the page redraws.
func (a *app) postResolve(w http.ResponseWriter, r *http.Request) {
	id, ok := conflictID(w, r)
	if !ok {
		return
	}
	var req struct {
		Resolution string `json:"resolution"`
		Target     string `json:"target"`
	}
	if !decode(w, r, &req) {
		return
	}
	replyDB(a, w, func(db *store.DB) ([]Conflict, error) {
		if err := a.conflicts.Resolve(db, id, req.Resolution, req.Target); err != nil {
			return nil, err
		}
		return readPendingConflicts(db.SQL())
	})
}

func conflictID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "identifiant de conflit invalide", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}
