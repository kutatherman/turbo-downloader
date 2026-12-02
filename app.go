// API appelée par l'interface (JavaScript) via Wails : window.go.main.App.<Méthode>()
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v2/pkg/options"
	wr "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows/registry"
)

const Version = "2.3.0"

type App struct {
	ctx context.Context
	g   *Gestion

	mu              sync.Mutex
	majDispo        *InfoMaj      // nouvelle version trouvée sur GitHub
	annulerFin      chan struct{} // compte à rebours avant veille / arrêt
	fermetureVoulue atomic.Bool   // vrai : la croix ou « Quitter » ferme vraiment
	dejaReduite     bool          // la bulle « continue en arrière-plan » n'apparaît qu'une fois
}

func NewApp() *App {
	a := &App{g: nouvelleGestion()}
	a.g.app = a
	return a
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.g.ctx = ctx
	chargerReglages()
	conso.charger()
	a.g.charger()
	go a.g.boucle()
	a.demarrerCapture()
	a.demarrerZone()
	go a.surveillerReseau()
	go a.verifierMajAuto()
	go a.surveillerPressePapiers()
	abos.charger()
	go a.surveillerAbos()
	a.majTelephone()
	a.traiterArguments(os.Args[1:])
	wr.OnFileDrop(ctx, func(x, y int, chemins []string) { a.deposerFichiers(chemins) })
}

var reLiensTexte = regexp.MustCompile(`(?i)(?:https?://|magnet:\?)[^\s"'<>]+`)

// deposerFichiers : .torrent → ajouté directement ; fichier texte, page web ou raccourci
// Internet → les liens qu'il contient sont proposés dans la fenêtre « Ajouter ».
func (a *App) deposerFichiers(chemins []string) {
	var liens []string
	torrents := 0
	for _, c := range chemins {
		ext := strings.ToLower(filepath.Ext(c))
		if ext == ".torrent" {
			if debrideurPret() { // l'utilisateur choisit : BitTorrent ou débrideur
				wr.EventsEmit(a.ctx, "torrentChoix", map[string]string{"fichier": c})
				continue
			}
			if _, err := a.g.ajouterTorrentFichier(c, ""); err == nil {
				torrents++
			} else {
				a.g.toast("erreur", filepath.Base(c)+" : "+err.Error())
			}
			continue
		}
		f, err := os.Open(c)
		if err != nil {
			continue
		}
		contenu, _ := io.ReadAll(io.LimitReader(f, 4<<20))
		f.Close()
		liens = append(liens, reLiensTexte.FindAllString(string(contenu), -1)...)
	}
	if torrents > 0 {
		a.g.toast("succes", fmt.Sprintf("%d torrent(s) ajouté(s)", torrents))
	}
	if len(liens) > 0 {
		wr.EventsEmit(a.ctx, "liens", liens)
	} else if torrents == 0 {
		a.g.toast("erreur", "Aucun lien ni torrent trouvé dans ce fichier")
	}
}

// Avant fermeture : sauvegarde de la liste
func (a *App) shutdown(ctx context.Context) {
	a.g.mu.Lock()
	a.g.sale = true
	a.g.mu.Unlock()
	a.g.sauver()
	conso.sauver()
	retirerZone()
}

// Lancement d'une deuxième fois (double-clic sur un .torrent, lien magnet) : on transmet à la fenêtre ouverte
func (a *App) secondeInstance(d options.SecondInstanceData) {
	a.premierPlan()
	a.traiterArguments(d.Args)
}

func (a *App) traiterArguments(args []string) {
	for _, s := range args {
		// Lancé par l'installateur : préparer l'extension Chrome / Edge (après l'affichage de la fenêtre)
		if nav, ok := strings.CutPrefix(s, "--extension="); ok {
			go func() {
				time.Sleep(2 * time.Second)
				a.PreparerExtension(nav)
			}()
			continue
		}
		if debrideurPret() && (strings.HasPrefix(strings.ToLower(s), "magnet:") || strings.EqualFold(filepath.Ext(s), ".torrent")) {
			// Débrideur disponible : la fenêtre « Torrent » demande la méthode
			a.premierPlan()
			if strings.HasPrefix(strings.ToLower(s), "magnet:") {
				wr.EventsEmit(a.ctx, "torrentChoix", map[string]string{"magnet": s})
			} else {
				wr.EventsEmit(a.ctx, "torrentChoix", map[string]string{"fichier": s})
			}
			continue
		}
		switch {
		case strings.HasPrefix(strings.ToLower(s), "magnet:"):
			a.g.ajouter(s, "", "", "", "", "")
			a.g.toast("info", "Torrent ajouté")
		case strings.EqualFold(filepath.Ext(s), ".torrent"):
			if _, err := a.g.ajouterTorrentFichier(s, ""); err == nil {
				a.g.toast("info", "Torrent ajouté")
			}
		}
	}
}

