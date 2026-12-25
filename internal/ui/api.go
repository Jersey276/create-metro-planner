package ui

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"strconv"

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
	var req struct {
		Path string `json:"path"`
	}
	if !decode(w, r, &req) {
		return
	}
	mods, err := a.saves.Inspect(req.Path)
	if err != nil {
		fail(w, err)
		return
	}
	in := Inspection{Project: projectName(req.Path), Mods: toMods(mods)}
	if path, err := a.folder.Path(in.Project); err == nil {
		in.Exists = fileExists(path)
	}
	reply(w, in)
}

func (a *app) postImport(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path string `json:"path"`
	}
	if !decode(w, r, &req) {
		return
	}
	id, err := a.importSave(req.Path)
	if err != nil {
		fail(w, err)
		return
	}
	a.report(w, id)
}

func (a *app) getSummary(w http.ResponseWriter, _ *http.Request) {
	var s *Summary
	err := a.withDB(func(db *store.DB) (err error) {
		s, err = readSummary(db.SQL(), a.current)
		return err
	})
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, s)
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
	var rep *Report
	err := a.withDB(func(db *store.DB) (err error) {
		rep, err = readReport(db.SQL(), id)
		return err
	})
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, rep)
}

func toMods(ms []model.Mod) []Mod {
	out := make([]Mod, 0, len(ms))
	for _, m := range ms {
		out = append(out, newMod(m.ID, m.Version, string(m.State), m.Evidence))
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

// fail answers an error with its message, which the page shows as is.
func fail(w http.ResponseWriter, err error) {
	code := http.StatusInternalServerError
	switch {
	case errors.Is(err, errBusy):
		code = http.StatusConflict
	case errors.Is(err, errNoProject), errors.Is(err, errNoImport), errors.Is(err, fs.ErrNotExist):
		code = http.StatusNotFound
	case errors.Is(err, store.ErrBadProjectName):
		code = http.StatusBadRequest
	}
	http.Error(w, err.Error(), code)
}
