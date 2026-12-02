// Téléchargement de torrents (liens magnet et fichiers .torrent) avec anacrolix/torrent.
// Pause = le torrent est retiré du client ; à la reprise les morceaux déjà présents
// sur le disque sont revérifiés puis le téléchargement continue là où il s'était arrêté.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/anacrolix/torrent/storage"
)

var (
	clientTorrent   *torrent.Client
	clientTorrentMu sync.Mutex
)

// obtenirClient démarre le moteur BitTorrent au premier besoin.
func obtenirClient() (*torrent.Client, error) {
	clientTorrentMu.Lock()
	defer clientTorrentMu.Unlock()
	if clientTorrent != nil {
		return clientTorrent, nil
	}
	cfg := torrent.NewDefaultClientConfig()
	cfg.DataDir = filepath.Join(dossierAppli(), "torrent-donnees")
	r := lireReglages()
	cfg.ListenPort = r.BTPort // 0 = port libre choisi par Windows
	cfg.Seed = r.BTPartager
	// Trackers HTTP(S) et sources web via le proxy réglé : sur certains réseaux, le tracker
	// n'est joignable que par le proxy (sinon : « recherche de pairs » sans fin)
	cfg.HTTPProxy = proxyCourant
	cfg.NoDHT = !r.BTDHT
	cfg.DisablePEX = !r.BTPEX
	cfg.NoDefaultPortForwarding = !r.BTUPnP
	switch r.BTChiffrement {
	case "exiger":
		cfg.HeaderObfuscationPolicy = torrent.HeaderObfuscationPolicy{Preferred: true, RequirePreferred: true}
	case "desactiver":
		cfg.HeaderObfuscationPolicy = torrent.HeaderObfuscationPolicy{Preferred: false, RequirePreferred: false}
	default:
		cfg.HeaderObfuscationPolicy = torrent.HeaderObfuscationPolicy{Preferred: true}
	}
	c, err := torrent.NewClient(cfg)
	if err != nil {
		return nil, err
	}
	clientTorrent = c
	return c, nil
}

// nomMagnet lit le nom affiché (paramètre dn) d'un lien magnet
func nomMagnet(lien string) string {
	if u, err := url.Parse(lien); err == nil {
		if dn := u.Query().Get("dn"); dn != "" {
			return nomFichierSur(dn, "")
		}
	}
	return "Torrent (recherche du nom…)"
}

// copierTorrent garde une copie du .torrent dans le dossier de l'application (pour reprendre plus tard)
func copierTorrent(src string) (string, error) {
	d := filepath.Join(dossierAppli(), "torrents")
	os.MkdirAll(d, 0755)
	dst := filepath.Join(d, nouvelID()+".torrent")
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	defer out.Close()
	_, err = io.Copy(out, io.LimitReader(in, 50<<20))
	return dst, err
}

// ajouterTorrentFichier met un fichier .torrent dans la file
func (g *Gestion) ajouterTorrentFichier(chemin, dossier string) (*DL, error) {
	mi, err := metainfo.LoadFromFile(chemin)
	if err != nil {
		return nil, errors.New("fichier .torrent illisible")
	}
	info, err := mi.UnmarshalInfo()
	if err != nil {
		return nil, errors.New("fichier .torrent invalide")
	}
	copie, err := copierTorrent(chemin)
	if err != nil {
		return nil, err
	}
	if dossier == "" {
		dossier = lireReglages().Dossier
	}
	d := &DL{
		ID: nouvelID(), Type: "torrent", URL: copie, Nom: nomFichierSur(info.BestName(), ""),
		Dossier: dossier, Taille: info.TotalLength(), Etat: EtatAttente, Message: "En attente",
		Ajoute: time.Now().UnixMilli(),
	}
	g.mu.Lock()
	g.items = append([]*DL{d}, g.items...)
	g.sale = true
	g.mu.Unlock()
	return d, nil
}

func (g *Gestion) executerTorrent(ctx context.Context, d *DL) {
	// Choisi pour ce torrent : le service télécharge à notre place, on récupère en HTTPS
	if d.Debrider {
		if !debrideurPret() {
			g.erreur(d, "Débrideur non configuré : menu ⚡ Débrideur")
			return
		}
		g.executerDebrideur(ctx, d)
		return
	}
	c, err := obtenirClient()
	if err != nil {
		g.erreur(d, "Moteur BitTorrent indisponible : "+err.Error())
		return
	}

	var spec *torrent.TorrentSpec
	if strings.HasPrefix(strings.ToLower(d.URL), "magnet:") {
		spec, err = torrent.TorrentSpecFromMagnetUri(d.URL)
	} else {
		var mi *metainfo.MetaInfo
		if mi, err = metainfo.LoadFromFile(d.URL); err == nil {
			spec, err = torrent.TorrentSpecFromMetaInfoErr(mi)
		}
	}
	if err != nil {
		g.erreur(d, "Torrent invalide : "+err.Error())
		return
	}
	if err := os.MkdirAll(d.Dossier, 0755); err != nil {
		g.erreur(d, "Dossier inaccessible : "+err.Error())
		return
	}
	stock := storage.NewFile(d.Dossier)
	spec.Storage = stock
	t, _, err := c.AddTorrentSpec(spec)
	if err != nil {
		stock.Close()
		g.erreur(d, "Ajout du torrent impossible : "+err.Error())
		return
	}
	// Arrêt (pause, suppression) : on retire le torrent du client
	defer func() {
		t.Drop()
		stock.Close()
	}()

	g.maj(d, func(d *DL) { d.Message = "Recherche des pairs et des informations…" })
	select {
	case <-t.GotInfo():
	case <-ctx.Done():
		return
	}
	g.maj(d, func(d *DL) {
		d.Nom = nomFichierSur(t.Name(), "")
		d.Taille = t.Length()
	})
	t.DownloadAll()

	tic := time.NewTicker(700 * time.Millisecond)
	defer tic.Stop()
	prec, dernier := t.BytesCompleted(), time.Now()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tic.C:
		}
		recu := t.BytesCompleted()
		vit := int64(float64(recu-prec) / time.Since(dernier).Seconds())
		if vit < 0 {
			vit = 0 // revérification des morceaux au démarrage
		}
		prec, dernier = recu, time.Now()
		pairs := t.Stats().ActivePeers
		g.maj(d, func(d *DL) {
			d.Recu, d.Vitesse, d.Pairs = recu, vit, pairs
			if pairs == 0 {
				d.Message = "Recherche de pairs…"
			} else {
				d.Message = fmt.Sprintf("Téléchargement depuis %d pair(s)", pairs)
			}
		})
		if recu >= t.Length() && t.Length() > 0 {
			g.maj(d, func(d *DL) { d.Message, d.Vitesse = "Torrent terminé (morceaux vérifiés)", 0 })
			g.apresTelechargement(d) // antivirus et automatisation
			g.maj(d, func(d *DL) { d.Etat, d.Fini = EtatTermine, time.Now().UnixMilli() })
			if lireReglages().Notifications {
				g.toast("succes", "Terminé : "+d.Nom)
			}
			if lireReglages().BTPartager {
				// Partage après la fin : on reste connecté jusqu'à la suppression ou la fermeture
				g.maj(d, func(d *DL) { d.Message += " · partage en cours" })
				<-ctx.Done()
			}
			return
		}
	}
}
