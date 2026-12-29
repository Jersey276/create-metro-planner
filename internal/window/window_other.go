//go:build !windows && !linux

package window

import (
	"errors"
	"net/http"
)

// Run is not available on this system: only Windows and Linux are shipped.
func Run(Options, http.Handler) error {
	return errors.New("fenêtre disponible sous Windows et Linux seulement")
}
