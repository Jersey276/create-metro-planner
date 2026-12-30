package sync

import (
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/Jersey276/create-metro-planner/internal/analysis"
	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/store"
)

// Result is what one import changed.
type Result struct {
	ImportID int64
	World    *model.World
}

// Import reads a save and rebuilds the project file's extracted tables.
//
// Tout se joue dans une transaction : une sauvegarde à moitié lisible laisse le
// fichier projet dans son état antérieur plutôt qu'amputé de la moitié de son
// réseau. Les tables saisi_* ne sont jamais touchées.
func Import(db *store.DB, savePath, toolVersion string) (*Result, error) {
	// La lecture précède la transaction : elle est longue et ne concerne pas la
	// base, la garder dedans tiendrait le verrou d'écriture pour rien.
	w, err := ExtractSave(savePath)
	if err != nil {
		return nil, err
	}

	tx, err := db.SQL().Begin()
	if err != nil {
		return nil, fmt.Errorf("ouverture de la transaction : %w", err)
	}
	// Le Rollback explicite ne change rien au contenu de la base — aucun chemin
	// d'erreur n'atteint le Commit — mais il rend la connexion au pool tout de
	// suite, au lieu d'attendre que le ramasse-miettes s'en charge.
	defer func() { _ = tx.Rollback() }()

	id, err := recordImport(tx, toolVersion)
	if err != nil {
		return nil, err
	}
	// Le relevé précède le vidage : la reconstruction écrase, elle ne compare pas.
	before, err := takeSnapshot(tx)
	if err != nil {
		return nil, err
	}
	if w.WasSkipped(model.ModNavigator) {
		if err := loadPreviousLines(tx, w); err != nil {
			return nil, err
		}
		if err := loadPreviousMeasured(tx, w); err != nil {
			return nil, err
		}
		if err := loadPreviousGroups(tx, w); err != nil {
			return nil, err
		}
	}
	analysis.DeriveLines(w)
	analysis.LegLengths(w)
	analysis.FindInconsistencies(w)
	if err := rebuildExtracted(tx, w); err != nil {
		return nil, err
	}

	// Relu en base et non déduit de w : une table préservée — son extracteur
	// n'ayant pas tourné — garde des lignes que w ne porte pas, et les déduire
	// de w les dirait supprimées.
	after, err := takeSnapshot(tx)
	if err != nil {
		return nil, err
	}
	changes := diff(before, after)
	if err := writeChanges(tx, id, changes); err != nil {
		return nil, err
	}
	conflicts, err := findConflicts(tx, before, after)
	if err != nil {
		return nil, err
	}
	if err := writeConflicts(tx, id, conflicts); err != nil {
		return nil, err
	}
	if err := writeMeta(tx, savePath, toolVersion, w); err != nil {
		return nil, err
	}
	if err := finishImport(tx, id); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("validation de l'import : %w", err)
	}
	return &Result{ImportID: id, World: w}, nil
}

// now is the clock, swapped in tests so a timestamp can be asserted.
var now = time.Now

