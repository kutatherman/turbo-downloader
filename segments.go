// Téléchargement en plusieurs connexions : le fichier est découpé en morceaux téléchargés
// en parallèle (chaque morceau a sa propre requête Range). Quand une connexion a fini son
// morceau, elle reprend la moitié du plus gros morceau restant, pour que toutes travaillent
// jusqu'au bout. L'avancement de chaque morceau est noté dans <fichier>.part.seg : après une
// pause, une coupure ou un redémarrage du PC, chaque morceau repart exactement où il en était.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// Morceau : octets Deb..Fin (inclus) ; Recu = octets déjà écrits depuis Deb
type Morceau struct {
	Deb  int64 `json:"deb"`
	Fin  int64 `json:"fin"`
	Recu int64 `json:"recu"`
}

func (m *Morceau) reste() int64 { return m.Fin - m.Deb + 1 - m.Recu }

const tailleMinDecoupe = 1 << 20 // on ne coupe jamais un reste de moins de 1 Mo

// nombreConnexions : réglage borné entre 1 et 16
func (r Reglages) nombreConnexions() int {
	return min(max(r.Connexions, 1), 16)
}

// segmentsPossibles : vrai si ce téléchargement passe (ou est déjà passé) en multi-connexions
func segmentsPossibles(part string, total int64, code int) bool {
	if _, err := os.Stat(part + ".seg"); err == nil {
		return true // déjà commencé en morceaux : il faut finir de la même façon
	}
	rg := lireReglages()
	return rg.nombreConnexions() > 1 && rg.Moteur != "curl" && code == 206 &&
		total >= 4<<20 && fsize(part) == 0
}

// telechargerSegments renvoie true quand tout le fichier est reçu, false si annulé ou en erreur
func (g *Gestion) telechargerSegments(ctx context.Context, d *DL, lienCourant func() string, part string, total int64) bool {
	fichierSeg := part + ".seg"
	var morceaux []*Morceau
	if b, err := os.ReadFile(fichierSeg); err == nil {
		json.Unmarshal(b, &morceaux)
	}
	if len(morceaux) == 0 || fsize(part) != total {
		// Premier départ : fichier réservé à sa taille finale, découpé en parts égales
		n := int64(lireReglages().nombreConnexions())
		morceaux = nil
		taille := total / n
		for i := int64(0); i < n; i++ {
			fin := (i+1)*taille - 1
			if i == n-1 {
				fin = total - 1
			}
			morceaux = append(morceaux, &Morceau{Deb: i * taille, Fin: fin})
		}
	}
	f, err := os.OpenFile(part, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		g.erreur(d, "Écriture impossible : "+err.Error())
		return false
	}
	defer f.Close()
	if err := f.Truncate(total); err != nil {
		g.erreur(d, "Place insuffisante sur le disque : "+err.Error())
		return false
	}

	var mu sync.Mutex // protège morceaux (Fin et Recu)
	sauver := func() {
		mu.Lock()
		b, _ := json.Marshal(morceaux)
		mu.Unlock()
		os.WriteFile(fichierSeg, b, 0644)
	}
	recuTotal := func() int64 {
		mu.Lock()
		defer mu.Unlock()
		var s int64
		for _, m := range morceaux {
			s += m.Recu
		}
		return s
	}

	// prendreTravail : morceau non fini sans connexion ; sinon moitié du plus gros reste
	actifs := map[*Morceau]bool{}
	prendreTravail := func() *Morceau {
		mu.Lock()
		defer mu.Unlock()
		for _, m := range morceaux {
			if !actifs[m] && m.reste() > 0 {
				actifs[m] = true
				return m
			}
		}
		var gros *Morceau
		for _, m := range morceaux {
			if actifs[m] && (gros == nil || m.reste() > gros.reste()) {
				gros = m
			}
		}
		if gros == nil || gros.reste() < 2*tailleMinDecoupe {
			return nil
		}
		milieu := gros.Deb + gros.Recu + gros.reste()/2
		nouveau := &Morceau{Deb: milieu, Fin: gros.Fin}
		gros.Fin = milieu - 1 // la connexion de « gros » s'arrêtera à cette nouvelle limite
		morceaux = append(morceaux, nouveau)
		actifs[nouveau] = true
		return nouveau
	}

	ctxM, arreter := context.WithCancel(ctx)
	defer arreter()
	var errFatale atomic.Value // message d'erreur d'écriture (disque plein…)
	var connectes atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < len(morceaux) && i < lireReglages().nombreConnexions(); i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for m := prendreTravail(); m != nil && ctxM.Err() == nil; m = prendreTravail() {
				if msg := g.telechargerMorceau(ctxM, d, lienCourant, f, m, &mu, &connectes); msg != "" {
					errFatale.Store(msg)
					arreter()
				}
				mu.Lock()
				delete(actifs, m)
				mu.Unlock()
			}
		}()
	}

	// Suivi : progression, vitesse et sauvegarde des morceaux toutes les 700 ms
	fini := make(chan struct{})
	go func() { wg.Wait(); close(fini) }()
	tic := time.NewTicker(700 * time.Millisecond)
	defer tic.Stop()
	prec, quand, compteur := recuTotal(), time.Now(), 0
	for {
		select {
		case <-fini:
			sauver()
			if msg, _ := errFatale.Load().(string); msg != "" {
				g.erreur(d, msg)
				return false
			}
			if ctx.Err() != nil {
				return false
			}
			os.Remove(fichierSeg)
			return true
		case <-tic.C:
			r := recuTotal()
			vit := max(int64(float64(r-prec)/time.Since(quand).Seconds()), 0)
			prec, quand = r, time.Now()
			n := connectes.Load()
			g.maj(d, func(d *DL) {
				d.Recu, d.Vitesse = r, vit
				d.Message = fmt.Sprintf("Téléchargement — %d connexion(s) active(s)", n)
			})
			if compteur++; compteur%3 == 0 {
				sauver()
			}
		}
	}
}

