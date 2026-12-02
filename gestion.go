// Gestionnaire de la file de téléchargements : liste persistante, planificateur
// (nombre de téléchargements simultanés), actions (pause, reprise, suppression…)
// et envoi régulier de l'état à l'interface.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
)

// États possibles d'un téléchargement
const (
	EtatAttente = "attente"
	EtatEnCours = "encours"
	EtatPause   = "pause"
	EtatVerif   = "verification"
	EtatTermine = "termine"
	EtatErreur  = "erreur"
)

// DL : un téléchargement (HTTP ou torrent)
type DL struct {
	ID      string `json:"id"`
	Type    string `json:"type"` // "http", "torrent" ou "video"
	URL     string `json:"url"`  // lien HTTP, lien magnet ou chemin du .torrent conservé
	Nom     string `json:"nom"`
	NomAuto bool   `json:"nomAuto"` // nom déduit du lien : peut être corrigé par le serveur
	Dossier string `json:"dossier"`
	Taille  int64  `json:"taille"` // -1 si inconnue
	Recu    int64  `json:"recu"`
	Vitesse int64  `json:"vitesse"` // octets/s
	Etat    string `json:"etat"`
	Message string `json:"message"`
	Pairs   int    `json:"pairs"`
	SHA256  string `json:"sha256"`
	Ajoute  int64  `json:"ajoute"` // horodatage en millisecondes
	Fini    int64  `json:"fini"`

	// En-têtes transmis par l'extension du navigateur (sessions, liens protégés)
	Referer string `json:"referer"`
	Cookie  string `json:"cookie"`
	UA      string `json:"ua"`

	// Vidéo : choix de qualité/format (ChoixVideo en JSON)
	Video string `json:"video,omitempty"`

	// Torrent confié au débrideur (choix de l'utilisateur à l'ajout ou par clic droit)
	Debrider bool `json:"debrider,omitempty"`

	// Lien direct déduit d'un lien d'hébergeur (Google Drive, Mediafire…), recalculé à chaque départ
	Direct string `json:"-"`

	annuler context.CancelFunc
}

type Gestion struct {
	mu    sync.Mutex
	items []*DL
	sale  bool // la liste a changé depuis la dernière sauvegarde
	ctx   context.Context
	lim   *Limiteur
	app   *App
}

func nouvelleGestion() *Gestion {
	return &Gestion{lim: &Limiteur{}}
}

func nouvelID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func cheminListe() string { return filepath.Join(dossierAppli(), "liste.json") }

func (g *Gestion) charger() {
	b, err := os.ReadFile(cheminListe())
	if err != nil {
		return
	}
	var items []*DL
	if json.Unmarshal(b, &items) != nil {
		return
	}
	for _, d := range items {
		// Ce qui tournait à la fermeture reprend automatiquement
		if d.Etat == EtatEnCours || d.Etat == EtatVerif {
			d.Etat = EtatAttente
		}
		d.Vitesse = 0
	}
	g.items = items
}

func (g *Gestion) sauver() {
	g.mu.Lock()
	if !g.sale {
		g.mu.Unlock()
		return
	}
	b, _ := json.MarshalIndent(g.items, "", " ")
	g.sale = false
	g.mu.Unlock()
	tmp := cheminListe() + ".tmp"
	if os.WriteFile(tmp, b, 0600) == nil {
		os.Rename(tmp, cheminListe())
	}
}

// Instantané de la liste, pour l'interface
func (g *Gestion) liste() []DL {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := make([]DL, len(g.items))
	for i, d := range g.items {
		out[i] = *d
		out[i].annuler = nil
		out[i].Cookie = "" // inutile côté interface
	}
	return out
}

func (g *Gestion) trouver(id string) *DL {
	for _, d := range g.items {
		if d.ID == id {
			return d
		}
	}
	return nil
}

// maj modifie un téléchargement sous verrou
func (g *Gestion) maj(d *DL, f func(d *DL)) {
	g.mu.Lock()
	f(d)
	g.sale = true
	g.mu.Unlock()
}

