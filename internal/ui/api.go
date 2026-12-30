package ui

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"strconv"

	"github.com/Jersey276/create-metro-planner/internal/conflict"
	"github.com/Jersey276/create-metro-planner/internal/exchange"
	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/store"
)

func (a *app) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/state", a.getState)
	mux.HandleFunc("POST /api/project", a.postProject)
	mux.HandleFunc("GET /api/saves", a.getSaves)
	mux.HandleFunc("POST /api/inspect", a.postInspect)
	mux.HandleFunc("POST /api/import", a.postImport)
	mux.HandleFunc("GET /api/summary", a.getSummary)
	mux.HandleFunc("GET /api/report", a.getReport)
	mux.HandleFunc("GET /api/exchange", a.getExchange)
	mux.HandleFunc("POST /api/export", a.postExport)
	mux.HandleFunc("POST /api/reimport/check", a.postReimportCheck)
	mux.HandleFunc("POST /api/reimport", a.postReimport)
	mux.HandleFunc("GET /api/conflicts/{id}/candidates", a.getCandidates)
	mux.HandleFunc("POST /api/conflicts/{id}/preview", a.postPreview)
	mux.HandleFunc("POST /api/conflicts/{id}/resolve", a.postResolve)
}

// State is the header's content: the project folder and the open project.
type State struct {
	Folder   string   `json:"folder"`
	Current  string   `json:"current"`
	Projects []string `json:"projects"`
}

func (a *app) getState(w http.ResponseWriter, _ *http.Request) {
	list, err := a.folder.List()
	if err != nil {
		fail(w, err)
		return
	}
	s := State{Folder: a.folder.Dir, Projects: []string{}}
	for _, p := range list {
		s.Projects = append(s.Projects, p.Name)
	}
	a.mu.Lock()
	s.Current = a.current
	a.mu.Unlock()
	reply(w, s)
}

func (a *app) postProject(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if !decode(w, r, &req) {
		return
	}
	if err := a.open(req.Name); err != nil {
		fail(w, err)
		return
	}
	a.getState(w, r)
}

func (a *app) getSaves(w http.ResponseWriter, _ *http.Request) {
	saves, err := a.saves.Find()
	if err != nil {
		fail(w, err)
		return
	}
	if saves == nil {
		saves = []SaveDir{}
	}
	reply(w, struct {
		Root  string    `json:"root"`
		Saves []SaveDir `json:"saves"`
	}{a.saves.Root(), saves})
}

// Inspection is the pre-import check of a save.
type Inspection struct {
	Project string `json:"project"`
	Exists  bool   `json:"exists"`
	Mods    []Mod  `json:"mods"`
}

func (a *app) postInspect(w http.ResponseWriter, r *http.Request) {
	path, ok := decodePath(w, r)
	if !ok {
		return
	}
	mods, err := a.saves.Inspect(path)
	if err != nil {
		fail(w, err)
		return
	}
	name := store.ProjectName(path)
	reply(w, Inspection{Project: name, Exists: a.folder.Exists(name), Mods: toMods(mods)})
}

func (a *app) postImport(w http.ResponseWriter, r *http.Request) {
	path, ok := decodePath(w, r)
	if !ok {
		return
	}
	id, err := a.importSave(path)
	if err != nil {
		fail(w, err)
		return
	}
	a.report(w, id)
}

func (a *app) getSummary(w http.ResponseWriter, _ *http.Request) {
	replyDB(a, w, func(db *store.DB) (*Summary, error) { return readSummary(db.SQL(), a.current) })
}

func (a *app) getReport(w http.ResponseWriter, r *http.Request) {
	var id int64
	if v := r.URL.Query().Get("id"); v != "" {
		var err error
		if id, err = strconv.ParseInt(v, 10, 64); err != nil {
			http.Error(w, "identifiant d'import invalide", http.StatusBadRequest)
			return
		}
	}
	a.report(w, id)
}

func (a *app) report(w http.ResponseWriter, id int64) {
	replyDB(a, w, func(db *store.DB) (*Report, error) { return readReport(db.SQL(), id) })
}

// replyDB answers with what f reads from the open project.
func replyDB[T any](a *app, w http.ResponseWriter, f func(*store.DB) (T, error)) {
	var v T
	err := a.withDB(func(db *store.DB) (err error) {
		v, err = f(db)
		return err
	})
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, v)
}

func toMods(ms []model.Mod) []Mod {
	out := make([]Mod, 0, len(ms))
	for _, m := range ms {
		out = append(out, newMod(m))
	}
	return out
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(v); err != nil {
		http.Error(w, "requête illisible : "+err.Error(), http.StatusBadRequest)
		return false
	}
	return true
}

// decodePath reads the save path of an inspect or import request.
func decodePath(w http.ResponseWriter, r *http.Request) (string, bool) {
	var req struct {
		Path string `json:"path"`
	}
	ok := decode(w, r, &req)
	return req.Path, ok
}

// fail answers an error with its message, which the page shows as is.
func fail(w http.ResponseWriter, err error) {
	code := http.StatusInternalServerError
	switch {
	case errors.Is(err, errBusy), errors.Is(err, errStale), errors.Is(err, conflict.ErrSettled):
		code = http.StatusConflict
	case errors.Is(err, errNoProject), errors.Is(err, errNoImport), errors.Is(err, errNoExchange), errors.Is(err, conflict.ErrNoConflict),
		errors.Is(err, fs.ErrNotExist):
		code = http.StatusNotFound
	case errors.Is(err, errEdited):
		code = http.StatusPreconditionFailed
	case errors.Is(err, store.ErrBadProjectName), errors.Is(err, conflict.ErrBadResolution):
		code = http.StatusBadRequest
	case errors.Is(err, exchange.ErrRejected):
		code = http.StatusUnprocessableEntity
	}
	http.Error(w, err.Error(), code)
}
