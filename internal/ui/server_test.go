package ui

import (
	"flag"
	"io"
	"net/http"
	"strings"
	"testing"
)

// Vérifie que les ressources sont bien embarquées et servies. C'est le test qui
// aurait détecté le faux positif rencontré en F3 : un binaire qui compile mais
// ne sert rien.
func TestServerServesEmbeddedAssets(t *testing.T) {
	s, err := NewServer("127.0.0.1:0")
	if err != nil {
		t.Fatalf("NewServer : %v", err)
	}
	defer func() { _ = s.Close() }()
	// Serve rend une erreur dès que Close ferme l'écouteur : c'est le cas nominal
	// en fin de test, et elle n'est donc pas signalée.
	go func() { _ = s.Serve() }()

	resp, err := http.Get(s.URL())
	if err != nil {
		t.Fatalf("requête : %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("code HTTP = %d, attendu 200", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "Create Metro Planner") {
		t.Error("la page servie ne contient pas le titre attendu")
	}
}

// L'écoute doit rester locale : jamais 0.0.0.0.
func TestServerListensLocallyOnly(t *testing.T) {
	s, err := NewServer("127.0.0.1:0")
	if err != nil {
		t.Fatalf("NewServer : %v", err)
	}
	defer func() { _ = s.Close() }()

	if !strings.HasPrefix(s.Addr(), "127.0.0.1:") {
		t.Errorf("écoute sur %s, attendu une adresse locale", s.Addr())
	}
}

// OpenBrowser ne doit jamais faire échouer le démarrage : sur un agent sans
// navigateur, l'outil reste utilisable puisque l'URL est affichée.
//
// Ce test ouvre réellement le navigateur du système : il n'est donc pas joué
// par défaut, pour ne pas surgir pendant un « go test ./... ». Le lancer
// explicitement avec :
//
//	go test ./internal/ui -run TestOpenBrowser -browser
var runBrowserTest = flag.Bool("browser", false, "joue le test d'ouverture du navigateur")

func TestOpenBrowser(t *testing.T) {
	if !*runBrowserTest {
		t.Skip("ouvre le navigateur du système : passer -browser pour le jouer")
	}
	if err := OpenBrowser("http://127.0.0.1:1/"); err != nil {
		t.Errorf("OpenBrowser : %v", err)
	}
}
