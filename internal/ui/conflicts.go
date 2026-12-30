package ui

import (
	"net/http"
	"strconv"

	"github.com/Jersey276/create-metro-planner/internal/conflict"
	"github.com/Jersey276/create-metro-planner/internal/store"
)

func (a *app) getCandidates(w http.ResponseWriter, r *http.Request) {
	id, ok := conflictID(w, r)
	if !ok {
		return
	}
	replyDB(a, w, func(db *store.DB) ([]conflict.Candidate, error) { return conflict.Candidates(db, id) })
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
	replyDB(a, w, func(db *store.DB) (*conflict.Transfer, error) { return conflict.Preview(db, id, req.Target) })
}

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
	err := a.withDB(func(db *store.DB) error { return conflict.Resolve(db, id, req.Resolution, req.Target) })
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func conflictID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "identifiant de conflit invalide", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}
