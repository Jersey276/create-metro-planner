package exchange

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/goccy/go-yaml"
)

// Issue is one problem found in a hand-edited file.
type Issue struct {
	Severity string // warning, error
	Location string // chemin dans le YAML, par exemple reseaux[1].regles[0]
	Message  string
	// Line et Column valent 0 tant que Check ne les a pas relevées.
	Line, Column int
}

// ErrRejected says the file was refused and nothing was applied.
var ErrRejected = errors.New("fichier refusé, rien n'a été appliqué")

// Parse reads an exchange file without touching the database.
//
// L'analyse est séparée de l'application : un fichier mal formé doit être refusé
// avant qu'une transaction ne soit même ouverte, et son emplacement d'erreur
// rendu tel que goccy le donne — ligne, colonne et extrait annoté.
func Parse(data []byte) (*File, error) {
	var f File
	// Mode strict : un champ inconnu dans un fichier édité à la main est presque
	// toujours une faute de frappe, pas une extension volontaire.
	if err := yaml.UnmarshalWithOptions(data, &f, yaml.Strict()); err != nil {
		return nil, fmt.Errorf("lecture du YAML : %w", err)
	}
	return &f, nil
}

// Validate checks a parsed file against what the schema accepts.
//
// Toutes les anomalies sont relevées, et non la première : un joueur qui corrige
// son fichier à la main doit voir tout ce qui cloche en une passe, pas en autant
// d'allers-retours qu'il y a de fautes.
func Validate(f *File) []Issue {
	var out []Issue
	if f.FormatVersion < OldestFormatVersion || f.FormatVersion > FormatVersion {
		out = append(out, Issue{
			Severity: "error", Location: "version_format",
			Message: fmt.Sprintf("version %d, cet outil lit les versions %d à %d",
				f.FormatVersion, OldestFormatVersion, FormatVersion),
		})
	}
	out = append(out, validateNetworks(f)...)
	out = append(out, validateLines(f)...)
	out = append(out, validateStations(f)...)
	out = append(out, validatePrefixes(f)...)
	out = append(out, validateGroups(f)...)
	out = append(out, validateTrains(f)...)
	out = append(out, validateCompos(f)...)
	return out
}

// Fatal reports whether any issue bars the file from being applied.
func Fatal(issues []Issue) bool {
	for _, i := range issues {
		if i.Severity == "error" {
			return true
		}
	}
	return false
}

// Apply replaces the entered tables with the file's contents.
//
// Tout ou rien, et c'est la règle centrale du réimport : un fichier édité à la
// main n'est jamais appliqué à moitié. Le remplacement est total — ce qui a été
// retiré du fichier disparaît de la base — parce qu'un réimport partiel ne
// permettrait jamais de supprimer quoi que ce soit.
func Apply(db *sql.DB, f *File, path, toolVersion string) error {
	if issues := Validate(f); Fatal(issues) {
		return fmt.Errorf("%w : %d anomalie(s)", ErrRejected, len(issues))
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("ouverture de la transaction : %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := clearEntered(tx); err != nil {
		return err
	}
	// Les réseaux d'abord : tout ce qui suit s'y rattache par nom, et les
	// identifiants qu'ils reçoivent ici n'existent pas avant.
	ids := netIDs{}
	if err := writeNetworks(tx, f, ids); err != nil {
		return err
	}
	for _, write := range writers {
		if err := write(tx, f, ids); err != nil {
			return err
		}
	}

	// Journalisé dans la transaction du réimport : la trace et ce qu'elle
	// décrit doivent vivre ou mourir ensemble.
	if err := journal(tx, "import", path, toolVersion, "ok", "", nil); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("validation du réimport : %w", err)
	}
	return nil
}

// writers run after writeNetworks, which the lines depend on by name.
var writers = []func(*sql.Tx, *File, netIDs) error{
	writeLines, writeStations, writePrefixes,
	writeGroups, writeTrains, writeCompos,
}

// clearEntered empties the entered tables, children before parents.
//
// L'ordre inverse de enteredWriteOrder : SQLite refuserait de supprimer un réseau
// dont une règle dépend encore.
func clearEntered(tx *sql.Tx) error {
	for i := len(enteredWriteOrder) - 1; i >= 0; i-- {
		table := enteredWriteOrder[i]
		// Le nom vient d'une constante du paquet, jamais du fichier lu.
		if _, err := tx.Exec("DELETE FROM " + table); err != nil {
			return fmt.Errorf("vidage de %s : %w", table, err)
		}
	}
	return nil
}

// enteredWriteOrder lists the entered tables, parents before children.
var enteredWriteOrder = []string{
	"saisi_network",
	"saisi_rule",
	"saisi_network_station",
	"saisi_line",
	"saisi_station_type",
	"saisi_station_prefix",
	"saisi_station_group",
	"saisi_station_group_member",
	"saisi_carriage_role",
	"saisi_train_speed",
	"saisi_composition",
	"saisi_livery",
}

// where is the issue's location as the journal keeps it: path, line and column.
func (i Issue) where() string {
	if i.Line == 0 {
		return i.Location
	}
	pos := fmt.Sprintf("ligne %d colonne %d", i.Line, i.Column)
	if i.Location == "" {
		return pos
	}
	return i.Location + ", " + pos
}
