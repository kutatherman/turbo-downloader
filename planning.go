// Fonctions pensées pour les connexions chères ou instables :
//   - programmation : téléchargements seulement dans une plage horaire (forfait nuit…) ;
//   - plafond de données : arrêt quand la quantité du jour est atteinte ;
//   - surveillance du réseau : relance des téléchargements en erreur dès que la connexion revient ;
//   - action de fin de file : mise en veille ou arrêt du PC (une seule fois, avec 60 s pour annuler) ;
//   - rangement automatique des fichiers par type dans des sous-dossiers.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
)

// ---------- Programmation ----------

// minutesDe convertit « 23:30 » en minutes depuis minuit (-1 si invalide)
func minutesDe(s string) int {
	h, m, ok := strings.Cut(strings.TrimSpace(s), ":")
	hh, e1 := strconv.Atoi(h)
	mm, e2 := strconv.Atoi(m)
	if !ok || e1 != nil || e2 != nil || hh < 0 || hh > 23 || mm < 0 || mm > 59 {
		return -1
	}
	return hh*60 + mm
}

// dansPlage : l'heure t est dans la plage début → fin (qui peut passer minuit : 23:00 → 06:00)
func dansPlage(t time.Time, debut, fin string) bool {
	d, f := minutesDe(debut), minutesDe(fin)
	if d < 0 || f < 0 || d == f {
		return true
	}
	n := t.Hour()*60 + t.Minute()
	if d < f {
		return n >= d && n < f
	}
	return n >= d || n < f
}

// ---------- Consommation de données du jour ----------

type Consommation struct {
	Jour   string `json:"jour"` // AAAA-MM-JJ
	Octets int64  `json:"octets"`
}

type compteur struct {
	mu   sync.Mutex
	c    Consommation
	vus  map[string]int64 // dernière quantité reçue vue pour chaque téléchargement
	sale bool
}

var conso = &compteur{vus: map[string]int64{}}

func cheminConso() string { return filepath.Join(dossierAppli(), "consommation.json") }

func (c *compteur) charger() {
	if b, err := os.ReadFile(cheminConso()); err == nil {
		json.Unmarshal(b, &c.c)
	}
}

func (c *compteur) sauver() {
	c.mu.Lock()
	if !c.sale {
		c.mu.Unlock()
		return
	}
	b, _ := json.Marshal(c.c)
	c.sale = false
	c.mu.Unlock()
	os.WriteFile(cheminConso(), b, 0600)
}

// compter ajoute ce qui a été reçu depuis le dernier passage (appelé sous le verrou de Gestion)
func (c *compteur) compter(items []*DL) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if jour := time.Now().Format("2006-01-02"); c.c.Jour != jour {
		c.c, c.sale = Consommation{Jour: jour}, true
	}
	for _, d := range items {
		if d.Debrider {
			continue // la taille affichée est celle du service en ligne, pas des données reçues ici
		}
		avant, vu := c.vus[d.ID]
		c.vus[d.ID] = d.Recu
		// Premier passage (liste rechargée) ou compteur remis à zéro (2e flux d'une vidéo) : rien à compter
		if vu && d.Recu > avant {
			c.c.Octets += d.Recu - avant
			c.sale = true
		}
	}
}

func (c *compteur) lire() Consommation {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.c
}

// Consommation : affichée dans la barre d'état
func (a *App) Consommation() Consommation { return conso.lire() }

// ---------- Blocage : programmation et plafond ----------

// raisonBlocage : vide si les téléchargements peuvent tourner, sinon le message à afficher
func raisonBlocage(r Reglages) string {
	if r.PlafondActif && r.PlafondMo > 0 && conso.lire().Octets >= int64(r.PlafondMo)<<20 {
		return fmt.Sprintf("Plafond du jour atteint (%d Mo) : reprise demain", r.PlafondMo)
	}
	if r.ProgActive && !dansPlage(time.Now(), r.ProgDebut, r.ProgFin) {
		return "Programmé : reprise à " + strings.TrimSpace(r.ProgDebut)
	}
	return ""
}

// ---------- Surveillance du réseau ----------

// enLigne : une page de test Google répond « 204 » ; un portail captif (redirection vers une
// page de recharge de l'opérateur) renvoie autre chose et compte donc comme hors ligne
func enLigne() bool {
	r, err := client(10 * time.Second).Get("https://www.gstatic.com/generate_204")
	if err != nil {
		return false
	}
	r.Body.Close()
	return r.StatusCode == http.StatusNoContent
}

