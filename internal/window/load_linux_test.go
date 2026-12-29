package window

import (
	"errors"
	"testing"

	"github.com/ebitengine/purego"
)

// Une distribution trop ancienne doit recevoir un message, et non une panique
// de purego sur le premier symbole qui manque.
func TestLoadReportsAMissingFunctionAsTooOld(t *testing.T) {
	if _, err := purego.Dlopen(glibLib, purego.RTLD_NOW); err != nil {
		t.Skip("GLib absente de cette machine")
	}
	var f func()
	err := load([]string{glibLib}, []symbol{{&f, glibLib, "g_fonction_qui_n_existe_pas"}})
	if !errors.Is(err, ErrWebKitTooOld) {
		t.Errorf("err = %v, attendu ErrWebKitTooOld", err)
	}
}

func TestLoadReportsAMissingLibraryAsNotInstalled(t *testing.T) {
	if err := load([]string{"libabsente-0.so.0"}, nil); !errors.Is(err, ErrWebKitMissing) {
		t.Errorf("err = %v, attendu ErrWebKitMissing", err)
	}
}
