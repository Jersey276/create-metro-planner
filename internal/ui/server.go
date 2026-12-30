package ui

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"

	"github.com/Jersey276/create-metro-planner/internal/store"
)

// web holds the interface assets, embedded in the executable so that a single
// file is enough to ship the tool.
//
//go:embed web
var web embed.FS

// Options is what the interface needs.
type Options struct {
	Projects  store.Folder
	Saves     Saves
	Conflicts Conflicts
	// Version est inscrite au journal des échanges.
	Version string
}

// Interface serves the pages and the API, to the window that shows them.
type Interface struct {
	mux *http.ServeMux
	app *app
}

// New prepares the interface. Nothing listens: the window calls ServeHTTP in memory.
func New(opts Options) (*Interface, error) {
	assets, err := fs.Sub(web, "web")
	if err != nil {
		return nil, fmt.Errorf("ressources embarquées illisibles : %w", err)
	}
	a := &app{folder: opts.Projects, saves: opts.Saves, conflicts: opts.Conflicts, version: opts.Version}
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(assets)))
	a.routes(mux)
	return &Interface{mux: mux, app: a}, nil
}

// ServeHTTP serves a page or an API call.
func (i *Interface) ServeHTTP(w http.ResponseWriter, r *http.Request) { i.mux.ServeHTTP(w, r) }

// OpenLatest opens the most recently modified project, if any.
func (i *Interface) OpenLatest() error { return i.app.openLatest() }

// Close releases the open project.
func (i *Interface) Close() { i.app.close() }