// ---------- Méthodes exposées à l'interface ----------

func (a *App) Version() string               { return Version }
func (a *App) Langue() string                { return langueEffective() }
func (a *App) Liste() []DL                   { return a.g.liste() }
func (a *App) Reglages() Reglages            { return lireReglages() }
func (a *App) ReglagesDefaut() Reglages      { return reglagesParDefaut() }
func (a *App) DetecterProxy() DetectionProxy { return DetecterProxySysteme() }

func (a *App) EnregistrerReglages(r Reglages) error {
	// Le code du téléphone ne change que par « Nouveau code » : l'interface peut en avoir une copie ancienne
	r.TelephoneCode = lireReglages().TelephoneCode
	err := sauverReglages(r)
	a.majTelephone() // service téléphone activé ou coupé
	return err
}

// Ajouter : plusieurs liens (HTTP ou magnet) d'un coup ; renvoie le nombre ajouté
func (a *App) Ajouter(liens []string, dossier, referer, cookie, ua string) (int, error) {
	n := 0
	for _, l := range liens {
		l = strings.TrimSpace(l)
		low := strings.ToLower(l)
		if strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://") || strings.HasPrefix(low, "magnet:") {
			// Même fichier déjà en cours (lien expiré, bloqué) : on actualise son lien au lieu d'un doublon
			if d := a.g.memeFichier(l); d != nil && lireReglages().FichierExiste == "actualiser" && !strings.HasPrefix(low, "magnet:") {
				a.g.changerLien(d.ID, l)
				a.g.toast("succes", "Lien actualisé pour « "+d.Nom+" » : le téléchargement reprend où il en était")
				n++
				continue
			}
			a.g.ajouter(l, dossier, "", referer, cookie, ua)
			n++
		}
	}
	if n == 0 {
		return 0, errors.New("aucun lien http://, https:// ou magnet: valide")
	}
	return n, nil
}

// AjouterTorrents : fichier .torrent et/ou liens magnet, en BitTorrent direct ou par le débrideur
func (a *App) AjouterTorrents(chemin string, magnets []string, dossier string, debrider bool) error {
	var ajoutes []*DL
	if chemin != "" {
		d, err := a.g.ajouterTorrentFichier(chemin, dossier)
		if err != nil {
			return err
		}
		ajoutes = append(ajoutes, d)
	}
	for _, m := range magnets {
		ajoutes = append(ajoutes, a.g.ajouter(strings.TrimSpace(m), dossier, "", "", "", ""))
	}
	if debrider {
		for _, d := range ajoutes {
			a.g.maj(d, func(d *DL) { d.Debrider = true })
		}
	}
	return nil
}

func (a *App) Debrider(id string)  { a.g.debrider(id) }
func (a *App) DebrideurPret() bool { return debrideurPret() }

func (a *App) AnalyserPage(lien string) (Analyse, error) {
	return analyserPage(strings.TrimSpace(lien))
}

func (a *App) Pause(id string)                    { a.g.pause(id) }
func (a *App) Reprendre(id string)                { a.g.reprendre(id) }
func (a *App) ToutPause()                         { a.g.toutPause() }
func (a *App) ToutReprendre()                     { a.g.toutReprendre() }
func (a *App) Supprimer(id string, fichiers bool) { a.g.supprimer(id, fichiers) }
func (a *App) ViderTermines()                     { a.g.viderTermines() }
func (a *App) ChangerLien(id, lien string)        { a.g.changerLien(id, lien) }
func (a *App) OuvrirDossier(id string)            { ouvrirDansExplorateur(a.g.chemin(id)) }
func (a *App) OuvrirFichier(id string)            { ouvrirFichier(a.g.chemin(id)) }

func (a *App) ChoisirDossier(depart string) string {
	d, _ := wr.OpenDirectoryDialog(a.ctx, wr.OpenDialogOptions{Title: tr("Choisir le dossier", "Choose a folder"), DefaultDirectory: depart})
	return d
}

