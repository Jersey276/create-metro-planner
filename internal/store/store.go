package store

import (
	"database/sql"
	_ "embed"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite" // pilote SQLite en Go pur, sans cgo
)

// schemaSQL holds the project file's schema, embedded so the executable stays
// self-contained.
//
// Le fichier vit dans ce paquet parce que go:embed ne peut pas remonter hors du
// dossier de son paquet, et que l'exécutable doit porter son schéma — même
// principe que les ressources de l'interface web (décision D-02 du lot 0).
//
//go:embed schema.sql
var schemaSQL string

// Schema returns the SQL that builds an empty project file.
//
// Exposé pour que la recette puisse comparer le schéma appliqué à sa source
// sans rouvrir le fichier.
func Schema() string { return schemaSQL }

// DB is a project file: one per map.
type DB struct {
	sql *sql.DB
}

// Create builds a new project file at path and applies the schema.
//
// Le fichier ne doit pas déjà exister : écraser un projet ferait perdre les
// données saisies, que rien ne régénère. L'appelant qui veut repartir de zéro
// supprime d'abord, explicitement.
func Create(path string) (*DB, error) {
	db, err := createWith(path, schemaSQL)
	if err != nil {
		return nil, err
	}
	return db, nil
}

// createWith builds the project file and applies ddl.
//
// Le schéma est un paramètre pour que la recette puisse éprouver le nettoyage
// après échec sans toucher au schéma embarqué : c'est le seul moyen de
// provoquer la panne tout en laissant le nettoyage au code testé.
func createWith(path, ddl string) (*DB, error) {
	if _, err := os.Stat(path); err == nil {
		return nil, fmt.Errorf("store: %s existe déjà", path)
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("store: %s : %w", path, err)
	}

	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("store: création de %s : %w", dir, err)
		}
	}

	db, err := open(path)
	if err != nil {
		return nil, err
	}
	if err := db.applySchema(ddl); err != nil {
		_ = db.Close()
		// Le fichier à moitié construit n'a aucune valeur et tromperait le
		// prochain appel de Create, qui le verrait comme un projet existant.
		_ = os.Remove(path)
		return nil, err
	}
	return db, nil
}

// applySchema runs the whole schema as one transaction.
//
// Un schéma appliqué à moitié n'a aucun sens : soit le projet est utilisable,
// soit il n'existe pas. La transaction le garantit, et accessoirement SQLite n'a
// plus qu'une écriture synchrone à faire au lieu de 48 — mesuré le 16/12/2026,
// 213 ms sans transaction contre 12,5 ms avec.
//
// Le SQL est passé en argument plutôt que lu dans schemaSQL, pour que la recette
// puisse éprouver le nettoyage après échec avec un schéma volontairement fautif.
func (db *DB) applySchema(ddl string) error {
	tx, err := db.sql.Begin()
	if err != nil {
		return fmt.Errorf("store: ouverture de la transaction : %w", err)
	}
	defer func() { _ = tx.Rollback() }() // sans effet après un Commit réussi

	if _, err := tx.Exec(ddl); err != nil {
		return fmt.Errorf("store: application du schéma : %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: validation du schéma : %w", err)
	}
	return nil
}

// Open opens an existing project file.
func Open(path string) (*DB, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("store: %s : %w", path, err)
	}
	return open(path)
}

// open connects to path with the pragmas the schema relies on.
func open(path string) (*DB, error) {
	s, err := sql.Open("sqlite", dsn(path))
	if err != nil {
		return nil, fmt.Errorf("store: ouverture de %s : %w", path, err)
	}
	// sql.Open ne contacte pas la base : sans ce Ping, une erreur de chemin ne
	// se manifesterait qu'à la première requête, loin de sa cause.
	if err := s.Ping(); err != nil {
		_ = s.Close()
		return nil, fmt.Errorf("store: ouverture de %s : %w", path, err)
	}
	return &DB{sql: s}, nil
}

// dsn builds the connection string, pragmas included.
//
// foreign_keys doit être demandé ici, dans le DSN, et non par un PRAGMA après
// coup : database/sql tient un pool, et un PRAGMA exécuté une fois ne vaut que
// pour la connexion qui l'a reçu. Mesuré le 16/12/2026 — sans ce réglage, trois
// connexions sur quatre ont foreign_keys = 0, et les 27 clés étrangères du
// schéma ne protègent plus rien dès que deux requêtes sont en vol. Le pilote
// rejoue les pragmas du DSN sur chaque nouvelle connexion.
func dsn(path string) string {
	return "file:" + url.PathEscape(path) +
		"?_pragma=foreign_keys(1)" +
		"&_pragma=busy_timeout(5000)"
}

// Close releases the project file.
func (db *DB) Close() error {
	if err := db.sql.Close(); err != nil {
		return fmt.Errorf("store: fermeture : %w", err)
	}
	return nil
}

// SQL exposes the underlying handle for the extractors to come.
//
// Les extracteurs du lot 1 écrivent chacun dans leurs tables ; leur donner le
// handle évite de deviner dès maintenant les méthodes dont ils auront besoin.
func (db *DB) SQL() *sql.DB { return db.sql }
