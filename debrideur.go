// Débrideur de torrents : quand la connexion bloque le BitTorrent (proxy, réseau mobile),
// un service en ligne (Real-Debrid, AllDebrid, TorBox) télécharge le torrent sur ses
// serveurs, puis donne des liens HTTPS directs. Ces liens passent par le proxy et sont
// ajoutés comme des téléchargements normaux (reprise, multi-connexions, vérification).
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/anacrolix/torrent/metainfo"
)

// LienDebride : un fichier prêt à télécharger en direct
type LienDebride struct {
	URL string
	Nom string
}

// appelAPI : requête JSON vers le service (passe par le proxy réglé)
func appelAPI(ctx context.Context, methode, adresse, cle string, corps io.Reader, typeCorps string, sortie any) error {
	req, err := http.NewRequestWithContext(ctx, methode, adresse, corps)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+cle)
	req.Header.Set("User-Agent", "Turbo-Downloader/"+Version)
	if typeCorps != "" {
		req.Header.Set("Content-Type", typeCorps)
	}
	r, err := client(60 * time.Second).Do(req)
	if err != nil {
		return errors.New(errCourt(err))
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if r.StatusCode == 401 || r.StatusCode == 403 {
		return errors.New("clé API refusée : vérifie-la dans Préférences > BitTorrent")
	}
	if r.StatusCode >= 400 {
		return fmt.Errorf("le service répond %d : %s", r.StatusCode, strings.TrimSpace(string(b[:min(len(b), 160)])))
	}
	if sortie == nil || len(b) == 0 {
		return nil
	}
	return json.Unmarshal(b, sortie)
}

// magnetDe : lien magnet du téléchargement (un .torrent est converti)
func magnetDe(d *DL) (string, error) {
	if strings.HasPrefix(strings.ToLower(d.URL), "magnet:") {
		return d.URL, nil
	}
	mi, err := metainfo.LoadFromFile(d.URL)
	if err != nil {
		return "", errors.New("fichier .torrent illisible")
	}
	info, err := mi.UnmarshalInfo()
	if err != nil {
		return "", errors.New("fichier .torrent illisible")
	}
	h := mi.HashInfoBytes()
	return mi.Magnet(&h, &info).String(), nil
}

// executerDebrideur : envoie le torrent au service, suit sa progression, puis ajoute les liens directs
func (g *Gestion) executerDebrideur(ctx context.Context, d *DL) {
	rg := lireReglages()
	magnet, err := magnetDe(d)
	if err != nil {
		g.erreur(d, err.Error())
		return
	}
	g.maj(d, func(d *DL) { d.Message = "Envoi au débrideur…" })
	suivi := func(pc float64, etat string) {
		g.maj(d, func(d *DL) {
			if d.Taille > 0 {
				d.Recu = int64(float64(d.Taille) * pc / 100)
			}
			d.Message = fmt.Sprintf("Débrideur : %s (%.0f %%) — le service télécharge pour toi", etat, pc)
		})
	}
	var liens []LienDebride
	switch rg.Debrideur {
	case "realdebrid":
		liens, err = realDebrid(ctx, rg.DebrideurCle, magnet, suivi)
	case "alldebrid":
		liens, err = allDebrid(ctx, rg.DebrideurCle, magnet, suivi)
	case "torbox":
		liens, err = torBox(ctx, rg.DebrideurCle, magnet, suivi)
	default:
		err = errors.New("aucun débrideur choisi")
	}
	if ctx.Err() != nil {
		return
	}
	if err != nil {
		g.erreur(d, "Débrideur : "+err.Error())
		return
	}
	if len(liens) == 0 {
		g.erreur(d, "Débrideur : aucun fichier renvoyé par le service")
		return
	}
	for _, l := range liens {
		g.ajouter(l.URL, d.Dossier, l.Nom, "", "", "")
	}
	g.maj(d, func(d *DL) {
		d.Etat, d.Fini, d.Vitesse = EtatTermine, time.Now().UnixMilli(), 0
		d.Recu = d.Taille
		d.Message = fmt.Sprintf("Débridé : %d fichier(s) ajouté(s) en téléchargement direct", len(liens))
	})
	g.toast("succes", fmt.Sprintf("%s : %d fichier(s) en téléchargement direct", d.Nom, len(liens)))
}