func (g *Gestion) toast(genre, msg string) {
	if g.ctx != nil {
		wr.EventsEmit(g.ctx, "toast", map[string]string{"genre": genre, "msg": msg})
	}
}

// termine : message de fin dans l'application et notification Windows si la fenêtre est cachée
func (g *Gestion) termine(d *DL) {
	if !lireReglages().Notifications {
		return
	}
	g.toast("succes", "Terminé : "+d.Nom)
	if g.app != nil {
		g.app.notifier(tr("Téléchargement terminé", "Download complete"), d.Nom)
	}
}

// Anti-veille Windows (kernel32.SetThreadExecutionState)
var procSetThreadExecutionState = windows.NewLazySystemDLL("kernel32.dll").NewProc("SetThreadExecutionState")

const (
	esContinuous     = 0x80000000
	esSystemRequired = 0x00000001
)

// boucle : planificateur + rafraîchissement de l'interface + sauvegarde
func (g *Gestion) boucle() {
	// L'anti-veille Windows est lié au fil d'exécution : on garde toujours le même
	runtime.LockOSThread()
	veilleBloquee := false
	occupe := false    // des téléchargements restaient à faire au passage précédent
	blocagePrec := "-" // dernier motif envoyé à l'interface
	tic := time.NewTicker(600 * time.Millisecond)
	n := 0
	for range tic.C {
		r := lireReglages()
		g.lim.regler(int64(r.limiteKo()) * 1024)

		g.mu.Lock()
		conso.compter(g.items)
		blocage := raisonBlocage(r)
		actifs, restants := 0, 0
		for _, d := range g.items {
			switch d.Etat {
			case EtatEnCours, EtatVerif:
				actifs++
				restants++
				// Hors de la plage horaire ou plafond atteint : on arrête, la reprise se fera seule
				if blocage != "" && d.Etat == EtatEnCours && d.annuler != nil {
					d.annuler()
					d.Etat, d.Message, d.Vitesse = EtatAttente, blocage, 0
					g.sale = true
					actifs--
				}
			case EtatAttente:
				restants++
				if blocage != "" && d.Message != blocage {
					d.Message = blocage
					g.sale = true
				}
			}
		}
		for _, d := range g.items {
			if actifs >= r.MaxSimultanes || blocage != "" {
				break
			}
			if d.Etat == EtatAttente {
				g.demarrer(d)
				actifs++
			}
		}
		g.mu.Unlock()

		if blocage != blocagePrec {
			blocagePrec = blocage
			wr.EventsEmit(g.ctx, "blocage", blocage)
		}
		// File terminée : veille ou arrêt du PC si demandé (une seule fois)
		if occupe && restants == 0 && r.FinAction != "" && r.FinAction != "rien" && g.app != nil {
			go g.app.lancerFin(r.FinAction)
		}
		occupe = restants > 0

		// Empêche la mise en veille tant qu'un téléchargement tourne
		if veut := r.EmpecherVeille && actifs > 0; veut != veilleBloquee {
			etat := uintptr(esContinuous)
			if veut {
				etat |= esSystemRequired
			}
			procSetThreadExecutionState.Call(etat)
			veilleBloquee = veut
		}

		wr.EventsEmit(g.ctx, "liste", g.liste())
		if n++; n%5 == 0 {
			g.sauver()
		}
		if n%50 == 0 {
			conso.sauver()
		}
	}
}

// demarrer lance un téléchargement (appelé sous verrou)
func (g *Gestion) demarrer(d *DL) {
	ctx, annuler := context.WithCancel(context.Background())
	d.annuler = annuler
	d.Etat = EtatEnCours
	d.Message = "Connexion…"
	g.sale = true
	switch d.Type {
	case "torrent":
		go g.executerTorrent(ctx, d)
	case "video":
		go g.executerVideo(ctx, d)
	default:
		go g.executerHTTP(ctx, d)
	}
}

