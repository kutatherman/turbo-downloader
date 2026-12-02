// Turbo-Downloader 2 : gestionnaire de téléchargements (HTTP avec reprise, torrents,
// capture depuis Chrome / Edge / Firefox). Interface web (frontend/dist) affichée par Wails.
package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var interfaceWeb embed.FS

func main() {
	app := NewApp()
	err := wails.Run(&options.App{
		Title:            "Turbo-Downloader",
		Width:            1180,
		Height:           760,
		MinWidth:         560,
		MinHeight:        420,
		AssetServer:      &assetserver.Options{Assets: interfaceWeb},
		BackgroundColour: &options.RGBA{R: 255, G: 255, B: 255, A: 255},
		OnStartup:        app.startup,
		OnDomReady:       iconeFenetre, // logo de la fenêtre et de la barre des tâches
		OnShutdown:       app.shutdown,
		OnBeforeClose:    app.avantFermeture, // la croix réduit près de l'horloge (réglage)
		Bind:             []interface{}{app},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId:               "telechargeur-6f3c2a1e-8b4d",
			OnSecondInstanceLaunch: app.secondeInstance,
		},
		Windows: &windows.Options{Theme: windows.SystemDefault},
		// Glisser-déposer de fichiers (.torrent, listes de liens) depuis l'Explorateur
		DragAndDrop: &options.DragAndDrop{EnableFileDrop: true},
	})
	if err != nil {
		println("Erreur :", err.Error())
	}
}
