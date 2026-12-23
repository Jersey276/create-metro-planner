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

// L'ordre d'écriture couvre TOUTES les tables saisies du schéma, et dans l'ordre
// des clés étrangères. Une table ajoutée au schéma sans l'être ici échapperait au
// vidage comme à la réécriture : elle survivrait à un réimport censé tout
// remplacer, et ne sortirait jamais à l'export.
func TestEveryEnteredTableIsCovered(t *testing.T) {
	db := newProject(t)

	listed := map[string]bool{}
	for _, table := range exchange.EnteredWriteOrder() {
		listed[table] = true
	}

	rows, err := db.SQL().Query(
		`SELECT name FROM sqlite_master WHERE type = 'table' AND name LIKE 'saisi\_%' ESCAPE '\'
		  ORDER BY name`)
	if err != nil {
		t.Fatalf("lecture du schéma : %v", err)
	}
	defer func() { _ = rows.Close() }()

	var found int
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan : %v", err)
		}
		found++
		if !listed[name] {
			t.Errorf("%s existe au schéma mais n'est ni vidée ni réécrite", name)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("parcours : %v", err)
	}
	if found != len(exchange.EnteredWriteOrder()) {
		t.Errorf("%d tables saisies au schéma, %d dans l'ordre d'écriture",
			found, len(exchange.EnteredWriteOrder()))
	}
}

// L'ordre d'écriture suit les clés étrangères : écrire une règle avant son
// réseau échouerait, et vider dans l'autre sens aussi.
func TestEnteredWriteOrderFollowsForeignKeys(t *testing.T) {
	db := newProject(t)
	order := exchange.EnteredWriteOrder()
	rank := make(map[string]int, len(order))
	for i, table := range order {
		rank[table] = i
	}

	for i, table := range order {
		rows, err := db.SQL().Query(`SELECT "table" FROM pragma_foreign_key_list(?)`, table)
		if err != nil {
			t.Fatalf("clés étrangères de %s : %v", table, err)
		}
		for rows.Next() {
			var parent string
			if err := rows.Scan(&parent); err != nil {
				_ = rows.Close()
				t.Fatalf("scan : %v", err)
			}
			at, known := rank[parent]
			if !known {
				continue // table extraite, hors du périmètre de l'échange
			}
			if at >= i {
				t.Errorf("%s (rang %d) dépend de %s (rang %d) : écrite trop tôt",
					table, i, parent, at)
			}
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			t.Fatalf("parcours : %v", err)
		}
		_ = rows.Close()
	}
}
