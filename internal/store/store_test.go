package store

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newFile returns a path inside the test's own directory, where no file exists
// yet.
func newFile(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "projet.db")
}

// TestCreateAppliesSchema couvre R-12 : création d'un fichier projet vide depuis
// schema.sql, avec un schéma conforme.
//
// Les attendus sont relevés sur le schéma lui-même (35 tables, 13 index,
// 3 vues) : si une table est ajoutée sans que ce test bouge, c'est le signe
// qu'elle n'est pas passée par la revue du modèle.
func TestCreateAppliesSchema(t *testing.T) {
	db, err := Create(newFile(t))
	if err != nil {
		t.Fatalf("Create : %v", err)
	}
	defer func() { _ = db.Close() }()

	counts := map[string]struct {
		query string
		want  int
	}{
		"tables": {"SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'", 35},
		"index":  {"SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND sql IS NOT NULL", 13},
		"vues":   {"SELECT COUNT(*) FROM sqlite_master WHERE type='view'", 3},
	}
	for label, c := range counts {
		var got int
		if err := db.SQL().QueryRow(c.query).Scan(&got); err != nil {
			t.Fatalf("décompte des %s : %v", label, err)
		}
		if got != c.want {
			t.Errorf("%s = %d, attendu %d", label, got, c.want)
		}
	}

	// Les trois familles doivent toutes être représentées : un schéma appliqué
	// à moitié passerait les décomptes si l'erreur portait sur un seul préfixe.
	for _, prefix := range []string{"extrait_", "saisi_", "sync_"} {
		var n int
		err := db.SQL().QueryRow(
			`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name LIKE ?`,
			prefix+"%").Scan(&n)
		if err != nil {
			t.Fatalf("décompte de %s : %v", prefix, err)
		}
		if n == 0 {
			t.Errorf("aucune table %s*", prefix)
		}
	}
}

// Les clés étrangères doivent être actives sur TOUTES les connexions du pool,
// pas seulement la première.
//
// Mesuré le 16/12/2026 : sans le pragma dans le DSN, trois connexions sur
// quatre ont foreign_keys = 0. Le piège est silencieux — en usage séquentiel
// une seule connexion sert, et les violations n'apparaissent que sous requêtes
// concurrentes, soit exactement le cas de l'interface web locale.
func TestForeignKeysOnEveryConnection(t *testing.T) {
	db, err := Create(newFile(t))
	if err != nil {
		t.Fatalf("Create : %v", err)
	}
	defer func() { _ = db.Close() }()

	const conns = 4
	db.SQL().SetMaxOpenConns(conns)

	// Les connexions sont gardées ouvertes simultanément : les refermer au fur
	// et à mesure les recyclerait, et une seule servirait pour tout le test.
	open := make([]*sql.Conn, 0, conns)
	defer func() {
		for _, c := range open {
			_ = c.Close()
		}
	}()
	for i := range conns {
		c, err := db.SQL().Conn(t.Context())
		if err != nil {
			t.Fatalf("connexion %d : %v", i, err)
		}
		open = append(open, c)

		var fk int
		if err := c.QueryRowContext(t.Context(), "PRAGMA foreign_keys").Scan(&fk); err != nil {
			t.Fatalf("PRAGMA sur la connexion %d : %v", i, err)
		}
		if fk != 1 {
			t.Errorf("connexion %d : foreign_keys = %d, attendu 1", i, fk)
		}
	}
}

// Une clé étrangère violée doit être refusée, et non acceptée en silence.
func TestForeignKeyIsEnforced(t *testing.T) {
	db, err := Create(newFile(t))
	if err != nil {
		t.Fatalf("Create : %v", err)
	}
	defer func() { _ = db.Close() }()

	_, err = db.SQL().Exec(`INSERT INTO extrait_line_stop
	    (line_uuid, seq, station_uuid, destination, is_waypoint)
	    VALUES ('ligne-inexistante', 1, NULL, 'Nulle part', 0)`)
	if err == nil {
		t.Fatal("arrêt rattaché à une ligne inexistante : insertion acceptée")
	}
	if !strings.Contains(err.Error(), "FOREIGN KEY") {
		t.Errorf("erreur = %v, attendu un refus de clé étrangère", err)
	}
}

