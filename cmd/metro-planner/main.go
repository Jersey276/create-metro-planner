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

	"github.com/Jersey276/create-metro-planner/internal/ui"
)

// version est renseignée à la compilation :
//
//	go build -ldflags "-X main.version=1.2.3"
var version = "dev"

func main() {
	addr := flag.String("addr", "127.0.0.1:0", "adresse d'écoute, toujours locale")
	noBrowser := flag.Bool("no-browser", false, "ne pas ouvrir le navigateur au démarrage")
	showVersion := flag.Bool("version", false, "affiche la version et quitte")
	flag.Parse()

	if *showVersion {
		fmt.Printf("metro-planner %s\n", version)
		return
	}

	if err := run(*addr, !*noBrowser); err != nil {
		fmt.Fprintf(os.Stderr, "metro-planner : %v\n", err)
		os.Exit(1)
	}
}

func run(addr string, openBrowser bool) error {
	server, err := ui.NewServer(addr)
	if err != nil {
		return err
	}
	// L'erreur de fermeture est sans recours ici : la fonction rend déjà la main
	// et le processus s'arrête juste après.
	defer func() { _ = server.Close() }()

	// L'URL est affichée dans tous les cas : c'est le seul moyen fiable de la
	// connaître quand le port est attribué par le système, et le recours si
	// l'ouverture automatique échoue.
	fmt.Printf("Interface disponible sur %s\n", server.URL())

	if openBrowser {
		if err := ui.OpenBrowser(server.URL()); err != nil {
			// Volontairement non fatal : l'outil reste utilisable à la main.
			fmt.Fprintf(os.Stderr, "navigateur non ouvert (%v) — ouvrez l'adresse ci-dessus\n", err)
		}
	}

	return server.Serve()
}
