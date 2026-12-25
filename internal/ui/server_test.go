package ui

import (
	"flag"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/store"
)

// start serves the interface on an ephemeral port until the test ends.
func start(t *testing.T, opts Options) *Server {
	t.Helper()
	if opts.Projects.Dir == "" {
		opts.Projects = store.Folder{Dir: t.TempDir()}
	}
	s, err := NewServer("127.0.0.1:0", opts)
	if err != nil {
		t.Fatalf("NewServer : %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	// Serve rend une erreur dès que Close ferme l'écouteur : c'est le cas nominal.
	go func() { _ = s.Serve() }()
	return s
}

// Un binaire peut compiler et ne rien servir si l'embarquement échoue.
func TestServerServesEmbeddedAssets(t *testing.T) {
	s := start(t, Options{})
	for _, path := range []string{"", "app.js", "style.css"} {
		resp, err := http.Get(s.URL() + path)
		if err != nil {
			t.Fatalf("GET /%s : %v", path, err)
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK || len(body) == 0 {
			t.Errorf("GET /%s : code %d, %d octets", path, resp.StatusCode, len(body))
		}
		if path == "" && !strings.Contains(string(body), "Create Metro Planner") {
			t.Error("la page servie ne contient pas le titre attendu")
		}
	}
}

// L'écoute doit rester locale : jamais 0.0.0.0.
func TestServerListensLocallyOnly(t *testing.T) {
	s := start(t, Options{})
	if !strings.HasPrefix(s.Addr(), "127.0.0.1:") {
		t.Errorf("écoute sur %s, attendu une adresse locale", s.Addr())
	}
}

// Une page d'un autre site, ou un nom de domaine qui pointerait sur
// 127.0.0.1, ne doit pas pouvoir piloter l'outil.
func TestServerRefusesForeignHostAndOrigin(t *testing.T) {
	s := start(t, Options{})
	cases := []struct {
		name, host, origin string
		want               int
	}{
		{"page de l'outil", "", "http://" + s.Addr(), http.StatusOK},
		{"localhost", "localhost:" + s.Addr()[strings.LastIndex(s.Addr(), ":")+1:], "", http.StatusOK},
		{"autre hôte", "piege.example:80", "", http.StatusForbidden},
		{"autre origine", "", "http://piege.example", http.StatusForbidden},
	}
	for _, c := range cases {
		req, _ := http.NewRequest(http.MethodGet, s.URL()+"api/state", nil)
		if c.host != "" {
			req.Host = c.host
		}
		if c.origin != "" {
			req.Header.Set("Origin", c.origin)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s : %v", c.name, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != c.want {
			t.Errorf("%s : code %d, attendu %d", c.name, resp.StatusCode, c.want)
		}
	}
}

// OpenBrowser ouvre réellement le navigateur du système : le test n'est joué
// qu'à la demande, avec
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
