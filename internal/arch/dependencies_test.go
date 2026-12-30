// Package arch vérifie les règles de dépendance entre modules.
//
// Ces règles sont la raison d'être de l'architecture (F2) : elles garantissent
// que l'interface est remplaçable et que la lecture seule tient. Les vérifier en
// CI évite qu'un import ajouté par commodité ne les défasse en silence.
package arch

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

const module = "github.com/Jersey276/create-metro-planner"

// deps returns every package pkg depends on, inside this module.
func deps(t *testing.T, pkg string) []string {
	t.Helper()
	out, err := exec.Command("go", "list", "-deps", pkg).Output()
	if err != nil {
		t.Fatalf("go list -deps %s : %v", pkg, err)
	}
	var internal []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if strings.HasPrefix(line, module) {
			internal = append(internal, line)
		}
	}
	return internal
}

// ui ne lit pas la sauvegarde : il lit le projet. C'est ce qui le rend
// remplaçable sans toucher au reste, et ce qui permit de différer le choix de
// sa technologie à F3.
func TestUIDoesNotReadSaves(t *testing.T) {
	for _, dep := range deps(t, module+"/internal/ui") {
		if strings.HasSuffix(dep, "/internal/nbt") || strings.Contains(dep, "/internal/reader") {
			t.Errorf("ui importe %s : l'interface ne doit jamais lire la sauvegarde", dep)
		}
	}
}

// model est le socle : il ne dépend d'aucun autre module interne, sinon le sens
// des dépendances s'inverse et le modèle cesse d'être un point de convergence.
func TestModelHasNoInternalDependency(t *testing.T) {
	for _, dep := range deps(t, module+"/internal/model") {
		if dep != module+"/internal/model" {
			t.Errorf("model importe %s : le socle ne doit dépendre de rien", dep)
		}
	}
}

// nbt ne dépend que de la bibliothèque standard : une dépendance externe sur un
// format Minecraft versionné serait un risque inutile (choix technique du lot 0).
func TestNBTHasNoInternalDependency(t *testing.T) {
	for _, dep := range deps(t, module+"/internal/nbt") {
		if dep != module+"/internal/nbt" {
			t.Errorf("nbt importe %s : le décodage doit rester autonome", dep)
		}
	}
}

// anvil ne connaît que le format de conteneur : les noms de champs de Create
// relèvent de reader, et laisser la dépendance s'inverser mêlerait les deux
// couches que F6 a séparées — le lecteur de région ne doit rien savoir des
// gares qu'on vient y chercher.
func TestAnvilKnowsNothingOfCreate(t *testing.T) {
	for _, dep := range deps(t, module+"/internal/anvil") {
		if strings.Contains(dep, "/internal/reader") || strings.Contains(dep, "/internal/model") {
			t.Errorf("anvil importe %s : le lecteur de format doit ignorer les mods", dep)
		}
	}
}

// analysis ne fait aucune entrée/sortie : des fonctions pures, testables sans
// sauvegarde ni base.
func TestAnalysisHasNoIO(t *testing.T) {
	for _, dep := range deps(t, module+"/internal/analysis") {
		if strings.Contains(dep, "/internal/store") || strings.Contains(dep, "/internal/reader") {
			t.Errorf("analysis importe %s : ce module ne doit faire aucune entrée/sortie", dep)
		}
	}
}

// Aucun paquet du module ne lie cgo, sur aucune des deux cibles livrées.
//
// La règle du CLAUDE.md existe pour garder la compilation croisée simple : le
// lot 0 a mesuré que Fyne ne compile sur aucune cible et que Wails échoue sur
// Linux. Le piège est qu'une liaison C peut compiler puis paniquer à
// l'exécution — mattn/go-sqlite3 le fait avec CGO_ENABLED=0.
//
// Le test porte sur tout le module, et non sur la seule commande : une
// dépendance peut entrer par un paquet interne avant que la commande ne s'en
// serve. C'est arrivé en F3 avec modernc.org/sqlite.
func TestNoPackageLinksCgo(t *testing.T) {
	for _, goos := range []string{"windows", "linux"} {
		cmd := exec.Command("go", "list", "-deps", "./...")
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS="+goos, "GOARCH=amd64")
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("go list -deps pour %s : %v", goos, err)
		}
		for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			if line == "runtime/cgo" {
				t.Errorf("%s : runtime/cgo est lié, la règle « pas de cgo » est enfreinte", goos)
			}
		}
	}
}

// exchange ne lit jamais la sauvegarde : il n'échange que des données saisies,
// et SQLite est sa seule source. S'il se mettait à lire une map, l'export
// cesserait d'être un miroir de ce que le joueur a saisi.
func TestExchangeDoesNotReadSaves(t *testing.T) {
	for _, dep := range deps(t, module+"/internal/exchange") {
		if strings.HasSuffix(dep, "/internal/nbt") ||
			strings.Contains(dep, "/internal/reader") ||
			strings.HasSuffix(dep, "/internal/anvil") {
			t.Errorf("exchange importe %s : l'échange ne porte que des données saisies", dep)
		}
	}
}

// conflict ne lit que la base du projet : ui l'importe pour trancher les
// conflits, et le ferait lire la sauvegarde s'il dépendait de sync ou de reader.
func TestConflictReadsOnlyTheProject(t *testing.T) {
	for _, dep := range deps(t, module+"/internal/conflict") {
		if strings.HasSuffix(dep, "/internal/sync") ||
			strings.HasSuffix(dep, "/internal/nbt") ||
			strings.Contains(dep, "/internal/reader") ||
			strings.HasSuffix(dep, "/internal/anvil") {
			t.Errorf("conflict importe %s : la résolution ne doit lire que le projet", dep)
		}
	}
}
