package window

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"runtime/debug"
)

// Options describes the window.
type Options struct {
	Title         string
	Width, Height int
	// Close ferme la fenêtre quand il est fermé ; nil si seul l'utilisateur la ferme.
	Close <-chan struct{}
}

// ErrWebKitMissing is returned on Linux when GTK 3 or WebKit2GTK 4.1 cannot be loaded.
var ErrWebKitMissing = errors.New(`WebKit2GTK 4.1 est introuvable : l'interface ne peut pas s'ouvrir.
Installez-le, puis relancez metro-planner :
  Debian, Ubuntu : sudo apt install libwebkit2gtk-4.1-0
  Fedora         : sudo dnf install webkit2gtk4.1
  Arch           : sudo pacman -S webkit2gtk-4.1`)

// ErrNoDisplay is returned on Linux when no graphical display is available.
var ErrNoDisplay = errors.New("aucun affichage graphique : la fenêtre ne peut pas s'ouvrir (DISPLAY et WAYLAND_DISPLAY absents ?)")

// ErrWebKitTooOld is returned on Linux when WebKit2GTK or GLib lacks a function the window needs.
var ErrWebKitTooOld = errors.New("WebKit2GTK 4.1 est trop ancien : la version 2.40 ou plus récente est nécessaire, avec GLib 2.68")

// recovering turns a handler's panic into a 500. The window calls the handler
// in memory, and neither Wails nor the Linux bridge recovers: a panic would
// close the application.
func recovering(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				log.Printf("panique sur %s %s : %v\n%s", r.Method, r.URL.Path, v, debug.Stack())
				http.Error(w, fmt.Sprintf("erreur interne : %v", v), http.StatusInternalServerError)
			}
		}()
		h.ServeHTTP(w, r)
	})
}