// stamp formats an instant the way the schema stores one.
//
// RFC 3339 et non le format de SQLite : les colonnes sont des TEXT, et cette
// forme se trie dans l'ordre chronologique, ce qu'un format local ne garantit pas.
func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// recordImport opens the import's header row.
//
// Écrite avant la reconstruction parce que les changements et les conflits ont
// besoin de son identifiant. Son statut « running » n'est jamais visible : la
// transaction qui la porte n'est validée qu'une fois l'import conclu.
func recordImport(tx *sql.Tx, toolVersion string) (int64, error) {
	res, err := tx.Exec(
		`INSERT INTO sync_import (started_at, tool_version, status) VALUES (?, ?, 'running')`,
		stamp(now()), nullString(toolVersion))
	if err != nil {
		return 0, fmt.Errorf("ouverture de l'import : %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("identifiant de l'import : %w", err)
	}
	return id, nil
}

// finishImport closes the import's header row.
func finishImport(tx *sql.Tx, id int64) error {
	_, err := tx.Exec(
		`UPDATE sync_import SET finished_at = ?, status = 'ok' WHERE id = ?`,
		stamp(now()), id)
	if err != nil {
		return fmt.Errorf("clôture de l'import : %w", err)
	}
	return nil
}

// writeMeta creates or refreshes the project file's single meta row.
//
// save_name vient du NOM du dossier : c'est ce que le joueur reconnaît, là où le
// chemin complet change dès qu'il déplace ses sauvegardes. Le chemin est gardé
// comme indication, pas comme identité.
func writeMeta(tx *sql.Tx, savePath, toolVersion string, w *model.World) error {
	mcVersion, dataVersion := saveVersions(w)
	stampNow := stamp(now())
	_, err := tx.Exec(
		`INSERT INTO meta (id, schema_version, tool_version, save_name, save_path,
		                   minecraft_version, data_version, created_at, last_import_at)
		 VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT (id) DO UPDATE SET
		     schema_version    = excluded.schema_version,
		     tool_version      = excluded.tool_version,
		     save_name         = excluded.save_name,
		     save_path         = excluded.save_path,
		     minecraft_version = excluded.minecraft_version,
		     data_version      = excluded.data_version,
		     last_import_at    = excluded.last_import_at`,
		store.SchemaVersion, toolVersion,
		store.ProjectName(savePath), savePath,
		mcVersion, dataVersion, stampNow, stampNow)
	if err != nil {
		return fmt.Errorf("écriture des métadonnées : %w", err)
	}
	return nil
}

// saveVersions reports the Minecraft and data versions, when known.
//
// Aucun extracteur ne les relève encore : les colonnes restent nulles plutôt que
// de porter une valeur inventée, qu'une migration prendrait pour une mesure.
func saveVersions(_ *model.World) (minecraft any, data any) {
	return nil, nil
}

// ErrNoProject is returned when the project file has no meta row to read.
var ErrNoProject = errors.New("fichier projet jamais importé")

// LastImport reports when the project file was last filled, and by what version.
func LastImport(db *store.DB) (at string, toolVersion string, err error) {
	row := db.SQL().QueryRow(`SELECT last_import_at, tool_version FROM meta WHERE id = 1`)
	var last sql.NullString
	switch err := row.Scan(&last, &toolVersion); {
	case errors.Is(err, sql.ErrNoRows):
		return "", "", ErrNoProject
	case err != nil:
		return "", "", fmt.Errorf("lecture des métadonnées : %w", err)
	}
	return last.String, toolVersion, nil
}

// loadPreviousLines puts back into w the lines Navigator gave at the last import.
//
// La desserte se relit dans les horaires, mais le nom, la couleur, la catégorie
// et les lignes historiques ne viennent que des fichiers de Navigator : quand
// ils manquent, la déduction repart de ce que la base en sait, comme si
// Navigator l'avait relu.
func loadPreviousLines(tx *sql.Tx, w *model.World) error {
	prev, err := readFields(tx,
		`SELECT uuid, status, raw_name, raw_color, category FROM extrait_line
		 WHERE origin = 'navigator'`,
		"status", "raw_name", "raw_color", "category")
	if err != nil {
		return err
	}
	for _, uuid := range slices.Sorted(maps.Keys(prev)) {
		f := prev[uuid]
		w.Lines = append(w.Lines, model.Line{
			UUID: uuid, Origin: model.OriginNavigator, Status: model.LineStatus(f["status"]),
			RawName: f["raw_name"], RawColor: f["raw_color"], Category: f["category"],
		})
	}
	return nil
}

// loadPreviousGroups puts back into w the station groups Navigator gave at the last import.
//
// Sans eux, une destination qui nomme un groupe passerait pour une gare introuvable.
func loadPreviousGroups(tx *sql.Tx, w *model.World) error {
	rows, err := tx.Query(`SELECT g.uuid, g.name, m.station_uuid, m.station_name, m.platform_label
	                         FROM extrait_station_group g
	                         LEFT JOIN extrait_station_group_member m ON m.group_uuid = g.uuid
	                        ORDER BY g.uuid, m.station_name`)
	if err != nil {
		return fmt.Errorf("relecture des groupes de gares : %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var uuid, name string
		var station, stationName, label sql.NullString
		if err := rows.Scan(&uuid, &name, &station, &stationName, &label); err != nil {
			return fmt.Errorf("relecture des groupes de gares : %w", err)
		}
		if n := len(w.Groups); n == 0 || w.Groups[n-1].UUID != uuid {
			w.Groups = append(w.Groups, model.StationGroup{UUID: uuid, Name: name})
		}
		if stationName.Valid {
			g := &w.Groups[len(w.Groups)-1]
			g.Members = append(g.Members, model.StationGroupMember{
				StationUUID: station.String, StationName: stationName.String, PlatformLabel: label.String,
			})
		}
	}
	return rows.Err()
}

// loadPreviousMeasured puts back into w the times Navigator gave at the last import.
//
// La table reste en place quand Navigator est sauté, mais les incohérences se
// calculent sur w : sans ce rechargement, chaque ligne y paraîtrait non mesurée.
func loadPreviousMeasured(tx *sql.Tx, w *model.World) error {
	rows, err := tx.Query(`SELECT train_uuid, schedule_index, coalesce(station_name, ''),
	                              coalesce(dwell_ticks, 0), leg_ticks, coalesce(visits, 0)
	                         FROM extrait_measured_time ORDER BY train_uuid, schedule_index`)
	if err != nil {
		return fmt.Errorf("relecture des temps mesurés : %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var m model.MeasuredTime
		var leg sql.NullInt64
		if err := rows.Scan(&m.TrainUUID, &m.ScheduleIndex, &m.StationName,
			&m.DwellTicks, &leg, &m.Visits); err != nil {
			return fmt.Errorf("relecture des temps mesurés : %w", err)
		}
		if leg.Valid {
			m.LegTicks = &leg.Int64
		}
		w.Measured = append(w.Measured, m)
	}
	return rows.Err()
}
