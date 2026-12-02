// Mises à jour automatiques :
//   - de l'application, d'après la dernière « Release » publiée sur GitHub (installateur téléchargé
//     avec reprise, vérifié par sa taille et son empreinte SHA-256, puis lancé en mode silencieux) ;
//   - de yt-dlp, une fois par semaine : YouTube change souvent et une vieille version cesse de marcher.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
)

const (
	depotGitHub     = "kutatherman/turbo-downloader"
	nomInstallateur = "Turbo-Downloader-Setup.exe"
)

// InfoMaj : nouvelle version disponible, envoyée à l'interface
type InfoMaj struct {
	Version string `json:"version"`
	Notes   string `json:"notes"`
	URL     string `json:"url"`
	Taille  int64  `json:"taille"`
	SHA256  string `json:"-"` // empreinte publiée par GitHub (vide sur les anciennes versions)
}

type releaseGitHub struct {
	Tag    string `json:"tag_name"`
	Notes  string `json:"body"`
	Assets []struct {
		Nom    string `json:"name"`
		URL    string `json:"browser_download_url"`
		Taille int64  `json:"size"`
		Digest string `json:"digest"` // « sha256:… »
	} `json:"assets"`
}

// derniereRelease lit la dernière version publiée d'un dépôt GitHub (passe par le proxy réglé)
func derniereRelease(depot string) (releaseGitHub, error) {
	var rel releaseGitHub
	req, _ := http.NewRequest("GET", "https://api.github.com/repos/"+depot+"/releases/latest", nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Turbo-Downloader/"+Version)
	r, err := client(30 * time.Second).Do(req)
	if err != nil {
		return rel, errors.New(errCourt(err))
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return rel, fmt.Errorf("GitHub : code %d", r.StatusCode)
	}
	return rel, json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&rel)
}

// plusRecente : vrai si la version a (« 2.3.0 » ou « v2.3.0 ») dépasse b
func plusRecente(a, b string) bool {
	pa := strings.Split(strings.TrimPrefix(a, "v"), ".")
	pb := strings.Split(strings.TrimPrefix(b, "v"), ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(pb[i])
		}
		if x != y {
			return x > y
		}
	}
	return false
}

// rechercherMaj : nouvelle version de l'application, ou nil si elle est à jour
func rechercherMaj() (*InfoMaj, error) {
	rel, err := derniereRelease(depotGitHub)
	if err != nil {
		return nil, err
	}
	if !plusRecente(rel.Tag, Version) {
		return nil, nil
	}
	for _, a := range rel.Assets {
		if a.Nom == nomInstallateur {
			return &InfoMaj{
				Version: strings.TrimPrefix(rel.Tag, "v"), Notes: rel.Notes, URL: a.URL,
				Taille: a.Taille, SHA256: strings.TrimPrefix(a.Digest, "sha256:"),
			}, nil
		}
	}
	return nil, errors.New("installateur absent de la dernière version")
}

// verifierMajAuto : au démarrage puis une fois par jour, si le réglage est actif
func (a *App) verifierMajAuto() {
	time.Sleep(20 * time.Second) // laisse démarrer les téléchargements d'abord
	for {
		if lireReglages().MajAuto {
			if m, err := rechercherMaj(); err == nil && m != nil {
				a.majDispo = m
				wr.EventsEmit(a.ctx, "majApp", m)
				a.notifier(tr("Mise à jour disponible", "Update available"),
					tr("Turbo-Downloader "+m.Version+" est prêt à être installé.", "Turbo-Downloader "+m.Version+" is ready to install."))
			}
			a.majYtdlp(false)
		}
		time.Sleep(24 * time.Hour)
	}
}

// VerifierMiseAJour : bouton « Rechercher une mise à jour » des préférences
func (a *App) VerifierMiseAJour() (*InfoMaj, error) {
	m, err := rechercherMaj()
	if m != nil {
		a.majDispo = m
	}
	return m, err
}

