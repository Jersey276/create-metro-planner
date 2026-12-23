package exchange

import (
	"database/sql"
	"fmt"
	"time"
)

// Journal records one exchange operation and its issues.
//
// Écrite dans la MÊME transaction que l'opération quand il s'agit d'un réimport :
// un fichier refusé ne doit pas laisser de trace d'un import qui n'a pas eu lieu,
// et un fichier accepté doit toujours en laisser une.
func journal(tx *sql.Tx, direction, path, toolVersion, status, message string, issues []Issue) error {
	res, err := tx.Exec(
		`INSERT INTO sync_export (direction, file_path, performed_at, tool_version, format_version, status, message)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		direction, nullString(path), now().UTC().Format(time.RFC3339),
		nullString(toolVersion), FormatVersion, status, nullString(message))
	if err != nil {
		return fmt.Errorf("journal de l'opération : %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("identifiant du journal : %w", err)
	}

	for _, i := range issues {
		if _, err := tx.Exec(
			`INSERT INTO sync_export_issue (export_id, severity, location, message)
			 VALUES (?, ?, ?, ?)`,
			id, i.Severity, nullString(i.Location), i.Message); err != nil {
			return fmt.Errorf("journal d'une anomalie : %w", err)
		}
	}
	return nil
}

// LogExport records an export that has been written to disk.
//
// Appelée après l'écriture du fichier et non avant : journaliser un export dont
// le disque n'a pas voulu donnerait une trace mensongère.
func LogExport(db *sql.DB, path, toolVersion string) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("ouverture du journal : %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := journal(tx, "export", path, toolVersion, "ok", "", nil); err != nil {
		return err
	}
	return tx.Commit()
}

// LogRejection records a refused import, with what was wrong.
//
// Hors de la transaction du réimport, qui a été annulée : la trace du refus doit
// survivre précisément parce que rien d'autre n'a survécu.
func LogRejection(db *sql.DB, path, toolVersion, reason string, issues []Issue) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("ouverture du journal : %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := journal(tx, "import", path, toolVersion, "failed", reason, issues); err != nil {
		return err
	}
	return tx.Commit()
}
