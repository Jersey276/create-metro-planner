// Commande metro-planner : outil de planification du réseau ferroviaire d'une
// map Minecraft utilisant le mod Create.
//
// L'outil ne modifie JAMAIS la map. Tout ce qu'il produit va dans un dossier de
// sortie.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Jersey276/create-metro-planner/internal/reader"
	"github.com/Jersey276/create-metro-planner/internal/store"
	"github.com/Jersey276/create-metro-planner/internal/ui"
)

// version est renseignée à la compilation :
//
//	go build -ldflags "-X main.version=1.2.3"
var version = "dev"

func main() {
	addr := flag.String("addr", "127.0.0.1:0", "adresse d'écoute, toujours locale")
	dir := flag.String("dir", defaultProjectsDir(), "dossier des projets, un fichier par map")
	savesDir := flag.String("saves", reader.DefaultSavesDir(), "dossier où chercher les sauvegardes Minecraft")
	noBrowser := flag.Bool("no-browser", false, "ne pas ouvrir le navigateur au démarrage")
	showVersion := flag.Bool("version", false, "affiche la version et quitte")
	flag.Parse()

	if *showVersion {
		fmt.Printf("metro-planner %s\n", version)
		return
	}

	opts := ui.Options{Projects: store.Folder{Dir: *dir}, Saves: saves{root: *savesDir}}
	if err := run(*addr, opts, !*noBrowser); err != nil {
		fmt.Fprintf(os.Stderr, "metro-planner : %v\n", err)
		os.Exit(1)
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

func run(addr string, opts ui.Options, openBrowser bool) error {
	server, err := ui.NewServer(addr, opts)
	if err != nil {
		return err
	}
	// L'erreur de fermeture est sans recours ici : la fonction rend déjà la main
	// et le processus s'arrête juste après.
	defer func() { _ = server.Close() }()

	if err := server.OpenLatest(); err != nil {
		// Non fatal : le menu des projets permet d'en ouvrir un autre.
		fmt.Fprintf(os.Stderr, "dernier projet non rouvert : %v\n", err)
	}

	// L'URL est affichée dans tous les cas : c'est le seul moyen fiable de la
	// connaître quand le port est attribué par le système, et le recours si
	// l'ouverture automatique échoue.
	fmt.Printf("Interface disponible sur %s\n", server.URL())
	fmt.Printf("Projets dans %s\n", opts.Projects.Dir)

	if openBrowser {
		if err := ui.OpenBrowser(server.URL()); err != nil {
			// Volontairement non fatal : l'outil reste utilisable à la main.
			fmt.Fprintf(os.Stderr, "navigateur non ouvert (%v) — ouvrez l'adresse ci-dessus\n", err)
		}
	}

	return server.Serve()
}