// debrideurPret : un service et sa clé sont réglés
func debrideurPret() bool {
	rg := lireReglages()
	return rg.Debrideur != "" && rg.DebrideurCle != ""
}

// debrider : bascule un torrent (même déjà commencé) vers le débrideur
func (g *Gestion) debrider(id string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if d := g.trouver(id); d != nil && d.Type == "torrent" && d.Etat != EtatTermine {
		if d.annuler != nil {
			d.annuler()
		}
		d.Debrider, d.Etat, d.Message, d.Vitesse = true, EtatAttente, "Confié au débrideur", 0
		g.sale = true
	}
}

// attendre5s : pause entre deux interrogations du service ; false si annulé
func attendre5s(ctx context.Context) bool { return patienter(ctx, 5*time.Second) }

// ---------- Real-Debrid (api.real-debrid.com, compte payant) ----------

func realDebrid(ctx context.Context, cle, magnet string, suivi func(float64, string)) ([]LienDebride, error) {
	const base = "https://api.real-debrid.com/rest/1.0"
	form := "application/x-www-form-urlencoded"
	var ajout struct {
		ID string `json:"id"`
	}
	if err := appelAPI(ctx, "POST", base+"/torrents/addMagnet", cle, strings.NewReader("magnet="+url.QueryEscape(magnet)), form, &ajout); err != nil {
		return nil, err
	}
	choisi := false
	for {
		var info struct {
			Statut   string   `json:"status"`
			Progres  float64  `json:"progress"`
			Liens    []string `json:"links"`
			Fichiers []any    `json:"files"`
		}
		if err := appelAPI(ctx, "GET", base+"/torrents/info/"+ajout.ID, cle, nil, "", &info); err != nil {
			return nil, err
		}
		switch info.Statut {
		case "waiting_files_selection":
			if !choisi {
				if err := appelAPI(ctx, "POST", base+"/torrents/selectFiles/"+ajout.ID, cle, strings.NewReader("files=all"), form, nil); err != nil {
					return nil, err
				}
				choisi = true
			}
		case "downloaded":
			var res []LienDebride
			for _, l := range info.Liens {
				var u struct {
					Download string `json:"download"`
					Nom      string `json:"filename"`
				}
				if err := appelAPI(ctx, "POST", base+"/unrestrict/link", cle, strings.NewReader("link="+url.QueryEscape(l)), form, &u); err != nil {
					return nil, err
				}
				res = append(res, LienDebride{u.Download, u.Nom})
			}
			return res, nil
		case "error", "magnet_error", "virus", "dead":
			return nil, errors.New("le service ne peut pas récupérer ce torrent (" + info.Statut + ")")
		}
		suivi(info.Progres, info.Statut)
		if !attendre5s(ctx) {
			return nil, ctx.Err()
		}
	}
}

// ---------- AllDebrid (api.alldebrid.com v4, compte payant) ----------