// surveillerReseau : toutes les 15 s ; au retour de la connexion, les erreurs sont relancées
func (a *App) surveillerReseau() {
	connecte := true
	for {
		ok := enLigne()
		if ok != connecte {
			connecte = ok
			wr.EventsEmit(a.ctx, "reseau", ok)
			if ok {
				if n := a.g.relancerErreurs(); n > 0 {
					a.g.toast("succes", fmt.Sprintf("Connexion revenue : %d téléchargement(s) relancé(s)", n))
				}
			}
		}
		time.Sleep(15 * time.Second)
	}
}

// relancerErreurs remet en file les téléchargements en erreur ; renvoie leur nombre
func (g *Gestion) relancerErreurs() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	n := 0
	for _, d := range g.items {
		if d.Etat == EtatErreur {
			d.Etat, d.Message = EtatAttente, "Connexion revenue : nouvel essai"
			n++
		}
	}
	if n > 0 {
		g.sale = true
	}
	return n
}

// ---------- Action de fin de file ----------

var procSetSuspendState = windows.NewLazySystemDLL("powrprof.dll").NewProc("SetSuspendState")

// lancerFin : 60 s pour annuler (fenêtre dans l'application + notification), puis veille ou arrêt.
// Le réglage repasse à « rien » : l'action ne se répète pas sans le vouloir.
func (a *App) lancerFin(action string) {
	r := lireReglages()
	r.FinAction = "rien"
	sauverReglages(r)
	wr.EventsEmit(a.ctx, "reglages", r)
	annuler := make(chan struct{})
	a.mu.Lock()
	a.annulerFin = annuler
	a.mu.Unlock()
	wr.EventsEmit(a.ctx, "finFile", action)
	texte := tr("Le PC va s'éteindre dans 60 s. Ouvre Turbo-Downloader pour annuler.", "The PC will shut down in 60 s. Open Turbo-Downloader to cancel.")
	if action == "veille" {
		texte = tr("Le PC va se mettre en veille dans 60 s. Ouvre Turbo-Downloader pour annuler.", "The PC will go to sleep in 60 s. Open Turbo-Downloader to cancel.")
	}
	bulle(tr("Téléchargements terminés", "Downloads finished"), texte)
	select {
	case <-annuler:
		return
	case <-time.After(60 * time.Second):
	}
	a.g.mu.Lock()
	a.g.sale = true
	a.g.mu.Unlock()
	a.g.sauver()
	conso.sauver()
	if action == "veille" {
		procSetSuspendState.Call(0, 0, 0)
		return
	}
	cmd := exec.Command("shutdown", "/s", "/t", "0")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	cmd.Run()
}

// AnnulerFin : bouton « Annuler » de la fenêtre de compte à rebours
func (a *App) AnnulerFin() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.annulerFin != nil {
		close(a.annulerFin)
		a.annulerFin = nil
	}
}

// ---------- Rangement par type ----------

// categories : sous-dossier (français, anglais) selon l'extension
var categories = []struct {
	fr, en string
	exts   string
}{
	{"Vidéos", "Videos", ".mp4.mkv.avi.mov.webm.flv.m4v.wmv.mpg.mpeg.3gp.ts"},
	{"Musique", "Music", ".mp3.wav.flac.m4a.ogg.aac.wma.opus"},
	{"Images", "Pictures", ".jpg.jpeg.png.gif.webp.svg.bmp.heic.tif.tiff"},
	{"Documents", "Documents", ".pdf.doc.docx.xls.xlsx.ppt.pptx.odt.ods.epub.txt.csv.rtf"},
	{"Archives", "Archives", ".zip.rar.7z.tar.gz.bz2.xz.iso.img"},
	{"Programmes", "Programs", ".exe.msi.apk.msix.appx.bat"},
}

// dossierRange : dossier de base + sous-dossier du type, si le rangement est actif
func dossierRange(base, nom string) string {
	r := lireReglages()
	if !r.Ranger {
		return base
	}
	ext := strings.ToLower(filepath.Ext(nom))
	if ext == "" {
		return base
	}
	for _, c := range categories {
		if strings.Contains(c.exts+".", ext+".") {
			return filepath.Join(base, tr(c.fr, c.en))
		}
	}
	return base
}