// L'invariant du modèle : aucune table saisi_* ne référence une table extrait_*.
//
// Vérifié sur la base appliquée plutôt que sur le texte du schéma, pour que le
// test porte sur ce que SQLite a réellement retenu. Une telle clé détruirait les
// données saisies au premier réimport (ON DELETE CASCADE) ou empêcherait de
// régénérer les tables extraites (RESTRICT).
func TestNoForeignKeyFromSaisiToExtrait(t *testing.T) {
	db, err := Create(newFile(t))
	if err != nil {
		t.Fatalf("Create : %v", err)
	}
	defer func() { _ = db.Close() }()

	rows, err := db.SQL().Query(
		`SELECT name FROM sqlite_master WHERE type='table' AND name LIKE 'saisi_%'`)
	if err != nil {
		t.Fatalf("liste des tables saisi_* : %v", err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("lecture du nom de table : %v", err)
		}
		tables = append(tables, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("parcours des tables : %v", err)
	}
	if len(tables) == 0 {
		t.Fatal("aucune table saisi_* : le schéma n'est pas celui attendu")
	}

	for _, table := range tables {
		fks, err := db.SQL().Query(`SELECT "table" FROM pragma_foreign_key_list(?)`, table)
		if err != nil {
			t.Fatalf("clés étrangères de %s : %v", table, err)
		}
		for fks.Next() {
			var target string
			if err := fks.Scan(&target); err != nil {
				t.Fatalf("lecture d'une clé de %s : %v", table, err)
			}
			if strings.HasPrefix(target, "extrait_") {
				t.Errorf("%s référence %s : l'invariant du modèle est rompu", table, target)
			}
		}
		if err := fks.Err(); err != nil {
			t.Fatalf("parcours des clés de %s : %v", table, err)
		}
		_ = fks.Close()
	}
}

// Create ne doit pas écraser un projet : les données saisies n'ont pas de
// source qui les régénère.
//
// Le test vérifie que la donnée SURVIT, et non qu'une erreur quelconque
// survient. Sans ce soin, il passerait même sans garde-fou : le second Create
// buterait alors sur « table already exists » venu de SQLite, une erreur qui
// ressemble à un refus mais n'en est pas un — et qui ne dit rien de ce qu'il
// advient du contenu.
func TestCreateRefusesExistingFile(t *testing.T) {
	path := newFile(t)
	db, err := Create(path)
	if err != nil {
		t.Fatalf("Create : %v", err)
	}
	// Une donnée saisie, celle que rien ne régénère.
	if _, err := db.SQL().Exec(
		`INSERT INTO saisi_network (id, name) VALUES (1, 'Réseau de Tristan')`); err != nil {
		t.Fatalf("insertion de la donnée témoin : %v", err)
	}
	_ = db.Close()

	if _, err := Create(path); err == nil {
		t.Fatal("second Create : aucune erreur, le projet aurait été écrasé")
	} else if !strings.Contains(err.Error(), "existe déjà") {
		t.Errorf("erreur = %v, attendu un refus explicite d'écraser", err)
	}

	// Ce qui compte vraiment : la donnée est toujours là.
	again, err := Open(path)
	if err != nil {
		t.Fatalf("Open après le refus : %v", err)
	}
	defer func() { _ = again.Close() }()

	var name string
	if err := again.SQL().QueryRow(
		`SELECT name FROM saisi_network WHERE id = 1`).Scan(&name); err != nil {
		t.Fatalf("la donnée saisie a disparu : %v", err)
	}
	if name != "Réseau de Tristan" {
		t.Errorf("nom = %q, la donnée a été altérée", name)
	}
}

// Un schéma qui échoue ne doit pas laisser de fichier derrière lui : le
// prochain Create le prendrait pour un projet valide.
func TestCreateRefusesImpossiblePath(t *testing.T) {
	// Un chemin dont le parent est un fichier, donc impossible à créer.
	parent := filepath.Join(t.TempDir(), "fichier")
	if err := os.WriteFile(parent, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(parent, "projet.db")

	if _, err := Create(path); err == nil {
		t.Fatal("aucune erreur alors que le dossier parent est un fichier")
	}

	// L'assertion porte sur l'absence de fichier, pas sur une erreur précise :
	// Linux rend ENOTDIR quand un élément du chemin n'est pas un dossier, là où
	// Windows rend ErrNotExist. Les deux disent qu'il n'y a rien à cet endroit,
	// et c'est la seule chose qui compte ici.
	if _, err := os.Stat(path); err == nil {
		t.Errorf("un fichier subsiste en %s", path)
	}
}

func TestOpenRejectsMissingFile(t *testing.T) {
	if _, err := Open(filepath.Join(t.TempDir(), "absent.db")); err == nil {
		t.Error("aucune erreur pour un fichier absent")
	}
}

// Un projet se rouvre et garde son schéma.
func TestOpenKeepsSchema(t *testing.T) {
	path := newFile(t)
	db, err := Create(path)
	if err != nil {
		t.Fatalf("Create : %v", err)
	}
	_ = db.Close()

	again, err := Open(path)
	if err != nil {
		t.Fatalf("Open : %v", err)
	}
	defer func() { _ = again.Close() }()

	var n int
	if err := again.SQL().QueryRow(
		`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'`,
	).Scan(&n); err != nil {
		t.Fatalf("décompte après réouverture : %v", err)
	}
	if n != 35 {
		t.Errorf("%d tables après réouverture, attendu 35", n)
	}
}

// Le schéma embarqué doit être celui du dépôt, non une copie figée dans le code.
func TestSchemaIsEmbedded(t *testing.T) {
	onDisk, err := os.ReadFile("schema.sql")
	if err != nil {
		t.Fatalf("lecture de schema.sql : %v", err)
	}
	if Schema() != string(onDisk) {
		t.Error("le schéma embarqué diffère de schema.sql")
	}
	if !strings.Contains(Schema(), "CREATE TABLE") {
		t.Error("le schéma embarqué ne contient aucun CREATE TABLE")
	}
}

// Un schéma invalide ne doit laisser aucune table derrière lui : la transaction
// doit être annulée en entier, pas jusqu'à l'instruction fautive.
func TestSchemaFailureLeavesNoTable(t *testing.T) {
	path := newFile(t)
	db, err := open(path)
	if err != nil {
		t.Fatalf("open : %v", err)
	}
	defer func() { _ = db.Close() }()

	// Deux tables valides, puis une instruction fautive : sans transaction,
	// SQLite garderait les deux premières. C'est applySchema qui est éprouvé
	// ici, et non une transaction que le test aurait ouverte lui-même — sinon
	// le test passerait même si le code renonçait à la transaction.
	err = db.applySchema(`CREATE TABLE a (x INTEGER);
	                      CREATE TABLE b (y INTEGER);
	                      CREATE TABLE c (;`)
	if err == nil {
		t.Fatal("aucune erreur sur un schéma invalide")
	}

	var n int
	if err := db.sql.QueryRow(
		`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name IN ('a','b','c')`,
	).Scan(&n); err != nil {
		t.Fatalf("décompte : %v", err)
	}
	if n != 0 {
		t.Errorf("%d tables subsistent après l'échec, attendu 0 : le schéma "+
			"ne s'applique pas en une transaction", n)
	}
}

// Un fichier qui n'est pas une base SQLite doit être refusé à l'ouverture, et
// non accepté puis échouer à la première requête.
func TestOpenRejectsNonDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pas-une-base.db")
	if err := os.WriteFile(path, []byte("ceci n'est pas du SQLite"), 0o600); err != nil {
		t.Fatal(err)
	}

	// Le refus doit tomber à l'ouverture, et non à la première requête : c'est
	// la raison d'être du Ping dans open. Sans lui, sql.Open réussirait — il ne
	// contacte pas la base — et l'erreur surgirait bien plus loin, détachée de
	// sa cause.
	db, err := Open(path)
	if err == nil {
		_ = db.Close()
		t.Fatal("fichier non-SQLite accepté à l'ouverture : le Ping manque")
	}
}

// Create doit créer l'arborescence manquante : l'appelant donne un chemin de
// sortie, pas un dossier qu'il aurait préparé.
func TestCreateMakesParentDirectories(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a", "b", "projet.db")
	db, err := Create(path)
	if err != nil {
		t.Fatalf("Create dans une arborescence absente : %v", err)
	}
	defer func() { _ = db.Close() }()

	if _, err := os.Stat(path); err != nil {
		t.Errorf("le fichier n'existe pas : %v", err)
	}
}

// Un schéma qui échoue ne doit laisser aucun fichier derrière lui : le prochain
// Create le prendrait pour un projet valide et refuserait de l'écraser,
// bloquant l'utilisateur sur une base vide.
func TestCreateRemovesFileOnSchemaFailure(t *testing.T) {
	path := newFile(t)

	// createWith est la séquence de Create, le schéma en paramètre : seul ce
	// détour permet de provoquer l'échec sans toucher au schéma embarqué. Le
	// nettoyage reste celui du code testé, pas celui du test.
	_, err := createWith(path, `CREATE TABLE bancale (;`)
	if err == nil {
		t.Fatal("aucune erreur sur un schéma fautif")
	}

	if _, err := os.Stat(path); err == nil {
		t.Error("le fichier subsiste après l'échec du schéma")
	}

	// Et la conséquence qui compte : un nouveau Create doit réussir.
	db, err := Create(path)
	if err != nil {
		t.Fatalf("Create après un échec : %v", err)
	}
	_ = db.Close()
}

// Les quatre colonnes de signalisation bidirectionnelle (écart E-10, tranché le
// 16/12/2026). Le test porte sur la base **appliquée** et non sur le texte du
// schéma, pour la même raison que R-23 : c'est ce que SQLite a retenu qui
// compte. Un signal Create porte un type et un groupe par sens, et 85 signaux
// sur 227 de Midway diffèrent entre leurs deux côtés — une colonne unique en
// perdrait plus d'un tiers.
func TestSignalTableHoldsBothDirections(t *testing.T) {
	db, err := Create(newFile(t))
	if err != nil {
		t.Fatalf("Create : %v", err)
	}
	defer func() { _ = db.Close() }()

	cols := map[string]string{}
	rows, err := db.SQL().Query(`SELECT name, type FROM pragma_table_info('extrait_signal')`)
	if err != nil {
		t.Fatalf("colonnes d'extrait_signal : %v", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var name, typ string
		if err := rows.Scan(&name, &typ); err != nil {
			t.Fatalf("lecture : %v", err)
		}
		cols[name] = typ
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("parcours : %v", err)
	}

	for _, want := range []string{"kind", "signal_group", "kind_reverse", "signal_group_reverse"} {
		if cols[want] != "TEXT" {
			t.Errorf("colonne %s = %q, attendue TEXT", want, cols[want])
		}
	}
	// Les deux positions d'un signal : le point sur la voie et le bloc posé.
	// Les confondre ferait ouvrir la mauvaise région au lot 6.
	for _, want := range []string{
		"block_x", "block_y", "block_z",
		"tile_x", "tile_y", "tile_z",
	} {
		if cols[want] != "INTEGER" {
			t.Errorf("colonne %s = %q, attendue INTEGER", want, cols[want])
		}
	}
	// Les deux sens doivent rester facultatifs : un signal posé en bout de voie
	// n'a qu'un côté utile, et un NOT NULL le rejetterait.
	var notNull int
	if err := db.SQL().QueryRow(
		`SELECT count(*) FROM pragma_table_info('extrait_signal')
		 WHERE name LIKE '%kind%' AND "notnull" = 1`).Scan(&notNull); err != nil {
		t.Fatalf("contrainte NOT NULL : %v", err)
	}
	if notNull != 0 {
		t.Errorf("%d colonnes de type sont NOT NULL : un signal à un seul côté serait rejeté", notNull)
	}
}

// extrait_track_point reste vide à l'issue du lot 1 (écart E-09), mais la table
// doit exister : F4a ne la remplit pas faute de source, et non parce qu'elle
// aurait été retirée. La distinction compte pour le réimport de F7, qui vide et
// reconstruit les tables extrait_*.
func TestTrackPointTableExistsButStaysEmpty(t *testing.T) {
	db, err := Create(newFile(t))
	if err != nil {
		t.Fatalf("Create : %v", err)
	}
	defer func() { _ = db.Close() }()

	var n int
	if err := db.SQL().QueryRow(
		`SELECT count(*) FROM sqlite_master WHERE type='table' AND name='extrait_track_point'`).
		Scan(&n); err != nil {
		t.Fatalf("recherche de la table : %v", err)
	}
	if n != 1 {
		t.Fatal("extrait_track_point n'existe pas : la table doit rester, même vide")
	}
	if err := db.SQL().QueryRow(`SELECT count(*) FROM extrait_track_point`).Scan(&n); err != nil {
		t.Fatalf("lecture de la table : %v", err)
	}
	if n != 0 {
		t.Errorf("lignes = %d, attendu 0 sur un projet neuf", n)
	}
}

// SQLite accepte à la création une vue qui nomme une colonne absente, et
// n'échoue qu'à la première lecture : chaque vue est donc lue une fois.
func TestEveryViewCanBeRead(t *testing.T) {
	db, err := Create(newFile(t))
	if err != nil {
		t.Fatalf("Create : %v", err)
	}
	defer func() { _ = db.Close() }()

	rows, err := db.SQL().Query(`SELECT name FROM sqlite_master WHERE type='view' ORDER BY name`)
	if err != nil {
		t.Fatalf("liste des vues : %v", err)
	}
	var views []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("lecture : %v", err)
		}
		views = append(views, name)
	}
	_ = rows.Close()
	if len(views) == 0 {
		t.Fatal("aucune vue : le test ne vérifie rien")
	}
	for _, v := range views {
		if _, err := db.SQL().Exec(`SELECT * FROM ` + v + ` LIMIT 1`); err != nil {
			t.Errorf("%s illisible : %v", v, err)
		}
	}
}
