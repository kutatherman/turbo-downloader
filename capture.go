// Serveur local de capture : les extensions Chrome / Edge / Firefox y envoient les
// téléchargements interceptés. Il n'écoute que sur 127.0.0.1 et n'accepte que les
// requêtes venant d'une extension de navigateur (jamais d'une page web).
package main

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"path"
	"strings"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"
)

const portCapture = "47120"

// Demande envoyée par l'extension
type Capture struct {
	URL      string `json:"url"`
	Nom      string `json:"nom"`
	Referrer string `json:"referrer"`
	Cookie   string `json:"cookie"`
	UA       string `json:"userAgent"`
	Taille   int64  `json:"taille"`
	Video    bool   `json:"video"` // « vidéo de cette page » (clic droit)
}

// origineExtension : seules les extensions peuvent parler au serveur
func origineExtension(o string) bool {
	return strings.HasPrefix(o, "chrome-extension://") || strings.HasPrefix(o, "moz-extension://") || strings.HasPrefix(o, "extension://")
}

func (a *App) demarrerCapture() {
	mux := http.NewServeMux()
	entete := func(w http.ResponseWriter, r *http.Request) bool {
		// Une extension avec permission sur tous les sites peut ne pas envoyer d'Origin :
		// on l'accepte alors avec l'en-tête X-Telechargeur. Une page web, elle, envoie toujours
		// son Origin (et l'en-tête personnalisé déclenche une pré-vérification) : refusée.
		o := r.Header.Get("Origin")
		sansOrigine := o == "" && r.Header.Get("X-Telechargeur") == "1"
		if !origineExtension(o) && !sansOrigine {
			http.Error(w, "interdit", http.StatusForbidden)
			return false
		}
		w.Header().Set("Access-Control-Allow-Origin", o)
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Telechargeur")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST")
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return false
		}
		return true
	}

	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		if !entete(w, r) {
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "capture": lireReglages().Capture, "version": Version})
	})

	mux.HandleFunc("/ajouter", func(w http.ResponseWriter, r *http.Request) {
		if !entete(w, r) {
			return
		}
		if r.Method != http.MethodPost || r.Header.Get("X-Telechargeur") != "1" {
			http.Error(w, "méthode", http.StatusMethodNotAllowed)
			return
		}
		var c Capture
		if json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&c) != nil {
			http.Error(w, "requête invalide", http.StatusBadRequest)
			return
		}
		ok, raison := a.accepterCapture(c)
		json.NewEncoder(w).Encode(map[string]any{"ok": ok, "raison": raison})
	})

	ln, err := net.Listen("tcp", "127.0.0.1:"+portCapture)
	if err != nil {
		return // port occupé : la capture navigateur est indisponible
	}
	go http.Serve(ln, mux)
}

// accepterCapture applique les réglages puis ajoute (ou propose) le téléchargement.
func (a *App) accepterCapture(c Capture) (bool, string) {
	r := lireReglages()
	if !r.Capture {
		return false, "capture désactivée"
	}
	l := strings.ToLower(c.URL)
	if !(strings.HasPrefix(l, "http://") || strings.HasPrefix(l, "https://") || strings.HasPrefix(l, "magnet:")) {
		return false, "lien non pris en charge"
	}
	if r.CaptureTailleMinMo > 0 && c.Taille > 0 && c.Taille < int64(r.CaptureTailleMinMo)<<20 {
		return false, "fichier trop petit"
	}
	nom := c.Nom
	if nom == "" {
		nom = nomFichierSur("", c.URL)
	}
	ext := strings.ToLower(path.Ext(nom))
	for _, e := range strings.Split(r.CaptureIgnorer, ",") {
		if e = strings.ToLower(strings.TrimSpace(e)); e != "" && e == ext {
			return false, "extension ignorée"
		}
	}

	a.premierPlan()
	if c.Video || estVideo(c.URL) { // page avec une vidéo : la fenêtre « Vidéo » propose qualité et format
		wr.EventsEmit(a.ctx, "video", c.URL)
		return true, ""
	}
	if r.CaptureConfirmer {
		// L'interface ouvre la fenêtre « Ajouter » préremplie
		wr.EventsEmit(a.ctx, "capture", c)
		return true, ""
	}
	a.g.ajouter(c.URL, "", c.Nom, c.Referrer, c.Cookie, c.UA)
	a.g.toast("info", "Ajouté depuis le navigateur : "+nom)
	if d := a.DejaTelecharges([]string{c.URL}); len(d) > 0 {
		a.g.toast("erreur", "Attention : « "+d[0].Nom+" » avait déjà été téléchargé")
	}
	return true, ""
}
