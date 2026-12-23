package sync_test

import (
	"path/filepath"
	"testing"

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
