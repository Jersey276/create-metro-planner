package exchange_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/exchange"
)

// La règle centrale du réimport : un fichier refusé ne laisse RIEN derrière lui.
// Sans cela, un joueur corrigeant son fichier retrouverait une base à moitié
// écrasée par sa tentative précédente.
func TestARejectedFileChangesNothing(t *testing.T) {
	db := newProject(t)
	seed(t, db)
	before := dumpEntered(t, db)

	// Valide en apparence — la première moitié s'écrirait sans encombre — mais
	// la seconde porte un type de gare que le schéma refuse.
	bad := &exchange.File{
		FormatVersion: exchange.FormatVersion,
		Networks:      []exchange.Network{{Name: "Nouveau"}},
		Stations:      []exchange.Station{{UUID: "gare-x", Type: "inexistant"}},
	}

	err := exchange.Apply(db.SQL(), bad, "mauvais.yaml", "test")
	if err == nil {
		t.Fatal("un fichier au type inconnu a été appliqué")
	}
	if !errors.Is(err, exchange.ErrRejected) {
		t.Errorf("erreur = %v, attendu ErrRejected", err)
	}
	if after := dumpEntered(t, db); after != before {
		t.Error("le refus a laissé des traces en base")
	}
}

// Toutes les anomalies sont rendues d'un coup : corriger un fichier à la main ne
// doit pas demander autant d'allers-retours qu'il y a de fautes.
func TestValidateReportsEveryIssueAtOnce(t *testing.T) {
	f := &exchange.File{
		FormatVersion: exchange.FormatVersion,
		Networks: []exchange.Network{{
			Name:  "Métro",
			Rules: []exchange.Rule{{Family: "inconnue", Key: "k", Severity: "fatale"}},
		}},
		Stations: []exchange.Station{{UUID: "", Type: "pas-un-type"}},
	}

	issues := exchange.Validate(f)
	if len(issues) < 4 {
		t.Fatalf("%d anomalies relevées, attendu au moins 4 : %+v", len(issues), issues)
	}
	// Chacune doit situer le problème dans le fichier, pas seulement le décrire.
	for _, i := range issues {
		if i.Location == "" {
			t.Errorf("anomalie sans emplacement : %q", i.Message)
		}
	}
	var hasFamily, hasSeverity, hasType bool
	for _, i := range issues {
		switch {
		case strings.Contains(i.Location, "famille"):
			hasFamily = true
		case strings.Contains(i.Location, "severite"):
			hasSeverity = true
		case strings.Contains(i.Location, "type_force"):
			hasType = true
		}
	}
	if !hasFamily || !hasSeverity || !hasType {
		t.Errorf("anomalies manquantes : famille=%v sévérité=%v type=%v", hasFamily, hasSeverity, hasType)
	}
}

// Une version de format inconnue est refusée avec un message clair, et non par
// une erreur de contrainte surgissant au milieu de l'écriture.
func TestAnUnknownFormatVersionIsRefused(t *testing.T) {
	db := newProject(t)
	seed(t, db)

	future := &exchange.File{FormatVersion: exchange.FormatVersion + 1}
	err := exchange.Apply(db.SQL(), future, "futur.yaml", "test")
	if err == nil {
		t.Fatal("une version de format inconnue a été acceptée")
	}
	if !errors.Is(err, exchange.ErrRejected) {
		t.Errorf("erreur = %v, attendu ErrRejected", err)
	}
	if got := rowCount(t, db, "saisi_network"); got == 0 {
		t.Error("le refus a vidé la base")
	}
}

// L'emplacement d'une erreur de syntaxe vient de la bibliothèque : ligne, colonne
// et extrait annoté. C'est ce qui rend un fichier corrigeable à la main.
func TestASyntaxErrorPointsAtTheLine(t *testing.T) {
	_, err := exchange.Parse([]byte("version_format: 1\nreseaux:\n  - nom: 12\n    couleur: [pas, une, couleur]\n"))
	if err == nil {
		t.Fatal("un YAML au type invalide a été accepté")
	}
	if !strings.Contains(err.Error(), "4") {
		t.Errorf("l'erreur ne situe pas la ligne fautive : %v", err)
	}
}

// Un champ inconnu est une faute de frappe, pas une extension : il est refusé.
func TestAnUnknownFieldIsRefused(t *testing.T) {
	_, err := exchange.Parse([]byte("version_format: 1\nreseaux:\n  - nomm: Métro\n"))
	if err == nil {
		t.Fatal("un champ inconnu a été accepté")
	}
	if !strings.Contains(err.Error(), "nomm") {
		t.Errorf("l'erreur ne nomme pas le champ fautif : %v", err)
	}
}

