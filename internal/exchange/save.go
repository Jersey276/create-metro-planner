package exchange

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
)

// Save writes the entered data to path, then journals the export.
func Save(db *sql.DB, path, toolVersion string) error {
	f, err := Export(db)
	if err != nil {
		return err
	}
	data, err := Render(f)
	if err != nil {
		return err
	}
	if err := writeFile(path, data); err != nil {
		return err
	}
	return LogExport(db, path, toolVersion)
}

// Reimport checks a hand-edited file and applies it, or journals its rejection.
func Reimport(db *sql.DB, data []byte, path, toolVersion string) error {
	f, issues := Check(data)
	if f == nil || Fatal(issues) {
		_ = LogRejection(db, path, toolVersion, ErrRejected.Error(), issues)
		return fmt.Errorf("%w : %d anomalie(s)", ErrRejected, len(issues))
	}
	return Apply(db, f, path, toolVersion)
}

// writeFile replaces path by data through a temporary file: le fichier
// d'échange peut être le seul exemplaire de corrections faites à la main, un
// disque plein ne doit pas le laisser tronqué.
func writeFile(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*")
	if err != nil {
		return fmt.Errorf("écriture de %s : %w", filepath.Base(path), err)
	}
	_, err = tmp.Write(data)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("écriture de %s : %w", filepath.Base(path), err)
	}
	return nil
}
