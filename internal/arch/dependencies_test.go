// Package arch vérifie les règles de dépendance entre modules.
//
// Ces règles sont la raison d'être de l'architecture (F2) : elles garantissent
// que l'interface est remplaçable et que la lecture seule tient. Les vérifier en
// CI évite qu'un import ajouté par commodité ne les défasse en silence.
package arch

import (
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

// analysis ne fait aucune entrée/sortie : des fonctions pures, testables sans
// sauvegarde ni base.
func TestAnalysisHasNoIO(t *testing.T) {
	for _, dep := range deps(t, module+"/internal/analysis") {
		if strings.Contains(dep, "/internal/store") || strings.Contains(dep, "/internal/reader") {
			t.Errorf("analysis importe %s : ce module ne doit faire aucune entrée/sortie", dep)
		}
	}
}
