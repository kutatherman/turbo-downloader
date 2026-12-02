// Icône dans la zone de notification (près de l'horloge) et notifications Windows.
// Wails v2 n'en fournit pas : on passe directement par l'API Windows (Shell_NotifyIconW) avec
// une fenêtre invisible qui reçoit les clics. Fermer la fenêtre principale la cache seulement
// (réglage « Fermer = réduire ») : les téléchargements continuent en arrière-plan.
package main

import (
	"context"
	"os"
	"runtime"
	"sync"
	"unsafe"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
)

var (
	procShellNotifyIconW   = shell32.NewProc("Shell_NotifyIconW")
	procRegisterClassExW   = user32.NewProc("RegisterClassExW")
	procCreateWindowExW    = user32.NewProc("CreateWindowExW")
	procDefWindowProcW     = user32.NewProc("DefWindowProcW")
	procGetMessageW        = user32.NewProc("GetMessageW")
	procTranslateMessage   = user32.NewProc("TranslateMessage")
	procDispatchMessageW   = user32.NewProc("DispatchMessageW")
	procCreatePopupMenu    = user32.NewProc("CreatePopupMenu")
	procAppendMenuW        = user32.NewProc("AppendMenuW")
	procTrackPopupMenu     = user32.NewProc("TrackPopupMenu")
	procDestroyMenu        = user32.NewProc("DestroyMenu")
	procGetCursorPos       = user32.NewProc("GetCursorPos")
	procRegisterWindowMsgW = user32.NewProc("RegisterWindowMessageW")
	procGetForegroundWnd   = user32.NewProc("GetForegroundWindow")
	procPostMessageW       = user32.NewProc("PostMessageW")
)

const (
	nimAdd             = 0
	nimModify          = 1
	nimDelete          = 2
	nifMessage         = 0x01
	nifIcon            = 0x02
	nifTip             = 0x04
	nifInfo            = 0x10
	niifUser           = 0x04
	wmApp              = 0x8000
	wmIconeZone        = wmApp + 1
	wmCommand          = 0x0111
	wmClose            = 0x0010
	wmLButtonUp        = 0x0202
	wmLButtonDblClk    = 0x0203
	wmRButtonUp        = 0x0205
	ninBalloonUserClic = 0x0405
	mfString           = 0x0000
	mfSeparator        = 0x0800
	tpmRightButton     = 0x0002
	tpmReturnCmd       = 0x0100
	hwndMessage        = ^uintptr(2) // HWND_MESSAGE (-3) : fenêtre qui ne s'affiche jamais
)

// Commandes du menu clic droit
const (
	cmdOuvrir = iota + 1
	cmdToutPause
	cmdToutReprendre
	cmdQuitter
)

type notifyIconData struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         windows.GUID
	HBalloonIcon     uintptr
}

type wndClassEx struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type msgWin struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
}

// Zone : état de l'icône (une seule par application)
type Zone struct {
	mu              sync.Mutex
	hwnd            uintptr
	icone, grande   uintptr
	msgBarreRecreee uintptr // « TaskbarCreated » : l'Explorateur a redémarré, il faut remettre l'icône
	app             *App
}

var zone = &Zone{}

func copierUTF16(dst []uint16, s string) {
	u, _ := windows.UTF16FromString(s)
	if len(u) > len(dst) {
		u = append(u[:len(dst)-1], 0)
	}
	copy(dst, u)
}

func (z *Zone) donnees() notifyIconData {
	n := notifyIconData{HWnd: z.hwnd, UID: 1}
	n.CbSize = uint32(unsafe.Sizeof(n))
	return n
}

func (z *Zone) ajouter() {
	n := z.donnees()
	n.UFlags = nifMessage | nifIcon | nifTip
	n.UCallbackMessage = wmIconeZone
	n.HIcon = z.icone
	copierUTF16(n.SzTip[:], "Turbo-Downloader")
	procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&n)))
}

// demarrerZone crée l'icône sur un fil d'exécution réservé, qui garde sa boucle de messages
func (a *App) demarrerZone() {
	zone.app = a
	go func() {
		runtime.LockOSThread()
		exe, _ := os.Executable()
		chemin, _ := windows.UTF16PtrFromString(exe)
		procExtractIconEx.Call(uintptr(unsafe.Pointer(chemin)), 0, uintptr(unsafe.Pointer(&zone.grande)), uintptr(unsafe.Pointer(&zone.icone)), 1)

		classe, _ := windows.UTF16PtrFromString("TurboDownloaderZone")
		wc := wndClassEx{LpfnWndProc: windows.NewCallback(procZone), LpszClassName: classe}
		wc.CbSize = uint32(unsafe.Sizeof(wc))
		procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		hwnd, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(classe)), 0, 0, 0, 0, 0, 0, hwndMessage, 0, 0, 0)
		if hwnd == 0 {
			return
		}
		nomMsg, _ := windows.UTF16PtrFromString("TaskbarCreated")
		zone.msgBarreRecreee, _, _ = procRegisterWindowMsgW.Call(uintptr(unsafe.Pointer(nomMsg)))
		zone.mu.Lock()
		zone.hwnd = hwnd
		zone.ajouter()
		zone.mu.Unlock()

		var m msgWin
		for {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				return
			}
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}
	}()
}