// Ajouter met un téléchargement HTTP ou magnet dans la file.
func (g *Gestion) ajouter(lien, dossier, nom, referer, cookie, ua string) *DL {
	// Dossier par défaut (pas choisi exprès) : le rangement par type peut s'appliquer
	parDefaut := dossier == "" || strings.EqualFold(filepath.Clean(dossier), filepath.Clean(lireReglages().Dossier))
	if dossier == "" {
		dossier = lireReglages().Dossier
	}
	d := &DL{
		ID: nouvelID(), URL: lien, Dossier: dossier, Taille: -1, Etat: EtatAttente,
		Ajoute: time.Now().UnixMilli(), Referer: referer, Cookie: cookie, UA: ua,
	}
	if strings.HasPrefix(strings.ToLower(lien), "magnet:") {
		d.Type = "torrent"
		d.Nom = nomMagnet(lien)
		d.Message = "En attente"
	} else {
		d.Type = "http"
		d.Nom, d.NomAuto = nomFichierSur(nom, lien), nom == ""
		if nom == "" && hebergeur(lien) != "" {
			d.Nom = nomProvisoire(lien) // le vrai nom arrive avec la réponse du serveur
		}
		d.Message = "En attente"
		if parDefaut {
			d.Dossier = dossierRange(d.Dossier, d.Nom)
		}
	}
	g.mu.Lock()
	if d.Type == "http" {
		d.Nom = g.nomLibre(d.Dossier, d.Nom)
	}
	g.items = append([]*DL{d}, g.items...)
	g.sale = true
	g.mu.Unlock()
	return d
}

// nomLibre évite d'écraser un fichier existant ou un autre téléchargement (sous verrou)
func (g *Gestion) nomLibre(dossier, nom string) string {
	if lireReglages().FichierExiste == "ecraser" {
		return nom
	}
	pris := func(n string) bool {
		if _, err := os.Stat(filepath.Join(dossier, n)); err == nil {
			return true
		}
		for _, d := range g.items {
			if d.Type == "http" && strings.EqualFold(d.Nom, n) && strings.EqualFold(d.Dossier, dossier) && d.Etat != EtatTermine {
				return true
			}
		}
		return false
	}
	if !pris(nom) {
		return nom
	}
	ext := filepath.Ext(nom)
	base := strings.TrimSuffix(nom, ext)
	for i := 1; ; i++ {
		n := fmt.Sprintf("%s (%d)%s", base, i, ext)
		if !pris(n) {
			return n
		}
	}
}

func (g *Gestion) pause(id string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if d := g.trouver(id); d != nil && (d.Etat == EtatEnCours || d.Etat == EtatAttente) {
		if d.annuler != nil {
			d.annuler()
		}
		d.Etat, d.Message, d.Vitesse = EtatPause, "En pause", 0
		g.sale = true
	}
}

func (g *Gestion) reprendre(id string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if d := g.trouver(id); d != nil && (d.Etat == EtatPause || d.Etat == EtatErreur) {
		d.Etat, d.Message = EtatAttente, "En attente"
		g.sale = true
	}
}

func (g *Gestion) toutPause() {
	for _, d := range g.liste() {
		g.pause(d.ID)
	}
}

func (g *Gestion) toutReprendre() {
	for _, d := range g.liste() {
		g.reprendre(d.ID)
	}
}

// supprimer retire de la liste ; avecFichiers efface aussi les données sur le disque.
func (g *Gestion) supprimer(id string, avecFichiers bool) {
	g.mu.Lock()
	var d *DL
	for i, x := range g.items {
		if x.ID == id {
			d = x
			g.items = append(g.items[:i], g.items[i+1:]...)
			break
		}
	}
	g.sale = true
	g.mu.Unlock()
	if d == nil {
		return
	}
	if d.annuler != nil {
		d.annuler()
	}
	if !avecFichiers || d.Nom == "" || filepath.Base(d.Nom) != d.Nom {
		return // nom vide ou suspect : on ne touche à rien
	}
	go func() {
		time.Sleep(time.Second) // laisse le moteur fermer ses fichiers
		chemin := filepath.Join(d.Dossier, d.Nom)
		if d.Type == "torrent" {
			os.RemoveAll(chemin)
		} else {
			os.Remove(chemin)
			os.Remove(chemin + ".part")
			os.Remove(chemin + ".part.seg")
		}
	}()
}

