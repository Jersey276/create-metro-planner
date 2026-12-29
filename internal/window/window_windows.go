package window

import (
	"context"
	"errors"
	"net/http"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Run shows the window and blocks until it is closed.
func Run(opts Options, h http.Handler) error {
	if !wailsTags {
		return errors.New("exécutable compilé sans les étiquettes Wails : go build -tags desktop,production")
	}
	return wails.Run(&options.App{
		Title:       opts.Title,
		Width:       opts.Width,
		Height:      opts.Height,
		AssetServer: &assetserver.Options{Handler: recovering(h)},
		OnStartup: func(ctx context.Context) {
			if opts.Close != nil {
				go func() { <-opts.Close; runtime.Quit(ctx) }()
			}
		},
	})
}
