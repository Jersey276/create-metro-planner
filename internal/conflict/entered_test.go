package conflict

import "testing"

// Un rattachement efface toute la saisie de l'entité disparue : une table listée
// sans planificateur serait effacée sans avoir été reportée.
func TestEveryEnteredTableIsPlanned(t *testing.T) {
	for _, e := range entered {
		if e.named == "" {
			t.Errorf("%s : aucune table où chercher les cibles", e.Type)
		}
		for _, r := range e.Refs {
			if r.plan == nil {
				t.Errorf("%s.%s : aucun planificateur de rattachement", r.Table, r.Column)
			}
		}
	}
}
