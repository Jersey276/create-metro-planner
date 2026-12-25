package ui

import (
	"embed"
	"fmt"
	"io/fs"
	"net"
	"net/http"

	"github.com/Jersey276/create-metro-planner/internal/store"
)

// web holds the interface assets, embedded in the executable so that a single
// file is enough to ship the tool.
//
//go:embed web
var web embed.FS

// Options is what the server needs beyond its address.
type Options struct {
	Projects store.Folder
	Saves    Saves
}

// Server serves the local interface.
type Server struct {
	listener net.Listener
	handler  http.Handler
	app      *app
}

// NewServer listens on addr and prepares the routes.
//
// L'écoute est restreinte à l'interface locale et le port laissé au système
// (port 0) pour ne pas entrer en conflit avec un service déjà en place. Aucun
// appel réseau sortant n'est fait : l'outil fonctionne hors ligne.
func NewServer(addr string, opts Options) (*Server, error) {
	assets, err := fs.Sub(web, "web")
	if err != nil {
		return nil, fmt.Errorf("ressources embarquées illisibles : %w", err)
	}

	a := &app{folder: opts.Projects, saves: opts.Saves}
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(assets)))
	a.routes(mux)

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("écoute impossible sur %s : %w", addr, err)
	}
	return &Server{listener: ln, handler: localOnly(ln.Addr(), mux), app: a}, nil
}

// OpenLatest opens the most recently modified project, if any.
func (s *Server) OpenLatest() error { return s.app.openLatest() }

// Addr returns the address the server listens on, port included.
func (s *Server) Addr() string {
	return s.listener.Addr().String()
}

// URL returns the address to open in a browser.
func (s *Server) URL() string {
	return "http://" + s.Addr() + "/"
}

// Serve blocks, serving requests until the listener is closed.
func (s *Server) Serve() error {
	return http.Serve(s.listener, s.handler)
}

// Close releases the listener and the open project.
func (s *Server) Close() error {
	err := s.listener.Close()
	s.app.close()
	return err
}

// localOnly refuses requests addressed to another host, or sent by another site.
//
// L'écoute sur 127.0.0.1 ne suffit pas : une page ouverte dans le même
// navigateur peut viser ce port, directement ou par un nom de domaine qui y
// pointe. Vérifier Host et Origin coûte deux comparaisons et ferme ces deux
// voies, sans aller jusqu'au jeton de session.
func localOnly(addr net.Addr, next http.Handler) http.Handler {
	_, port, _ := net.SplitHostPort(addr.String())
	hosts := map[string]bool{"127.0.0.1:" + port: true, "localhost:" + port: true}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !hosts[r.Host] {
			http.Error(w, "hôte refusé", http.StatusForbidden)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" && origin != "http://"+r.Host {
			http.Error(w, "origine refusée", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