// InstallerMiseAJour télécharge l'installateur (progression : évènement « majProgres »),
// le vérifie, le lance en mode silencieux puis ferme l'application pour qu'il la remplace.
func (a *App) InstallerMiseAJour() {
	m := a.majDispo
	if m == nil {
		return
	}
	go func() {
		echec := func(msg string) { wr.EventsEmit(a.ctx, "majProgres", map[string]any{"erreur": msg}) }
		dest := filepath.Join(os.TempDir(), "Turbo-Downloader-Setup-"+m.Version+".exe")
		if err := a.telechargerOutil(m.URL, dest, "Turbo-Downloader "+m.Version, "majProgres"); err != nil {
			echec(err.Error())
			return
		}
		if st, err := os.Stat(dest); err != nil || (m.Taille > 0 && st.Size() != m.Taille) {
			os.Remove(dest)
			echec(tr("fichier incomplet, réessaie", "incomplete file, try again"))
			return
		}
		if m.SHA256 != "" && empreinte(dest) != strings.ToLower(m.SHA256) {
			os.Remove(dest)
			echec(tr("fichier abîmé pendant le téléchargement, réessaie", "file damaged during download, try again"))
			return
		}
		a.g.mu.Lock()
		a.g.sale = true
		a.g.mu.Unlock()
		a.g.sauver()
		// ShellExecute affiche la demande d'autorisation administrateur de l'installateur
		verbe, _ := windows.UTF16PtrFromString("open")
		fichier, _ := windows.UTF16PtrFromString(dest)
		params, _ := windows.UTF16PtrFromString("/SILENT /SUPPRESSMSGBOXES /NORESTART")
		if err := windows.ShellExecute(0, verbe, fichier, params, nil, windows.SW_SHOWNORMAL); err != nil {
			echec(tr("installation refusée ou impossible : ", "installation refused or failed: ") + err.Error())
			return
		}
		wr.EventsEmit(a.ctx, "majProgres", map[string]any{"fini": true})
		a.quitter()
	}()
}

func empreinte(chemin string) string {
	f, err := os.Open(chemin)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil))
}

// ---------- yt-dlp ----------

func fichierVerifYtdlp() string { return filepath.Join(dossierOutils(), "derniere-verification.txt") }

// majYtdlp remplace yt-dlp.exe par la dernière version ; sans force, au plus une fois par semaine.
// Renvoie la version installée et vrai si elle a changé.
func (a *App) majYtdlp(force bool) (string, bool, error) {
	exe := cheminOutil("yt-dlp.exe")
	if exe == "" {
		return "", false, errors.New(tr("outils vidéo non installés", "video tools not installed"))
	}
	if st, err := os.Stat(fichierVerifYtdlp()); !force && err == nil && time.Since(st.ModTime()) < 7*24*time.Hour {
		return "", false, nil
	}
	os.Remove(exe + ".old") // ancienne version mise de côté la fois précédente
	ctx, fin := context.WithTimeout(context.Background(), 30*time.Second)
	sortie, _ := commandeYtdlp(ctx, "--version").Output()
	fin()
	locale := strings.TrimSpace(string(sortie))
	rel, err := derniereRelease("yt-dlp/yt-dlp")
	if err != nil {
		return locale, false, err
	}
	os.WriteFile(fichierVerifYtdlp(), []byte(time.Now().Format(time.RFC3339)), 0644)
	if rel.Tag == "" || rel.Tag == locale {
		return locale, false, nil
	}
	nouveau := exe + ".new"
	if err := a.telechargerOutil(urlYtdlp, nouveau, "yt-dlp "+rel.Tag, "outilsMaj"); err != nil {
		return locale, false, err
	}
	// Un .exe en cours d'exécution peut être renommé : la vidéo en cours finit avec l'ancien
	if err := os.Rename(exe, exe+".old"); err != nil {
		return locale, false, err
	}
	if err := os.Rename(nouveau, exe); err != nil {
		os.Rename(exe+".old", exe)
		return locale, false, err
	}
	a.g.toast("succes", "yt-dlp "+tr("mis à jour : ", "updated: ")+rel.Tag)
	return rel.Tag, true, nil
}

// MettreAJourOutils : bouton des préférences, vérifie tout de suite
func (a *App) MettreAJourOutils() (string, error) {
	v, change, err := a.majYtdlp(true)
	if err != nil {
		return "", err
	}
	if change {
		return tr("yt-dlp mis à jour : ", "yt-dlp updated: ") + v, nil
	}
	return tr("yt-dlp est déjà à jour (", "yt-dlp is up to date (") + v + ")", nil
}