func (g *Gestion) viderTermines() {
	g.mu.Lock()
	garde := g.items[:0]
	for _, d := range g.items {
		if d.Etat != EtatTermine {
			garde = append(garde, d)
		}
	}
	g.items = garde
	g.sale = true
	g.mu.Unlock()
}

// changerLien remplace un lien expiré ; la partie déjà reçue est conservée.
func (g *Gestion) changerLien(id, lien string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if d := g.trouver(id); d != nil && d.Type == "http" {
		d.URL, d.Direct = strings.TrimSpace(lien), ""
		// En cours mais bloqué sur l'ancien lien : on coupe tout de suite, il repart avec le nouveau
		if d.Etat == EtatEnCours && d.annuler != nil {
			d.annuler()
		}
		if d.Etat == EtatErreur || d.Etat == EtatPause || d.Etat == EtatEnCours {
			d.Etat = EtatAttente
		}
		d.Message, d.Vitesse = "Lien actualisé : reprise là où le téléchargement s'était arrêté", 0
		g.sale = true
	}
}

// memeFichier : téléchargement HTTP non terminé qui correspond à ce lien, soit par la même
// adresse sans les paramètres (?token=… des liens expirants), soit par le même nom de fichier.
func (g *Gestion) memeFichier(lien string) *DL {
	sansParam := func(l string) string {
		u, err := url.Parse(l)
		if err != nil {
			return l
		}
		return strings.ToLower(u.Host) + u.Path
	}
	cle, nom := sansParam(lien), strings.ToLower(nomFichierSur("", lien))
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, d := range g.items {
		if d.Type != "http" || d.Etat == EtatTermine || d.Etat == EtatVerif {
			continue
		}
		if sansParam(d.URL) == cle || (nom != "fichier" && strings.ToLower(d.Nom) == nom) {
			return d
		}
	}
	return nil
}

func (g *Gestion) chemin(id string) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	if d := g.trouver(id); d != nil {
		return filepath.Join(d.Dossier, d.Nom)
	}
	return ""
}

func ouvrirDansExplorateur(chemin string) {
	if _, err := os.Stat(chemin); err == nil {
		exec.Command("explorer", "/select,", chemin).Start()
		return
	}
	exec.Command("explorer", filepath.Dir(chemin)).Start()
}

func ouvrirFichier(chemin string) {
	exec.Command("rundll32", "url.dll,FileProtocolHandler", chemin).Start()
}

// ---------- Limiteur de vitesse global (seau à jetons) ----------

type Limiteur struct {
	mu      sync.Mutex
	debit   int64 // octets/s, 0 = illimité
	jetons  float64
	dernier time.Time
}

func (l *Limiteur) regler(debit int64) {
	l.mu.Lock()
	if debit != l.debit {
		l.debit, l.jetons, l.dernier = debit, 0, time.Now()
	}
	l.mu.Unlock()
}

// attendre bloque le temps nécessaire pour respecter le débit maximal.
func (l *Limiteur) attendre(ctx context.Context, n int) {
	l.mu.Lock()
	if l.debit <= 0 {
		l.mu.Unlock()
		return
	}
	now := time.Now()
	l.jetons += now.Sub(l.dernier).Seconds() * float64(l.debit)
	if l.jetons > float64(l.debit) {
		l.jetons = float64(l.debit)
	}
	l.dernier = now
	l.jetons -= float64(n)
	attente := time.Duration(0)
	if l.jetons < 0 {
		attente = time.Duration(-l.jetons / float64(l.debit) * float64(time.Second))
	}
	l.mu.Unlock()
	if attente > 0 {
		select {
		case <-time.After(attente):
		case <-ctx.Done():
		}
	}
}