// telechargerMorceau : télécharge un morceau, relance sans fin en cas de coupure.
// Renvoie un message seulement pour une erreur qui empêche de continuer (écriture disque).
func (g *Gestion) telechargerMorceau(ctx context.Context, d *DL, lienCourant func() string, f *os.File, m *Morceau, mu *sync.Mutex, connectes *atomic.Int32) string {
	limites := func() (pos, fin int64) {
		mu.Lock()
		defer mu.Unlock()
		return m.Deb + m.Recu, m.Fin
	}
	for {
		pos, fin := limites()
		if pos > fin || ctx.Err() != nil {
			return ""
		}
		req, err := requete(ctx, d, lienCourant())
		if err != nil {
			return "Lien invalide : clic droit > Changer le lien"
		}
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", pos, fin))
		r, err := client(0).Do(req)
		if err != nil || r.StatusCode != 206 {
			attente := 5 * time.Second
			if err == nil {
				r.Body.Close()
				if r.StatusCode == 403 || r.StatusCode == 404 || r.StatusCode == 410 {
					g.maj(d, func(d *DL) {
						d.Message = fmt.Sprintf("Lien expiré (code %d) : clic droit > Changer le lien. La partie reçue est gardée.", r.StatusCode)
					})
					attente = 10 * time.Second
				}
			}
			if !patienter(ctx, attente) {
				return ""
			}
			continue
		}

		connectes.Add(1)
		chien := time.AfterFunc(60*time.Second, func() { r.Body.Close() }) // plus rien pendant 60 s : on recoupe
		buf := make([]byte, 32*1024)
		var errEcriture error
		for {
			chien.Reset(60 * time.Second)
			n, e := r.Body.Read(buf)
			if n > 0 {
				pos, fin = limites() // la fin a pu être raccourcie par un partage de travail
				if utile := min(int64(n), fin-pos+1); utile > 0 {
					if _, errEcriture = f.WriteAt(buf[:utile], pos); errEcriture != nil {
						break
					}
					mu.Lock()
					m.Recu += utile
					mu.Unlock()
					g.lim.attendre(ctx, int(utile))
				}
				if pos+int64(n) > fin {
					break // morceau terminé
				}
			}
			if e != nil || ctx.Err() != nil {
				if e != nil && e != io.EOF && ctx.Err() == nil {
					patienter(ctx, 3*time.Second) // coupure : courte pause avant de reprendre ce morceau
				}
				break
			}
		}
		chien.Stop()
		r.Body.Close()
		connectes.Add(-1)
		if errEcriture != nil {
			return "Écriture impossible (disque plein ?) : " + errEcriture.Error()
		}
	}
}
