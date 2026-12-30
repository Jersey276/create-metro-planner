package sync_test

import (
	"path/filepath"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/store"
	sync "github.com/Jersey276/create-metro-planner/internal/sync"
)

func newProject(t *testing.T) *store.DB {
	t.Helper()
	db, err := store.Create(filepath.Join(t.TempDir(), "projet.cmp"))
	if err != nil {
		t.Fatalf("store.Create : %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("Close : %v", err)
		}
	})
	return db
}

// La liste des tables à reconstruire est écrite à la main : ce test la confronte
// au schéma APPLIQUÉ, seule source qui fasse foi. Une table extrait_* ajoutée au
// schéma sans être listée ici survivrait à un réimport avec des données périmées.
func TestExtractedTablesMatchTheSchema(t *testing.T) {
	db := newProject(t)
	rows, err := db.SQL().Query(
		`SELECT name FROM sqlite_master WHERE type = 'table' AND name LIKE 'extrait\_%' ESCAPE '\'`)
	if err != nil {
		t.Fatalf("lecture du schéma : %v", err)
	}
	defer func() { _ = rows.Close() }()

	inSchema := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan : %v", err)
		}
		inSchema[name] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("parcours : %v", err)
	}
	if len(inSchema) == 0 {
		t.Fatal("aucune table extrait_* : le test ne vérifie rien")
	}

	listed := map[string]bool{}
	for _, name := range sync.ExtractedTables() {
		if listed[name] {
			t.Errorf("%s listée deux fois", name)
		}
		listed[name] = true
		if !inSchema[name] {
			t.Errorf("%s listée mais absente du schéma", name)
		}
	}
	for name := range inSchema {
		if !listed[name] {
			t.Errorf("%s dans le schéma mais jamais reconstruite : un réimport "+
				"y laisserait les données de l'import précédent", name)
		}
	}
}

// L'ordre est celui des clés étrangères, et le schéma le dit : une table ne doit
// jamais précéder celle dont elle dépend. Le vérifier ici évite de découvrir
// l'inversion par une contrainte violée au premier import réel.
func TestExtractedTablesAreOrderedByDependency(t *testing.T) {
	db := newProject(t)

	rank := map[string]int{}
	for i, name := range sync.ExtractedTables() {
		rank[name] = i
	}
	for _, child := range sync.ExtractedTables() {
		rows, err := db.SQL().Query(`SELECT "table" FROM pragma_foreign_key_list(?)`, child)
		if err != nil {
			t.Fatalf("clés étrangères de %s : %v", child, err)
		}
		var parents []string
		for rows.Next() {
			var parent string
			if err := rows.Scan(&parent); err != nil {
				t.Fatalf("scan : %v", err)
			}
			parents = append(parents, parent)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("parcours : %v", err)
		}
		_ = rows.Close()

		for _, parent := range parents {
			if parent == child {
				continue // auto-référence, sans effet sur l'ordre
			}
			if rank[parent] > rank[child] {
				t.Errorf("%s (rang %d) dépend de %s (rang %d) : le remplissage "+
					"violerait la clé étrangère", child, rank[child], parent, rank[parent])
			}
		}
	}
}

// Les tables des remplisseurs sont un sous-ensemble ordonné de la liste de
// vidage. Deux tables n'ont pas de remplisseur et c'est voulu — elles restent
// vides à l'issue du lot 1 — mais l'inverse serait un défaut : un remplisseur
// écrirait dans une table que le vidage ignore, et l'import accumulerait.
func TestEveryFillerTableIsCleared(t *testing.T) {
	cleared := sync.ExtractedTables()
	rank := make(map[string]int, len(cleared))
	for i, table := range cleared {
		rank[table] = i
	}

	last := -1
	for _, table := range sync.FillerTables() {
		i, listed := rank[table]
		if !listed {
			t.Errorf("%s a un remplisseur mais n'est jamais vidée", table)
			continue
		}
		if i <= last {
			t.Errorf("%s est remplie hors de l'ordre des clés étrangères", table)
		}
		last = i
	}
}

// Toute table préservée qui dépend de extrait_train en ON DELETE CASCADE doit
// figurer dans cascadeFromTrains : l'extracteur de trains tourne toujours, et
// sans mise de côté le vidage de sa table emporterait les lignes préservées.
// Le schéma est la source, cette liste n'en est qu'un reflet.
func TestEveryPreservedCascadeIsStashed(t *testing.T) {
	db := newProject(t)
	stashed := map[string]bool{}
	for _, table := range sync.CascadeFromTrains() {
		stashed[table] = true
	}

	for _, table := range sync.PreservedTables(model.ModNavigator) {
		rows, err := db.SQL().Query(
			`SELECT "table", on_delete FROM pragma_foreign_key_list(?)`, table)
		if err != nil {
			t.Fatalf("clés étrangères de %s : %v", table, err)
		}
		var cascades bool
		for rows.Next() {
			var parent, onDelete string
			if err := rows.Scan(&parent, &onDelete); err != nil {
				_ = rows.Close()
				t.Fatalf("scan : %v", err)
			}
			if parent == "extrait_train" && onDelete == "CASCADE" {
				cascades = true
			}
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			t.Fatalf("parcours : %v", err)
		}
		_ = rows.Close()

		if cascades && !stashed[table] {
			t.Errorf("%s est préservée et cascade depuis extrait_train, mais n'est pas mise de côté", table)
		}
		if !cascades && stashed[table] {
			t.Errorf("%s est mise de côté sans cascader depuis extrait_train", table)
		}
	}
}

func rebuild(t *testing.T, db *store.DB, w *model.World) {
	t.Helper()
	tx, err := db.SQL().Begin()
	if err != nil {
		t.Fatalf("Begin : %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := sync.RebuildExtracted(tx, w); err != nil {
		t.Fatalf("RebuildExtracted : %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit : %v", err)
	}
}
