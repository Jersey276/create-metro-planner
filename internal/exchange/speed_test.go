package exchange_test

import (
	"math"
	"strings"
	"testing"

	"github.com/Jersey276/create-metro-planner/internal/exchange"
)

// La vitesse saisie d'une rame sort dans le fichier, sous la rame, et revient
// au réimport, y compris pour une rame sans rôle de voiture corrigé.
func TestATrainSpeedIsExportedAndReimported(t *testing.T) {
	db := newProject(t)
	if _, err := db.SQL().Exec(`INSERT INTO saisi_train_speed (train_uuid, max_speed)
		VALUES ('rame-1', 28.5)`); err != nil {
		t.Fatalf("saisie : %v", err)
	}

	f, err := exchange.Export(db.SQL())
	if err != nil {
		t.Fatalf("Export : %v", err)
	}
	data, err := exchange.Render(f)
	if err != nil {
		t.Fatalf("Render : %v", err)
	}
	if !strings.Contains(string(data), "- uuid: rame-1\n    vitesse_max: 28.5\n") {
		t.Fatalf("la vitesse ne sort pas sous sa rame :\n%s", data)
	}

	edited := strings.Replace(string(data), "vitesse_max: 28.5", "vitesse_max: 30", 1)
	if err := exchange.Reimport(db.SQL(), []byte(edited), "essai.yaml", "test"); err != nil {
		t.Fatalf("Reimport : %v", err)
	}
	var speed float64
	if err := db.SQL().QueryRow(`SELECT max_speed FROM saisi_train_speed WHERE train_uuid = 'rame-1'`).
		Scan(&speed); err != nil {
		t.Fatalf("relecture : %v", err)
	}
	if speed != 30 {
		t.Errorf("vitesse = %v après réimport, attendu 30", speed)
	}
}

func TestAnImpossibleSpeedIsRefused(t *testing.T) {
	for _, v := range []float64{0, -12, math.Inf(1), math.NaN()} {
		f := &exchange.File{
			FormatVersion: exchange.FormatVersion,
			Trains:        []exchange.Train{{UUID: "rame-1", MaxSpeed: &v}},
		}
		issues := exchange.Validate(f)
		if len(issues) != 1 || issues[0].Location != "rames[0].vitesse_max" {
			t.Errorf("vitesse %v : %+v, attendu une anomalie sur rames[0].vitesse_max", v, issues)
		}
	}
}

// La version 2 n'a fait qu'ajouter la vitesse : un fichier de version 1 se relit.
func TestAVersionOneFileIsStillRead(t *testing.T) {
	f, err := exchange.Parse([]byte("version_format: 1\nrames:\n  - uuid: rame-1\n    voitures:\n      - position: 0\n        role: locomotive\n"))
	if err != nil {
		t.Fatalf("Parse : %v", err)
	}
	if issues := exchange.Validate(f); len(issues) != 0 {
		t.Errorf("un fichier de version 1 est refusé : %+v", issues)
	}
}