func (a *App) ChoisirTorrent() string {
	f, _ := wr.OpenFileDialog(a.ctx, wr.OpenDialogOptions{
		Title:   tr("Choisir un fichier .torrent", "Choose a .torrent file"),
		Filters: []wr.FileFilter{{DisplayName: tr("Fichiers torrent (*.torrent)", "Torrent files (*.torrent)"), Pattern: "*.torrent"}},
	})
	return f
}

// dossierExtensions : installé à côté du .exe ; en développement, dossier parent de build\
func dossierExtensions() string {
	exe, _ := os.Executable()
	for _, d := range []string{
		filepath.Join(filepath.Dir(exe), "extensions"),
		filepath.Join(filepath.Dir(filepath.Dir(exe)), "extensions"),
	} {
		if st, err := os.Stat(d); err == nil && st.IsDir() {
			return d
		}
	}
	return ""
}

func (a *App) OuvrirDossierExtensions() {
	if d := dossierExtensions(); d != "" {
		exec.Command("explorer", d).Start()
		return
	}
	a.g.toast("erreur", "Dossier des extensions introuvable : réinstalle l'application")
}

// PreparerExtension : ouvre la page des extensions de Chrome ou Edge et copie le chemin du
// dossier à charger. Le navigateur interdit l'installation automatique : l'utilisateur
// valide lui-même (mode développeur + « Charger l'extension non empaquetée »).
func (a *App) PreparerExtension(nav string) {
	exes := map[string]string{"chrome": "chrome.exe", "edge": "msedge.exe"}
	exe, ok := exes[nav]
	d := dossierExtensions()
	if !ok || d == "" {
		a.g.toast("erreur", "Dossier des extensions introuvable : réinstalle l'application")
		return
	}
	chemin := cheminNavigateur(exe)
	if chemin == "" {
		a.g.toast("erreur", "Navigateur introuvable sur ce PC")
		return
	}
	wr.ClipboardSetText(a.ctx, filepath.Join(d, "chromium"))
	page := map[string]string{"chrome": "chrome://extensions/", "edge": "edge://extensions/"}[nav]
	if err := exec.Command(chemin, page).Start(); err != nil {
		a.g.toast("erreur", "Lancement impossible : "+err.Error())
		return
	}
	a.g.toast("info", "Chemin du dossier copié : active le Mode développeur, « Charger l'extension non empaquetée », puis Ctrl+V et Entrée")
}

// cheminNavigateur lit l'emplacement déclaré à Windows (App Paths), utilisateur puis machine
func cheminNavigateur(exe string) string {
	for _, racine := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		k, err := registry.OpenKey(racine, `SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\`+exe, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		v, _, err := k.GetStringValue("")
		k.Close()
		if err == nil && v != "" {
			return strings.Trim(v, `"`)
		}
	}
	return ""
}

// ---------- Vidéos ----------

func (a *App) EtatOutils() EtatOutils { return etatOutils() }

// InstallerOutils : téléchargement en arrière-plan ; progression par l'évènement « outils »
func (a *App) InstallerOutils() {
	go func() {
		if err := a.installerOutils(); err != nil {
			wr.EventsEmit(a.ctx, "outils", map[string]any{"erreur": err.Error()})
			return
		}
		wr.EventsEmit(a.ctx, "outils", map[string]any{"fini": true})
	}()
}

func (a *App) AnalyserVideo(lien string, playlist bool) (InfoVideo, error) {
	return analyserVideo(strings.TrimSpace(lien), playlist, 0, func(etape string) { wr.EventsEmit(a.ctx, "analyse", etape) })
}

func (a *App) AjouterVideo(c ChoixVideo) {
	a.g.ajouterVideo(c)
}

func (a *App) EtatParDefaut() EtatDefaut    { return etatParDefaut() }
func (a *App) DefinirParDefaut() EtatDefaut { return definirParDefaut() }
func (a *App) CurlDisponible() bool         { return cheminCurl() != "" }

func (a *App) ChoisirProgramme() string {
	f, _ := wr.OpenFileDialog(a.ctx, wr.OpenDialogOptions{
		Title:   tr("Choisir un programme", "Choose a program"),
		Filters: []wr.FileFilter{{DisplayName: tr("Programmes (*.exe)", "Programs (*.exe)"), Pattern: "*.exe"}},
	})
	return f
}

func (a *App) OuvrirLien(u string) {
	if strings.HasPrefix(u, "https://") {
		wr.BrowserOpenURL(a.ctx, u)
	}
}
