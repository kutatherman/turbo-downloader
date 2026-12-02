// Abonnements : une chaîne ou une playlist suivie. Toutes les quelques heures, les nouvelles
// vidéos sont ajoutées à la file avec les choix faits à l'abonnement (qualité, format, langue
// audio). La file respecte la programmation : elles peuvent ne partir que la nuit.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Abonnement : chaîne ou playlist suivie
type Abonnement struct {
	ID      string     `json:"id"`
	URL     string     `json:"url"`
	Titre   string     `json:"titre"`
	Choix   ChoixVideo `json:"choix"`   // qualité, format, langue… appliqués aux nouvelles vidéos
	Vus     []string   `json:"vus"`     // vidéos déjà connues (clé du lien)
	Ajoute  int64      `json:"ajoute"`  // date de l'abonnement (ms)
	Verifie int64      `json:"verifie"` // dernière vérification (ms)
	Erreur  string     `json:"erreur"`  // dernier échec de vérification
}

const maxVus = 3000 // mémoire des vidéos connues par abonnement

type gestAbos struct {
	mu    sync.Mutex
	items []Abonnement
}

var abos = &gestAbos{}

func cheminAbos() string { return filepath.Join(dossierAppli(), "abonnements.json") }

func (g *gestAbos) charger() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if b, err := os.ReadFile(cheminAbos()); err == nil {
		json.Unmarshal(b, &g.items)
	}
}

// sauver : appelé sous verrou
func (g *gestAbos) sauver() {
	b, _ := json.MarshalIndent(g.items, "", " ")
	tmp := cheminAbos() + ".tmp"
	if os.WriteFile(tmp, b, 0600) == nil {
		os.Rename(tmp, cheminAbos())
	}
}

func (g *gestAbos) liste() []Abonnement {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]Abonnement(nil), g.items...)
}

// fusionner ajoute les abonnements d'une sauvegarde qui ne sont pas déjà suivis
func (g *gestAbos) fusionner(nouveaux []Abonnement) {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, n := range nouveaux {
		deja := false
		for _, a := range g.items {
			deja = deja || a.URL == n.URL
		}
		if !deja && n.URL != "" {
			n.ID = nouvelID()
			g.items = append(g.items, n)
		}
	}
	g.sauver()
}

// ---------- Méthodes exposées à l'interface ----------

func (a *App) Abonnements() []Abonnement { return abos.liste() }

// Suivre : abonnement à la chaîne ou playlist analysée ; les vidéos déjà listées ne sont pas
// téléchargées (seulement celles publiées ensuite)
func (a *App) Suivre(lien, titre string, choix ChoixVideo, dejaVues []string) {
	if l, chaine := lienChaine(lien); chaine {
		lien = l
	}
	vus := make([]string, 0, len(dejaVues))
	for _, v := range dejaVues {
		vus = append(vus, cleLien(v))
	}
	choix.URL, choix.Titre, choix.SousDossier = "", "", titre
	abos.mu.Lock()
	defer abos.mu.Unlock()
	for i, x := range abos.items {
		if x.URL == lien { // déjà suivi : on met seulement les choix à jour
			abos.items[i].Choix = choix
			abos.sauver()
			return
		}
	}
	abos.items = append(abos.items, Abonnement{
		ID: nouvelID(), URL: lien, Titre: titre, Choix: choix, Vus: vus,
		Ajoute: time.Now().UnixMilli(), Verifie: time.Now().UnixMilli(),
	})
	abos.sauver()
}

func (a *App) NePlusSuivre(id string) {
	abos.mu.Lock()
	defer abos.mu.Unlock()
	for i, x := range abos.items {
		if x.ID == id {
			abos.items = append(abos.items[:i], abos.items[i+1:]...)
			break
		}
	}
	abos.sauver()
}

// VerifierAbonnements : bouton « Vérifier maintenant » ; renvoie le nombre de vidéos ajoutées
func (a *App) VerifierAbonnements() int { return a.verifierAbos() }

// ---------- Vérification ----------

// surveillerAbos : première vérification 2 minutes après le démarrage, puis selon le réglage
func (a *App) surveillerAbos() {
	time.Sleep(2 * time.Minute)
	for {
		a.verifierAbos()
		h := lireReglages().AboHeures
		if h < 1 {
			h = 6
		}
		time.Sleep(time.Duration(h) * time.Hour)
	}
}

// verifierAbos regarde chaque abonnement et met les nouvelles vidéos en file
func (a *App) verifierAbos() int {
	total := 0
	for _, ab := range abos.liste() {
		// Chaîne : la plus récente en premier, 30 suffisent ; playlist : les nouvelles sont souvent à la fin
		limite := 0
		if _, chaine := lienChaine(ab.URL); chaine {
			limite = 30
		}
		info, err := analyserVideo(ab.URL, true, limite, func(string) {})
		vus := map[string]bool{}
		for _, v := range ab.Vus {
			vus[v] = true
		}
		var nouvelles []EntreeVideo
		if err == nil {
			for _, e := range info.Entrees {
				if !vus[cleLien(e.URL)] {
					nouvelles = append(nouvelles, e)
				}
			}
		}
		// Les chaînes listent la plus récente en premier : on ajoute de la plus ancienne à la plus récente
		for i := len(nouvelles) - 1; i >= 0; i-- {
			c := ab.Choix
			c.URL, c.Titre = nouvelles[i].URL, nouvelles[i].Titre
			if c.Titre == "" {
				c.Titre = c.URL
			}
			a.g.ajouterVideo(c)
		}
		abos.mu.Lock()
		for i := range abos.items {
			if abos.items[i].ID != ab.ID {
				continue
			}
			x := &abos.items[i]
			x.Verifie, x.Erreur = time.Now().UnixMilli(), ""
			if err != nil {
				x.Erreur = err.Error()
			}
			for _, e := range nouvelles {
				x.Vus = append(x.Vus, cleLien(e.URL))
			}
			if len(x.Vus) > maxVus {
				x.Vus = x.Vus[len(x.Vus)-maxVus:]
			}
		}
		abos.sauver()
		abos.mu.Unlock()
		if n := len(nouvelles); n > 0 {
			total += n
			a.g.toast("succes", fmt.Sprintf("%s : %d nouvelle(s) vidéo(s) ajoutée(s)", ab.Titre, n))
			a.notifier(tr("Nouvelles vidéos", "New videos"), fmt.Sprintf(tr("%s : %d nouvelle(s) vidéo(s)", "%s: %d new video(s)"), ab.Titre, n))
		}
	}
	wr.EventsEmit(a.ctx, "abonnements", abos.liste())
	return total
}
