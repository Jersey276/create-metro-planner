package ui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/store"
)

// start serves the interface through httptest, the way the window calls it in memory.
func start(t *testing.T, opts Options) *httptest.Server {
	t.Helper()
	if opts.Projects.Dir == "" {
		opts.Projects = store.Folder{Dir: t.TempDir()}
	}
	i, err := New(opts)
	if err != nil {
		t.Fatalf("New : %v", err)
	}
	s := httptest.NewServer(i)
	t.Cleanup(func() { s.Close(); i.Close() })
	return s
}

// Un binaire peut compiler et ne rien servir si l'embarquement échoue.
func TestInterfaceServesEmbeddedAssets(t *testing.T) {
	s := start(t, Options{})
	for _, path := range []string{"/", "/app.js", "/style.css"} {
		resp, err := http.Get(s.URL + path)
		if err != nil {
			t.Fatalf("GET %s : %v", path, err)
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK || len(body) == 0 {
			t.Errorf("GET %s : code %d, %d octets", path, resp.StatusCode, len(body))
		}
		if path == "/" && !strings.Contains(string(body), "Create Metro Planner") {
			t.Error("la page servie ne contient pas le titre attendu")
		}
	}
}
