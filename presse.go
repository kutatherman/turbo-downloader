// Surveillance du presse-papiers : quand on copie un lien de fichier, de vidéo, d'hébergeur ou
// un lien magnet, l'application propose de le télécharger (bandeau, plus une notification
// Windows si la fenêtre est cachée). Rien n'est ajouté sans un clic.
package main

import (
	"net/url"
	"path"
	"strings"
	"time"
	"unsafe"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
)

var (
	procGetClipboardSeq  = user32.NewProc("GetClipboardSequenceNumber")
	procOpenClipboard    = user32.NewProc("OpenClipboard")
	procCloseClipboard   = user32.NewProc("CloseClipboard")
	procGetClipboardData = user32.NewProc("GetClipboardData")
	kernel32             = windows.NewLazySystemDLL("kernel32.dll")
	procGlobalLock       = kernel32.NewProc("GlobalLock")
	procGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
)

const cfUnicodeText = 13

// textePressePapiers lit le texte copié (vide si ce n'est pas du texte ou si c'est trop long)
func textePressePapiers() string {
	if r, _, _ := procOpenClipboard.Call(0); r == 0 {
		return ""
	}
	defer procCloseClipboard.Call()
	h, _, _ := procGetClipboardData.Call(cfUnicodeText)
	if h == 0 {
		return ""
	}
	p, _, _ := procGlobalLock.Call(h)
	if p == 0 {
		return ""
	}
	defer procGlobalUnlock.Call(h)
	// Lecture jusqu'au zéro final, limitée à 4 096 caractères (un lien, pas un document)
	debut := *(*unsafe.Pointer)(unsafe.Pointer(&p)) // adresse mémoire renvoyée par Windows
	var u []uint16
	for i := 0; i < 4096; i++ {
		c := *(*uint16)(unsafe.Add(debut, i*2))
		if c == 0 {
			return windows.UTF16ToString(u)
		}
		u = append(u, c)
	}
	return ""
}

// lienInteressant : un seul lien, vers quelque chose qu'on télécharge (pas une page quelconque)
func lienInteressant(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" || strings.ContainsAny(s, " \n\t") {
		return false
	}
	l := strings.ToLower(s)
	if strings.HasPrefix(l, "magnet:?") {
		return true
	}
	if !strings.HasPrefix(l, "http://") && !strings.HasPrefix(l, "https://") {
		return false
	}
	if estVideo(s) || hebergeur(s) != "" {
		return true
	}
	u, err := url.Parse(s)
	return err == nil && extsFichiers[strings.ToLower(path.Ext(u.Path))]
}

// surveillerPressePapiers : regarde toutes les secondes si le contenu copié a changé
func (a *App) surveillerPressePapiers() {
	seq, _, _ := procGetClipboardSeq.Call()
	dernier := ""
	for range time.Tick(time.Second) {
		n, _, _ := procGetClipboardSeq.Call()
		if n == seq || !lireReglages().PressePapiers {
			seq = n
			continue
		}
		seq = n
		t := strings.TrimSpace(textePressePapiers())
		if t == dernier || !lienInteressant(t) || a.g.dejaDansLaListe(t) {
			continue
		}
		dernier = t
		wr.EventsEmit(a.ctx, "presse", t)
		a.notifier(tr("Lien copié", "Link copied"), tr("Clique ici pour le télécharger avec Turbo-Downloader.", "Click here to download it with Turbo-Downloader."))
	}
}

// dejaDansLaListe : le lien copié vient sans doute de l'application (« Copier le lien »)
func (g *Gestion) dejaDansLaListe(lien string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, d := range g.items {
		if d.URL == lien {
			return true
		}
	}
	return false
}
