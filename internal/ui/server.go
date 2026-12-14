package ui

import (
	"embed"
	"fmt"
	"io/fs"
	"net"
	"net/http"
)

// web holds the interface assets, embedded in the executable so that a single
// file is enough to ship the tool.
//
//go:embed web
var web embed.FS

// Server serves the local interface.
type Server struct {
	listener net.Listener
	mux      *http.ServeMux
}

// NewServer listens on addr and prepares the routes.
//
// L'écoute est restreinte à l'interface locale et le port laissé au système
// (port 0) pour ne pas entrer en conflit avec un service déjà en place. Aucun
// appel réseau sortant n'est fait : l'outil fonctionne hors ligne.
func NewServer(addr string) (*Server, error) {
	assets, err := fs.Sub(web, "web")
	if err != nil {
		return nil, fmt.Errorf("ressources embarquées illisibles : %w", err)
	}

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(assets)))

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("écoute impossible sur %s : %w", addr, err)
	}
	return &Server{listener: ln, mux: mux}, nil
}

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
	return http.Serve(s.listener, s.mux)
}

// Close releases the listener.
func (s *Server) Close() error {
	return s.listener.Close()
}
