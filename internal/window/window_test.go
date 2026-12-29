package window

import (
	"flag"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

// Ouvre une vraie fenêtre : joué à la demande, et en CI sous un écran virtuel.
//
//	go test ./internal/window -window              (Linux : xvfb-run devant)
//	go test -tags desktop,production ./internal/window -window   (Windows)
var openWindow = flag.Bool("window", false, "ouvre une vraie fenêtre")

// La page envoie un POST avec un corps à un gestionnaire lent, comme un
// import, et la fenêtre doit lui rendre la réponse intacte.
func TestWindowRoundTrip(t *testing.T) {
	if !*openWindow {
		t.Skip("ouvre une fenêtre : passer -window pour le jouer")
	}
	const page = `<!doctype html><body><script>
fetch("/echo", {method: "POST", body: "corps é"}).then(r => r.text())
  .then(t => fetch("/result", {method: "POST", body: t}));
</script></body>`

	done := make(chan struct{})
	var got string
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, page)
	})
	mux.HandleFunc("POST /echo", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
		b, _ := io.ReadAll(r.Body)
		_, _ = w.Write([]byte(strings.ToUpper(string(b))))
	})
	mux.HandleFunc("POST /result", func(_ http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = string(b)
		close(done)
	})

	closeWin := make(chan struct{})
	go func() {
		select {
		case <-done:
		case <-time.After(30 * time.Second):
		}
		close(closeWin)
	}()
	if err := runOnMain(Options{Title: "test", Width: 400, Height: 300, Close: closeWin}, mux); err != nil {
		t.Fatalf("Run : %v", err)
	}
	if got != "CORPS É" {
		t.Errorf("réponse reçue par la page = %q, attendu %q", got, "CORPS É")
	}
}

// GTK n'accepte que le fil principal, où la goroutine de TestMain est attachée ;
// les tests, qui tournent ailleurs, lui confient l'ouverture de la fenêtre.
var onMain = make(chan func())

func TestMain(m *testing.M) {
	go func() { os.Exit(m.Run()) }()
	for f := range onMain {
		f()
	}
}

func runOnMain(opts Options, h http.Handler) error {
	errc := make(chan error)
	onMain <- func() { errc <- Run(opts, h) }
	return <-errc
}
