// Mise au premier plan de la fenêtre. Windows interdit à une application en arrière-plan
// de prendre le focus (elle clignote seulement dans la barre des tâches) : on simule un
// appui sur Alt, ce qui lève ce verrou, puis on place la fenêtre devant les autres.
package main

import (
	"context"
	"os"
	"time"
	"unsafe"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
)

var (
	user32                  = windows.NewLazySystemDLL("user32.dll")
	procFindWindowW         = user32.NewProc("FindWindowW")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procBringWindowToTop    = user32.NewProc("BringWindowToTop")
	procKeybdEvent          = user32.NewProc("keybd_event")
)

const (
	vkMenu         = 0x12 // touche Alt
	keyeventfKeyUp = 0x0002
)

var (
	shell32           = windows.NewLazySystemDLL("shell32.dll")
	procExtractIconEx = shell32.NewProc("ExtractIconExW")
	procSendMessageW  = user32.NewProc("SendMessageW")
)

const (
	wmSetIcon = 0x0080
	iconSmall = 0
	iconBig   = 1
)

// fenetrePrincipale : la fenêtre Wails de l'application (classe + titre : un dossier de
// l'Explorateur nommé « Turbo-Downloader » porte le même titre)
func fenetrePrincipale() uintptr {
	classe, _ := windows.UTF16PtrFromString("wailsWindow")
	titre, _ := windows.UTF16PtrFromString("Turbo-Downloader")
	h, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(classe)), uintptr(unsafe.Pointer(titre)))
	return h
}

// iconeFenetre donne à la fenêtre l'icône contenue dans le .exe. Wails la cherche sous
// l'identifiant 3, absent de notre ressource : sans cet appel, la barre des tâches
// affiche l'icône du .exe gardée en cache par Windows (l'ancien logo).
func iconeFenetre(ctx context.Context) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	chemin, _ := windows.UTF16PtrFromString(exe)
	var grande, petite uintptr
	procExtractIconEx.Call(uintptr(unsafe.Pointer(chemin)), 0, uintptr(unsafe.Pointer(&grande)), uintptr(unsafe.Pointer(&petite)), 1)
	if hwnd := fenetrePrincipale(); hwnd != 0 {
		if grande != 0 {
			procSendMessageW.Call(hwnd, wmSetIcon, iconBig, grande)
		}
		if petite != 0 {
			procSendMessageW.Call(hwnd, wmSetIcon, iconSmall, petite)
		}
	}
}

func (a *App) premierPlan() {
	wr.WindowUnminimise(a.ctx)
	wr.WindowShow(a.ctx)
	// Toujours visible un court instant : passe devant le navigateur même si le focus est refusé
	wr.WindowSetAlwaysOnTop(a.ctx, true)
	if hwnd := fenetrePrincipale(); hwnd != 0 {
		procKeybdEvent.Call(vkMenu, 0, 0, 0)
		procKeybdEvent.Call(vkMenu, 0, keyeventfKeyUp, 0)
		procSetForegroundWindow.Call(hwnd)
		procBringWindowToTop.Call(hwnd)
	}
	go func() {
		time.Sleep(400 * time.Millisecond)
		wr.WindowSetAlwaysOnTop(a.ctx, false)
	}()
}
