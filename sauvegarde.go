// Alerte « déjà téléchargé » et sauvegarde des réglages dans un fichier (pour changer de PC
// ou réinstaller Windows sans tout refaire).
package main

import (
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"
)

// ---------- Déjà téléchargé ----------

// cleLien : adresse sans les paramètres (?token=… des liens qui expirent)
func cleLien(l string) string {
	u, err := url.Parse(strings.TrimSpace(l))
	if err != nil {
		return l
	}
	if strings.HasPrefix(strings.ToLower(l), "magnet:") {
		return strings.ToLower(u.Query().Get("xt")) // même torrent = même empreinte
	}
	if u.Host == "www.youtube.com" || u.Host == "youtube.com" || u.Host == "m.youtube.com" {
		return "youtube:" + u.Query().Get("v") // même vidéo, quel que soit le reste du lien
	}
	return strings.ToLower(u.Host) + u.Path
}

// Doublon : lien déjà téléchargé, avec le nom et la date
type Doublon struct {
	Lien string `json:"lien"`
	Nom  string `json:"nom"`
	Fini int64  `json:"fini"`
}

// DejaTelecharges : parmi ces liens, ceux qui ont déjà été téléchargés jusqu'au bout
// (même adresse, ou même nom de fichier toujours présent dans le dossier)
func (a *App) DejaTelecharges(liens []string) []Doublon {
	var out []Doublon
	a.g.mu.Lock()
	defer a.g.mu.Unlock()
	for _, l := range liens {
		cle, nom := cleLien(l), strings.ToLower(nomFichierSur("", l))
		for _, d := range a.g.items {
			if d.Etat != EtatTermine || d.Debrider {
				continue
			}
			memeNom := d.Type == "http" && nom != "fichier" && strings.ToLower(d.Nom) == nom
			if memeNom {
				if _, err := os.Stat(filepath.Join(d.Dossier, d.Nom)); err != nil {
					memeNom = false // fichier effacé depuis : on peut le reprendre
				}
			}
			if cleLien(d.URL) == cle || memeNom {
				out = append(out, Doublon{Lien: l, Nom: d.Nom, Fini: d.Fini})
				break
			}
		}
	}
	return out
}

// ---------- Sauvegarde des réglages ----------

type fichierSauvegarde struct {
	Application string       `json:"application"`
	Version     string       `json:"version"`
	Date        string       `json:"date"`
	Reglages    Reglages     `json:"reglages"`
	Abonnements []Abonnement `json:"abonnements"`
}

// ExporterReglages écrit les réglages et les abonnements dans un fichier choisi.
// Sans avecSecrets, le mot de passe du proxy et les clés API ne sont pas copiés
// (le fichier n'est pas chiffré).
func (a *App) ExporterReglages(avecSecrets bool) (string, error) {
	chemin, err := wr.SaveFileDialog(a.ctx, wr.SaveDialogOptions{
		Title:           tr("Enregistrer la sauvegarde des réglages", "Save the settings backup"),
		DefaultFilename: "Turbo-Downloader-reglages-" + time.Now().Format("2006-01-02") + ".json",
		Filters:         []wr.FileFilter{{DisplayName: tr("Sauvegarde (*.json)", "Backup (*.json)"), Pattern: "*.json"}},
	})
	if err != nil || chemin == "" {
		return "", err
	}
	r := lireReglages()
	r.ProxyMdpChif, r.DebrideurClesChif = "", ""
	if !avecSecrets {
		r.ProxyMdp, r.DebrideurCle, r.DebrideurCles = "", "", nil
	}
	s := fichierSauvegarde{Application: "Turbo-Downloader", Version: Version, Date: time.Now().Format(time.RFC3339), Reglages: r, Abonnements: abos.liste()}
	b, _ := json.MarshalIndent(s, "", "  ")
	return chemin, os.WriteFile(chemin, b, 0600)
}

// ImporterReglages relit une sauvegarde ; les secrets absents du fichier gardent leur valeur actuelle
func (a *App) ImporterReglages() (*Reglages, error) {
	chemin, err := wr.OpenFileDialog(a.ctx, wr.OpenDialogOptions{
		Title:   tr("Choisir une sauvegarde des réglages", "Choose a settings backup"),
		Filters: []wr.FileFilter{{DisplayName: tr("Sauvegarde (*.json)", "Backup (*.json)"), Pattern: "*.json"}},
	})
	if err != nil || chemin == "" {
		return nil, err
	}
	b, err := os.ReadFile(chemin)
	if err != nil {
		return nil, err
	}
	s := fichierSauvegarde{Reglages: reglagesParDefaut()}
	if json.Unmarshal(b, &s) != nil || s.Application != "Turbo-Downloader" {
		return nil, errors.New(tr("ce fichier n'est pas une sauvegarde de Turbo-Downloader", "this file is not a Turbo-Downloader backup"))
	}
	actuel := lireReglages()
	if s.Reglages.ProxyMdp == "" {
		s.Reglages.ProxyMdp = actuel.ProxyMdp
	}
	if len(s.Reglages.DebrideurCles) == 0 {
		s.Reglages.DebrideurCles = actuel.DebrideurCles
	}
	if err := sauverReglages(s.Reglages); err != nil {
		return nil, err
	}
	abos.fusionner(s.Abonnements)
	a.majTelephone()
	r := lireReglages()
	return &r, nil
}
