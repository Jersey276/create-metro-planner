package store

import (
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"

	_ "modernc.org/sqlite" // pilote SQLite en Go pur, sans cgo
)

// schemaSQL holds the project file's schema, embedded so the executable stays
// self-contained.
//
// Le fichier vit dans ce paquet parce que go:embed ne peut pas remonter hors du
// dossier de son paquet, et que l'exécutable doit porter son schéma.
//
//go:embed schema.sql
var schemaSQL string

// SchemaVersion is the version of the embedded schema, written to meta.
//
// Elle change dès qu'une migration devient nécessaire pour relire un fichier
// existant : ajout d'une table, d'une colonne NOT NULL, changement de contrainte.
// La PROCÉDURE de migration reste à écrire ; cette constante en est
// le préalable, puisqu'elle seule dit de quelle version on part.
const SchemaVersion = 2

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
// Le fichier ne doit pas déjà exister : écraser un projet perdrait les données
// saisies, que rien ne régénère. Repartir de zéro demande un effacement
// explicite.
func Create(path string) (*DB, error) {
	db, err := createWith(path, schemaSQL)
	if err != nil {
		return nil, err
	}
	return db, nil
}

// createWith builds the project file and applies ddl.
//
// Le schéma est un paramètre pour que la recette puisse provoquer une panne
// sans toucher au schéma embarqué, le nettoyage restant au code testé.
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
		// Un fichier à moitié construit tromperait le prochain Create, qui le
		// verrait comme un projet existant.
		_ = os.Remove(path)
		return nil, err
	}
	return db, nil
}

// applySchema runs the whole schema as one transaction.
//
// Un schéma appliqué à moitié n'a aucun sens : soit le projet est utilisable,
// soit il n'existe pas. La transaction le garantit, et accessoirement SQLite n'a
// plus qu'une écriture synchrone à faire au lieu d'une par table.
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

// ErrOutdatedSchema is returned for a project file built by another schema version.
var ErrOutdatedSchema = errors.New("fichier projet d'une autre version du schéma : il faut le recréer, la migration n'existant pas encore")

// ErrNotAProject is returned for a file that is not a project file.
var ErrNotAProject = errors.New("ce fichier n'est pas un fichier projet")

// Open opens an existing project file, refusing one this version cannot read.
func Open(path string) (*DB, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("store: %s : %w", path, err)
	}
	db, err := open(path)
	if err != nil {
		return nil, err
	}
	if err := db.checkSchema(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("store: %s : %w", filepath.Base(path), err)
	}
	return db, nil
}

// checkSchema compares the file with the embedded schema.
//
// meta.schema_version n'est écrit qu'au premier import : un projet créé mais
// jamais importé se juge à ses tables, qui doivent toutes exister.
func (db *DB) checkSchema() error {
	var v int
	err := db.sql.QueryRow(`SELECT schema_version FROM meta WHERE id = 1`).Scan(&v)
	switch {
	case err == nil && v != SchemaVersion:
		return fmt.Errorf("%w (schéma %d, cet outil lit le schéma %d)", ErrOutdatedSchema, v, SchemaVersion)
	case err == nil:
		return nil
	case !errors.Is(err, sql.ErrNoRows):
		return ErrNotAProject
	}
	rows, err := db.sql.Query(`SELECT name FROM sqlite_master WHERE type = 'table'`)
	if err != nil {
		return fmt.Errorf("lecture des tables : %w", err)
	}
	defer func() { _ = rows.Close() }()
	have := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return fmt.Errorf("lecture des tables : %w", err)
		}
		have[name] = true
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("lecture des tables : %w", err)
	}
	for _, m := range tableName.FindAllStringSubmatch(schemaSQL, -1) {
		if !have[m[1]] {
			return fmt.Errorf("%w (table %s absente)", ErrOutdatedSchema, m[1])
		}
	}
	return nil
}

var tableName = regexp.MustCompile(`(?m)^CREATE TABLE (\w+)`)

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
// foreign_keys doit être demandé dans le DSN et non par un PRAGMA après coup :
// database/sql tient un pool, et un PRAGMA ne vaut que pour la connexion qui
// l'a reçu, là où le pilote rejoue ceux du DSN sur chaque nouvelle connexion.
// Sans cela les clés étrangères ne protègent plus rien dès que deux requêtes
// sont en vol.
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
// Leur donner le handle évite de deviner dès maintenant les méthodes dont ils
// auront besoin.
func (db *DB) SQL() *sql.DB { return db.sql }