func allDebrid(ctx context.Context, cle, magnet string, suivi func(float64, string)) ([]LienDebride, error) {
	const base = "https://api.alldebrid.com/v4"
	agent := "agent=Turbo-Downloader"
	var ajout struct {
		Statut string `json:"status"`
		Data   struct {
			Magnets []struct {
				ID int64 `json:"id"`
			} `json:"magnets"`
		} `json:"data"`
		Erreur struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := appelAPI(ctx, "GET", base+"/magnet/upload?"+agent+"&magnets[]="+url.QueryEscape(magnet), cle, nil, "", &ajout); err != nil {
		return nil, err
	}
	if ajout.Statut != "success" || len(ajout.Data.Magnets) == 0 {
		return nil, errors.New("envoi refusé : " + ajout.Erreur.Message)
	}
	id := fmt.Sprint(ajout.Data.Magnets[0].ID)
	for {
		var st struct {
			Data struct {
				Magnets struct {
					Statut string  `json:"status"`
					Code   int     `json:"statusCode"`
					Recu   float64 `json:"downloaded"`
					Taille float64 `json:"size"`
					Liens  []struct {
						Lien string `json:"link"`
						Nom  string `json:"filename"`
					} `json:"links"`
				} `json:"magnets"`
			} `json:"data"`
		}
		if err := appelAPI(ctx, "GET", base+"/magnet/status?"+agent+"&id="+id, cle, nil, "", &st); err != nil {
			return nil, err
		}
		m := st.Data.Magnets
		if m.Code == 4 { // prêt
			var res []LienDebride
			for _, l := range m.Liens {
				var u struct {
					Data struct {
						Lien string `json:"link"`
						Nom  string `json:"filename"`
					} `json:"data"`
				}
				if err := appelAPI(ctx, "GET", base+"/link/unlock?"+agent+"&link="+url.QueryEscape(l.Lien), cle, nil, "", &u); err != nil {
					return nil, err
				}
				res = append(res, LienDebride{u.Data.Lien, u.Data.Nom})
			}
			return res, nil
		}
		if m.Code >= 5 {
			return nil, errors.New("le service ne peut pas récupérer ce torrent (" + m.Statut + ")")
		}
		pc := 0.0
		if m.Taille > 0 {
			pc = m.Recu / m.Taille * 100
		}
		suivi(pc, m.Statut)
		if !attendre5s(ctx) {
			return nil, ctx.Err()
		}
	}
}

// ---------- TorBox (api.torbox.app, offre gratuite limitée) ----------

func torBox(ctx context.Context, cle, magnet string, suivi func(float64, string)) ([]LienDebride, error) {
	const base = "https://api.torbox.app/v1/api"
	var corps bytes.Buffer
	mp := multipart.NewWriter(&corps)
	mp.WriteField("magnet", magnet)
	mp.Close()
	var ajout struct {
		Succes bool   `json:"success"`
		Detail string `json:"detail"`
		Data   struct {
			ID int64 `json:"torrent_id"`
		} `json:"data"`
	}
	if err := appelAPI(ctx, "POST", base+"/torrents/createtorrent", cle, &corps, mp.FormDataContentType(), &ajout); err != nil {
		return nil, err
	}
	if !ajout.Succes {
		return nil, errors.New("envoi refusé : " + ajout.Detail)
	}
	id := fmt.Sprint(ajout.Data.ID)
	for {
		var st struct {
			Data struct {
				Etat     string  `json:"download_state"`
				Progres  float64 `json:"progress"` // 0 à 1
				Fini     bool    `json:"download_finished"`
				Fichiers []struct {
					ID  int64  `json:"id"`
					Nom string `json:"short_name"`
				} `json:"files"`
			} `json:"data"`
		}
		if err := appelAPI(ctx, "GET", base+"/torrents/mylist?bypass_cache=true&id="+id, cle, nil, "", &st); err != nil {
			return nil, err
		}
		if st.Data.Fini {
			var res []LienDebride
			for _, f := range st.Data.Fichiers {
				var u struct {
					Data string `json:"data"`
				}
				q := fmt.Sprintf("/torrents/requestdl?token=%s&torrent_id=%s&file_id=%d", url.QueryEscape(cle), id, f.ID)
				if err := appelAPI(ctx, "GET", base+q, cle, nil, "", &u); err != nil {
					return nil, err
				}
				res = append(res, LienDebride{u.Data, f.Nom})
			}
			return res, nil
		}
		if strings.Contains(st.Data.Etat, "error") || st.Data.Etat == "stalled (no seeds)" {
			return nil, errors.New("le service ne peut pas récupérer ce torrent (" + st.Data.Etat + ")")
		}
		suivi(st.Data.Progres*100, st.Data.Etat)
		if !attendre5s(ctx) {
			return nil, ctx.Err()
		}
	}
}