// Les valeurs acceptées par la validation sont exactement celles du schéma. Un
// écart dans un sens laisserait passer une valeur que SQLite refuse ; dans
// l'autre, il refuserait une valeur pourtant légitime.
func TestAllowedValuesMatchTheSchema(t *testing.T) {
	db := newProject(t)

	for column, allowed := range exchange.AllowedValues() {
		parts := strings.SplitN(column, ".", 2)
		table, field := parts[0], parts[1]

		var ddl string
		if err := db.SQL().QueryRow(
			`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&ddl); err != nil {
			t.Fatalf("schéma de %s : %v", table, err)
		}

		for _, v := range allowed {
			if !strings.Contains(ddl, "'"+v+"'") {
				t.Errorf("%s accepte %q, absent de la contrainte du schéma", column, v)
			}
		}
		// Et l'inverse : toute valeur du CHECK doit être acceptée.
		for _, v := range checkValues(t, ddl, field) {
			var known bool
			for _, a := range allowed {
				if a == v {
					known = true
					break
				}
			}
			if !known {
				t.Errorf("le schéma accepte %q pour %s, que la validation refuse", v, column)
			}
		}
	}
}

// checkValues extracts the quoted values of one column's CHECK constraint.
func checkValues(t *testing.T, ddl, field string) []string {
	t.Helper()
	at := strings.Index(ddl, field)
	if at < 0 {
		t.Fatalf("colonne %q absente du schéma", field)
	}
	rest := ddl[at:]
	open := strings.Index(rest, "IN (")
	if open < 0 {
		return nil
	}
	rest = rest[open+4:]
	close := strings.Index(rest, ")")
	if close < 0 {
		t.Fatalf("contrainte de %q non refermée", field)
	}

	var out []string
	for _, piece := range strings.Split(rest[:close], ",") {
		piece = strings.TrimSpace(strings.ReplaceAll(piece, "\n", " "))
		if len(piece) >= 2 && piece[0] == '\'' {
			out = append(out, strings.Trim(piece, "'"))
		}
	}
	return out
}

// Les doublons sont refusés partout où le schéma impose l'unicité : sans cela
// l'écriture échouerait sur une violation de contrainte, sans dire où.
func TestDuplicatesAreRefusedEverywhere(t *testing.T) {
	cases := []struct {
		what string
		file *exchange.File
		at   string
	}{
		{"deux réseaux de même nom", &exchange.File{
			FormatVersion: exchange.FormatVersion,
			Networks:      []exchange.Network{{Name: "Métro"}, {Name: "Métro"}},
		}, "reseaux[1].nom"},
		{"deux règles de même clé", &exchange.File{
			FormatVersion: exchange.FormatVersion,
			Networks: []exchange.Network{{Name: "Métro", Rules: []exchange.Rule{
				{Family: "station", Key: "k", Severity: "info"},
				{Family: "track", Key: "k", Severity: "info"},
			}}},
		}, "reseaux[0].regles[1].cle"},
		{"deux préfixes pour un type", &exchange.File{
			FormatVersion: exchange.FormatVersion,
			Prefixes: []exchange.Prefix{
				{Type: "commercial", Prefix: "G "}, {Type: "commercial", Prefix: "C "},
			},
		}, "prefixes[1].type"},
		{"deux groupes de même nom", &exchange.File{
			FormatVersion: exchange.FormatVersion,
			Groups:        []exchange.Group{{Name: "Châtelet"}, {Name: "Châtelet"}},
		}, "groupes_de_quais[1].nom"},
		{"un quai deux fois dans un groupe", &exchange.File{
			FormatVersion: exchange.FormatVersion,
			Groups: []exchange.Group{{Name: "Châtelet", Members: []exchange.Member{
				{UUID: "q"}, {UUID: "q"},
			}}},
		}, "groupes_de_quais[0].quais[1].uuid"},
		{"deux fois la même position de voiture", &exchange.File{
			FormatVersion: exchange.FormatVersion,
			Trains: []exchange.Train{{UUID: "r", Carriages: []exchange.Carriage{
				{Position: 0, Role: "passenger"}, {Position: 0, Role: "freight"},
			}}},
		}, "rames[0].voitures[1].position"},
		{"deux compositions de même signature", &exchange.File{
			FormatVersion: exchange.FormatVersion,
			Compos:        []exchange.Compo{{Signature: "s"}, {Signature: "s"}},
		}, "compositions[1].signature"},
		{"deux livrées de même nom", &exchange.File{
			FormatVersion: exchange.FormatVersion,
			Compos: []exchange.Compo{{Signature: "s", Liveries: []exchange.Livery{
				{Name: "Origine"}, {Name: "Origine"},
			}}},
		}, "compositions[0].livrees[1].nom"},
		{"deux rames de même UUID", &exchange.File{
			FormatVersion: exchange.FormatVersion,
			Trains:        []exchange.Train{{UUID: "r"}, {UUID: "r"}},
		}, "rames[1].uuid"},
		{"deux lignes de même UUID", &exchange.File{
			FormatVersion: exchange.FormatVersion,
			Lines:         []exchange.Line{{UUID: "l"}, {UUID: "l"}},
		}, "lignes[1].uuid"},
		{"deux fois la même gare forcée", &exchange.File{
			FormatVersion: exchange.FormatVersion,
			Stations: []exchange.Station{
				{UUID: "g", Type: "turnback"}, {UUID: "g", Type: "waypoint"},
			},
		}, "gares[1].uuid"},
	}

	for _, c := range cases {
		t.Run(c.what, func(t *testing.T) {
			issues := exchange.Validate(c.file)
			var found bool
			for _, i := range issues {
				if i.Location == c.at && i.Severity == "error" {
					found = true
				}
			}
			if !found {
				t.Errorf("aucune erreur en %s pour %s : %+v", c.at, c.what, issues)
			}
		})
	}
}

// Une gare listée deux fois dans un réseau est un avertissement, non une erreur :
// l'intention est sans ambiguïté, et l'écriture ignore le doublon.
func TestADuplicatedNetworkStationIsOnlyAWarning(t *testing.T) {
	f := &exchange.File{
		FormatVersion: exchange.FormatVersion,
		Networks:      []exchange.Network{{Name: "Métro", Stations: []string{"g", "g"}}},
	}

	issues := exchange.Validate(f)
	if exchange.Fatal(issues) {
		t.Errorf("le doublon de gare bloque le fichier : %+v", issues)
	}
	var warned bool
	for _, i := range issues {
		if i.Severity == "warning" && i.Location == "reseaux[0].gares[1]" {
			warned = true
		}
	}
	if !warned {
		t.Errorf("le doublon n'est pas signalé : %+v", issues)
	}

	db := newProject(t)
	if err := exchange.Apply(db.SQL(), f, "doublon.yaml", "test"); err != nil {
		t.Fatalf("Apply : %v", err)
	}
	if got := rowCount(t, db, "saisi_network_station"); got != 1 {
		t.Errorf("%d gares écrites pour un doublon, attendu 1", got)
	}
}

// Une couleur malformée est refusée aux trois endroits où le format l'attend.
// Le schéma documente #RRGGBB sans le contraindre : sans cette validation, une
// faute de frappe ne se verrait qu'à l'affichage.
func TestMalformedColoursAreRefused(t *testing.T) {
	cases := []struct {
		what string
		file *exchange.File
		at   string
	}{
		{"réseau", &exchange.File{
			FormatVersion: exchange.FormatVersion,
			Networks:      []exchange.Network{{Name: "M", Color: "rouge"}},
		}, "reseaux[0].couleur"},
		// Bonne longueur, mauvais alphabet : c'est le cas que la seule
		// vérification de longueur laisserait passer.
		{"ligne", &exchange.File{
			FormatVersion: exchange.FormatVersion,
			Lines:         []exchange.Line{{UUID: "l", Color: "#GGHHII"}},
		}, "lignes[0].couleur"},
		{"livrée", &exchange.File{
			FormatVersion: exchange.FormatVersion,
			Compos: []exchange.Compo{{Signature: "s", Liveries: []exchange.Livery{
				{Name: "Origine", Color: "#12345"},
			}}},
		}, "compositions[0].livrees[0].couleur"},
	}

	for _, c := range cases {
		t.Run(c.what, func(t *testing.T) {
			var found bool
			for _, i := range exchange.Validate(c.file) {
				if i.Location == c.at && i.Severity == "error" {
					found = true
				}
			}
			if !found {
				t.Errorf("couleur malformée acceptée sur %s", c.what)
			}
		})
	}
}

// Les couleurs valides passent, dans les deux casses, et une couleur absente
// n'est pas une faute : le champ est facultatif.
func TestValidColoursPass(t *testing.T) {
	for _, color := range []string{"#E2001A", "#e2001a", "#000000", "#FFFFFF", ""} {
		f := &exchange.File{
			FormatVersion: exchange.FormatVersion,
			Networks:      []exchange.Network{{Name: "M", Color: color}},
		}
		if issues := exchange.Validate(f); len(issues) != 0 {
			t.Errorf("couleur %q refusée : %+v", color, issues)
		}
	}
}
