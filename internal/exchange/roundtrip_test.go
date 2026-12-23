package exchange_test

import (
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/exchange"
)

// Le test central de F8 : exporter puis réimporter doit rendre la base identique.
// Si une colonne est oubliée en chemin, c'est ici que ça se voit — et non à la
// première restauration après une perte de fichier.
func TestRoundTripIsFaithful(t *testing.T) {
	db := newProject(t)
	seed(t, db)

	before := map[string]int{}
	for _, table := range enteredTables {
		before[table] = rowCount(t, db, table)
		if before[table] == 0 {
			t.Fatalf("%s est vide : le jeu d'essai ne couvre pas cette table", table)
		}
	}
	dump := dumpEntered(t, db)

	f, err := exchange.Export(db.SQL())
	if err != nil {
		t.Fatalf("Export : %v", err)
	}
	data, err := exchange.Render(f)
	if err != nil {
		t.Fatalf("Render : %v", err)
	}

	// Relu depuis les octets, et non réutilisé tel quel : c'est le fichier qui
	// doit porter l'information, pas la structure restée en mémoire.
	back, err := exchange.Parse(data)
	if err != nil {
		t.Fatalf("Parse : %v", err)
	}
	if issues := exchange.Validate(back); len(issues) != 0 {
		t.Fatalf("un export de l'outil ne se valide pas lui-même : %+v", issues)
	}
	if err := exchange.Apply(db.SQL(), back, "essai.yaml", "test"); err != nil {
		t.Fatalf("Apply : %v", err)
	}

	for _, table := range enteredTables {
		if got := rowCount(t, db, table); got != before[table] {
			t.Errorf("%s : %d lignes après l'aller-retour, %d avant", table, got, before[table])
		}
	}
	if after := dumpEntered(t, db); after != dump {
		t.Errorf("le contenu a changé pendant l'aller-retour.\nAVANT :\n%s\nAPRÈS :\n%s", dump, after)
	}
}

// Deux exports du même état donnent les mêmes octets : le fichier est fait pour
// être suivi dans Git, où un ordre instable produirait des diffs fantômes.
func TestExportIsDeterministic(t *testing.T) {
	db := newProject(t)
	seed(t, db)

	first, err := exchange.Export(db.SQL())
	if err != nil {
		t.Fatalf("premier export : %v", err)
	}
	a, err := exchange.Render(first)
	if err != nil {
		t.Fatalf("premier rendu : %v", err)
	}
	second, err := exchange.Export(db.SQL())
	if err != nil {
		t.Fatalf("second export : %v", err)
	}
	b, err := exchange.Render(second)
	if err != nil {
		t.Fatalf("second rendu : %v", err)
	}

	if string(a) != string(b) {
		t.Error("deux exports du même état diffèrent")
	}
}

// Un fichier vide vide la base : c'est la conséquence assumée du remplacement
// total, sans quoi un réimport ne permettrait jamais de supprimer.
func TestAnEmptyFileClearsTheEnteredTables(t *testing.T) {
	db := newProject(t)
	seed(t, db)

	empty := &exchange.File{FormatVersion: exchange.FormatVersion}
	if err := exchange.Apply(db.SQL(), empty, "vide.yaml", "test"); err != nil {
		t.Fatalf("Apply : %v", err)
	}

	for _, table := range enteredTables {
		if got := rowCount(t, db, table); got != 0 {
			t.Errorf("%s : %d lignes après un fichier vide", table, got)
		}
	}
}
