// Commande metro-planner : outil de planification du réseau ferroviaire d'une
// map Minecraft utilisant le mod Create.
//
// L'outil ne modifie JAMAIS la map. Tout ce qu'il produit va dans un dossier de
// sortie.
package main

import (
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/Jersey276/create-metro-planner/internal/reader"
	"github.com/Jersey276/create-metro-planner/internal/store"
	"github.com/Jersey276/create-metro-planner/internal/ui"
	"github.com/Jersey276/create-metro-planner/internal/window"
)

// version est renseignée à la compilation :
//
//	go build -ldflags "-X main.version=1.2.3"
var version = "dev"

func main() {
	dir := flag.String("dir", defaultProjectsDir(), "dossier des projets, un fichier par map")
	savesDir := flag.String("saves", reader.DefaultSavesDir(), "dossier où chercher les sauvegardes Minecraft")
	showVersion := flag.Bool("version", false, "affiche la version et quitte")
	selftest := flag.Bool("selftest", false, "ouvre la fenêtre, vérifie que la page appelle l'API, puis quitte")
	flag.Parse()

	if *showVersion {
		fmt.Printf("metro-planner %s\n", version)
		return
	}

	opts := ui.Options{Projects: store.Folder{Dir: *dir}, Saves: saves{root: *savesDir}, Conflicts: conflicts{}, Version: version}
	if err := run(opts, *selftest); err != nil {
		fatal(err)
	}
}

// defaultProjectsDir sits next to the executable, so the tool and its projects move together.
func defaultProjectsDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "metro-planner"
	}
	return filepath.Join(filepath.Dir(exe), "metro-planner")
}

func run(opts ui.Options, selftest bool) error {
	iface, err := ui.New(opts)
	if err != nil {
		return err
	}
	defer iface.Close()

	if err := iface.OpenLatest(); err != nil {
		// Non fatal : le menu des projets permet d'en ouvrir un autre.
		fmt.Fprintf(os.Stderr, "dernier projet non rouvert : %v\n", err)
	}

	w := window.Options{Title: "Create Metro Planner", Width: 1280, Height: 860}
	var h http.Handler = iface
	var probe *pageProbe
	if selftest {
		probe = newPageProbe(iface)
		h, w.Close = probe, probe.done
	}
	if err := window.Run(w, h); err != nil {
		return err
	}
	if probe != nil && !probe.ok() {
		return errors.New("auto-test : la page n'a pas appelé l'API")
	}
	return nil
}

// pageProbe closes the window once the page has called the API, which it does
// as soon as it loads, or after a delay. It proves the binary really shows its page.
type pageProbe struct {
	next http.Handler
	done chan struct{}
	once sync.Once
	seen bool
}

func newPageProbe(next http.Handler) *pageProbe {
	p := &pageProbe{next: next, done: make(chan struct{})}
	time.AfterFunc(30*time.Second, func() { p.once.Do(func() { close(p.done) }) })
	return p
}

func (p *pageProbe) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.next.ServeHTTP(w, r)
	if r.URL.Path == "/api/state" {
		p.once.Do(func() { p.seen = true; close(p.done) })
	}
}

func (p *pageProbe) ok() bool {
	<-p.done
	return p.seen
}