// procZone reçoit les clics sur l'icône et les choix du menu
func procZone(hwnd, msg, wparam, lparam uintptr) uintptr {
	a := zone.app
	switch {
	case msg == wmIconeZone && (lparam == wmLButtonUp || lparam == wmLButtonDblClk || lparam == ninBalloonUserClic):
		go a.premierPlan()
		return 0
	case msg == wmIconeZone && lparam == wmRButtonUp:
		afficherMenuZone(hwnd)
		return 0
	case msg == wmCommand:
		switch wparam & 0xffff {
		case cmdOuvrir:
			go a.premierPlan()
		case cmdToutPause:
			go a.g.toutPause()
		case cmdToutReprendre:
			go a.g.toutReprendre()
		case cmdQuitter:
			go a.quitter()
		}
		return 0
	case msg == wmClose:
		return 0
	case zone.msgBarreRecreee != 0 && msg == zone.msgBarreRecreee:
		zone.mu.Lock()
		zone.ajouter()
		zone.mu.Unlock()
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, msg, wparam, lparam)
	return r
}

func afficherMenuZone(hwnd uintptr) {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)
	ajout := func(id uintptr, texte string) {
		p, _ := windows.UTF16PtrFromString(texte)
		procAppendMenuW.Call(menu, mfString, id, uintptr(unsafe.Pointer(p)))
	}
	ajout(cmdOuvrir, tr("Ouvrir Turbo-Downloader", "Open Turbo-Downloader"))
	procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	ajout(cmdToutPause, tr("Tout mettre en pause", "Pause all"))
	ajout(cmdToutReprendre, tr("Tout reprendre", "Resume all"))
	procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	ajout(cmdQuitter, tr("Quitter", "Quit"))
	var pt struct{ X, Y int32 }
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	// Sans ce passage au premier plan, le menu ne se ferme pas quand on clique ailleurs
	procSetForegroundWindow.Call(hwnd)
	cmd, _, _ := procTrackPopupMenu.Call(menu, tpmRightButton|tpmReturnCmd, uintptr(pt.X), uintptr(pt.Y), 0, hwnd, 0)
	if cmd != 0 {
		procPostMessageW.Call(hwnd, wmCommand, cmd, 0)
	}
}

// retirerZone enlève l'icône à la fermeture (sinon elle reste affichée jusqu'au survol)
func retirerZone() {
	zone.mu.Lock()
	defer zone.mu.Unlock()
	if zone.hwnd != 0 {
		n := zone.donnees()
		procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&n)))
		zone.hwnd = 0
	}
}

// bulle affiche une notification Windows au nom de l'application
func bulle(titre, texte string) {
	zone.mu.Lock()
	defer zone.mu.Unlock()
	if zone.hwnd == 0 {
		return
	}
	n := zone.donnees()
	n.UFlags = nifInfo
	n.DwInfoFlags = niifUser
	n.HBalloonIcon = zone.grande
	copierUTF16(n.SzInfoTitle[:], titre)
	copierUTF16(n.SzInfo[:], texte)
	procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&n)))
}

// fenetreActive : la fenêtre de l'application est devant les autres (l'utilisateur la regarde)
func fenetreActive() bool {
	hwnd := fenetrePrincipale()
	avant, _, _ := procGetForegroundWnd.Call()
	return hwnd != 0 && hwnd == avant
}

// notifier : notification Windows seulement si l'utilisateur ne regarde pas déjà la fenêtre
func (a *App) notifier(titre, texte string) {
	if !fenetreActive() {
		bulle(titre, texte)
	}
}

// avantFermeture : la croix cache la fenêtre au lieu de quitter, si le réglage le demande
func (a *App) avantFermeture(ctx context.Context) bool {
	if a.fermetureVoulue.Load() || !lireReglages().ZoneNotif {
		return false
	}
	wr.WindowHide(ctx)
	if !a.dejaReduite {
		a.dejaReduite = true
		bulle("Turbo-Downloader", tr("L'application continue en arrière-plan. Clic droit sur cette icône pour quitter.",
			"The application keeps running in the background. Right-click this icon to quit."))
	}
	return true
}

// quitter ferme vraiment l'application (menu de l'icône, mise à jour)
func (a *App) quitter() {
	a.fermetureVoulue.Store(true)
	wr.Quit(a.ctx)
}

// Quitter : appelé par l'interface
func (a *App) Quitter() { a.quitter() }
