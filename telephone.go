// Envoi de liens depuis un téléphone sur le même Wi-Fi : une petite page web servie par
// l'application (port 47121), protégée par un code à 6 chiffres. Le téléphone y colle un lien
// (trouvé sur WhatsApp, par exemple) et suit la progression des téléchargements.
// Sécurité : désactivé par défaut ; code exigé dans un en-tête (jamais dans l'adresse), comparé
// en temps constant ; 5 erreurs de code bloquent l'appareil 10 minutes ; aucune autorisation
// CORS : une page web ouverte ailleurs ne peut pas appeler ce service.
package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"sync"
	"time"
)

const portTelephone = 47121

//go:embed telephone.html
var pageTelephone []byte

type serveurTel struct {
	mu      sync.Mutex
	srv     *http.Server
	echecs  map[string]int       // erreurs de code par adresse IP
	bloques map[string]time.Time // adresse IP → fin du blocage
}

var tel = &serveurTel{echecs: map[string]int{}, bloques: map[string]time.Time{}}

// nouveauCode : 6 chiffres tirés au hasard (générateur cryptographique)
func nouveauCode() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(1000000))
	return fmt.Sprintf("%06d", n.Int64())
}

// adressesLocales : adresses du PC sur le réseau local, à taper sur le téléphone
func adressesLocales() []string {
	var out []string
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		adrs, _ := i.Addrs()
		for _, a := range adrs {
			if ipn, ok := a.(*net.IPNet); ok && ipn.IP.To4() != nil && ipn.IP.IsPrivate() {
				out = append(out, fmt.Sprintf("http://%s:%d", ipn.IP, portTelephone))
			}
		}
	}
	return out
}

// InfoTelephone : affichée dans les préférences
type InfoTelephone struct {
	Actif    bool     `json:"actif"`
	Adresses []string `json:"adresses"`
	Code     string   `json:"code"`
}

func (a *App) InfoTelephone() InfoTelephone {
	r := lireReglages()
	tel.mu.Lock()
	actif := tel.srv != nil
	tel.mu.Unlock()
	return InfoTelephone{Actif: actif, Adresses: adressesLocales(), Code: r.TelephoneCode}
}

// NouveauCodeTelephone : change le code (l'ancien ne marche plus)
func (a *App) NouveauCodeTelephone() string {
	r := lireReglages()
	r.TelephoneCode = nouveauCode()
	sauverReglages(r)
	return r.TelephoneCode
}

// majTelephone démarre ou arrête le service selon le réglage
func (a *App) majTelephone() {
	r := lireReglages()
	tel.mu.Lock()
	defer tel.mu.Unlock()
	if !r.Telephone {
		if tel.srv != nil {
			tel.srv.Shutdown(context.Background())
			tel.srv = nil
		}
		return
	}
	if tel.srv != nil {
		return
	}
	if r.TelephoneCode == "" {
		r.TelephoneCode = nouveauCode()
		sauverReglages(r)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, req *http.Request) {
		if !depuisReseauLocal(req) {
			http.Error(w, "réseau local seulement", http.StatusForbidden)
			return
		}
		if req.URL.Path != "/" {
			http.NotFound(w, req)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src 'self' data:")
		w.Write(pageTelephone)
	})
	mux.HandleFunc("/api/liste", a.telAutorise(a.telListe))
	mux.HandleFunc("/api/ajouter", a.telAutorise(a.telAjouter))
	srv := &http.Server{Addr: fmt.Sprintf(":%d", portTelephone), Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	ln, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		a.g.toast("erreur", fmt.Sprintf("Envoi depuis le téléphone impossible : port %d déjà utilisé", portTelephone))
		return
	}
	tel.srv = srv
	go srv.Serve(ln)
}

// depuisReseauLocal : le service ne répond qu'aux appareils du réseau local (Wi-Fi de la maison),
// même si le PC est directement relié à Internet
func depuisReseauLocal(req *http.Request) bool {
	h, _, _ := net.SplitHostPort(req.RemoteAddr)
	ip := net.ParseIP(h)
	return ip != nil && (ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast())
}

// telAutorise vérifie le code (en-tête X-Code) et bloque les essais au hasard
func (a *App) telAutorise(suite http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		if !depuisReseauLocal(req) {
			http.Error(w, "réseau local seulement", http.StatusForbidden)
			return
		}
		ip, _, _ := net.SplitHostPort(req.RemoteAddr)
		tel.mu.Lock()
		fin, bloque := tel.bloques[ip]
		if bloque && time.Now().Before(fin) {
			tel.mu.Unlock()
			http.Error(w, "trop d'essais : réessaie dans 10 minutes", http.StatusTooManyRequests)
			return
		}
		tel.mu.Unlock()
		code := lireReglages().TelephoneCode
		if code == "" || subtle.ConstantTimeCompare([]byte(req.Header.Get("X-Code")), []byte(code)) != 1 {
			tel.mu.Lock()
			if tel.echecs[ip]++; tel.echecs[ip] >= 5 {
				tel.bloques[ip], tel.echecs[ip] = time.Now().Add(10*time.Minute), 0
			}
			tel.mu.Unlock()
			http.Error(w, "code incorrect", http.StatusUnauthorized)
			return
		}
		tel.mu.Lock()
		delete(tel.echecs, ip)
		tel.mu.Unlock()
		w.Header().Set("Cache-Control", "no-store")
		suite(w, req)
	}
}

// telListe : les 30 téléchargements les plus récents, sans les liens ni les dossiers
func (a *App) telListe(w http.ResponseWriter, req *http.Request) {
	type ligne struct {
		Nom     string `json:"nom"`
		Etat    string `json:"etat"`
		Taille  int64  `json:"taille"`
		Recu    int64  `json:"recu"`
		Vitesse int64  `json:"vitesse"`
	}
	var out []ligne
	for i, d := range a.g.liste() {
		if i >= 30 {
			break
		}
		out = append(out, ligne{d.Nom, d.Etat, d.Taille, d.Recu, d.Vitesse})
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

// telAjouter : liens envoyés par le téléphone (fichiers, magnet, hébergeurs, vidéos)
func (a *App) telAjouter(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "POST attendu", http.StatusMethodNotAllowed)
		return
	}
	var corps struct {
		Liens string `json:"liens"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, req.Body, 64<<10)).Decode(&corps) != nil {
		http.Error(w, "requête invalide", http.StatusBadRequest)
		return
	}
	n := 0
	for _, l := range reLiensTexte.FindAllString(corps.Liens, 50) {
		if estVideo(l) {
			// Vidéo : meilleure qualité en MP4, comme le choix par défaut de la fenêtre « Vidéo »
			a.g.ajouterVideo(ChoixVideo{URL: l, Titre: l, Mode: "video", Format: "mp4"})
		} else {
			a.g.ajouter(l, "", "", "", "", "")
		}
		n++
	}
	if n > 0 {
		a.g.toast("succes", fmt.Sprintf("Reçu du téléphone : %d lien(s)", n))
		a.notifier("Turbo-Downloader", fmt.Sprintf(tr("Reçu du téléphone : %d lien(s)", "Received from phone: %d link(s)"), n))
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"ajoutes":%d}`, n)
}
