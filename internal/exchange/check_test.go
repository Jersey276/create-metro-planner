package exchange_test

import (
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/exchange"
)

// R-28 : un fichier cassé à la main doit dire où le corriger, en ligne et en
// colonne, et pas seulement par un chemin que le joueur devrait recompter.
func TestCheckPlacesEachIssue(t *testing.T) {
	data := []byte(`version_format: 1
reseaux:
  - nom: Métro
    couleur: rouge
  - couleur: "#112233"
lignes:
  - uuid: l1
    couleur: "#GGHHII"
`)
	_, issues := exchange.Check(data)
	want := map[string][2]int{
		"reseaux[0].couleur": {4, 14},
		// Le nom manque : l'anomalie se place sur le réseau qui l'omet.
		"reseaux[1].nom":    {5, 5},
		"lignes[0].couleur": {8, 14},
	}
	for _, i := range issues {
		at, ok := want[i.Location]
		if !ok {
			continue
		}
		if i.Line != at[0] || i.Column != at[1] {
			t.Errorf("%s : ligne %d colonne %d, attendu %d:%d", i.Location, i.Line, i.Column, at[0], at[1])
		}
		delete(want, i.Location)
	}
	for loc := range want {
		t.Errorf("anomalie %s non relevée (%+v)", loc, issues)
	}
}

func TestCheckPlacesAnUnknownField(t *testing.T) {
	f, issues := exchange.Check([]byte("version_format: 1\nreseaux:\n  - nomm: Métro\n"))
	if f != nil || len(issues) != 1 {
		t.Fatalf("fichier %v, anomalies %+v ; attendu un refus de lecture", f, issues)
	}
	if issues[0].Line != 3 || issues[0].Column == 0 {
		t.Errorf("champ inconnu placé en %d:%d, attendu ligne 3", issues[0].Line, issues[0].Column)
	}
}
