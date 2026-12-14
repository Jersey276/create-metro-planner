package ui

import (
	"fmt"
	"os/exec"
	"runtime"
)

// OpenBrowser asks the system to open url in the default browser.
//
// L'échec n'est jamais fatal : l'URL est de toute façon affichée dans le
// terminal, donc l'outil reste utilisable. Un environnement sans navigateur —
// session distante, conteneur, CI — ne doit pas empêcher le serveur de tourner.
func OpenBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		// rundll32 évite les pièges de quoting de `cmd /c start` avec une URL.
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("ouverture du navigateur : %w", err)
	}
	// Le processus n'est pas attendu : il rend la main immédiatement sur
	// certains systèmes, et bien plus tard sur d'autres.
	go func() { _ = cmd.Wait() }()
	return nil
}
