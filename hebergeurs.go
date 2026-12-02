// Liens d'hébergeurs de fichiers : le lien partagé mène à une page web, pas au fichier.
// On en déduit le lien direct à chaque démarrage du téléchargement (ces liens expirent) :
//   - Google Drive : lien de téléchargement avec la confirmation des gros fichiers déjà donnée ;
//   - Dropbox : « dl=1 » à la place de « dl=0 » ;
//   - OneDrive : lien de partage encodé pour l'API publique « shares » ;
//   - Mediafire : lecture de la page pour trouver le bouton de téléchargement.
package main

import (
	"context"
	"encoding/base64"
	"errors"
	"html"
	"io"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var (
	reDriveID      = regexp.MustCompile(`/file/d/([A-Za-z0-9_-]{10,})`)
	reMediafire    = regexp.MustCompile(`href="(https?://download\d*\.mediafire\.com/[^"]+)"`)
	reMediafireB64 = regexp.MustCompile(`data-scrambled-url="([A-Za-z0-9+/=]+)"`)
)

// hebergeur : nom du service reconnu dans le lien, ou "" si c'est un lien ordinaire
func hebergeur(lien string) string {
	u, err := url.Parse(strings.TrimSpace(lien))
	if err != nil {
		return ""
	}
	h := strings.ToLower(u.Hostname())
	switch {
	case h == "drive.google.com" || (h == "docs.google.com" && strings.HasPrefix(u.Path, "/uc")):
		return "drive"
	case h == "www.dropbox.com" || h == "dropbox.com":
		return "dropbox"
	case h == "1drv.ms" || h == "onedrive.live.com":
		return "onedrive"
	case (h == "www.mediafire.com" || h == "mediafire.com") && strings.HasPrefix(u.Path, "/file"):
		return "mediafire"
	}
	return ""
}

// nomProvisoire : nom affiché avant la réponse du serveur (Mediafire le met dans le lien)
func nomProvisoire(lien string) string {
	u, _ := url.Parse(strings.TrimSpace(lien))
	if hebergeur(lien) == "mediafire" && u != nil {
		// /file/<identifiant>/<nom>/file
		if p := strings.Split(strings.Trim(u.Path, "/"), "/"); len(p) >= 3 {
			if nom, err := url.PathUnescape(p[2]); err == nil && nom != "" {
				return nomFichierSur(nom, "")
			}
		}
	}
	return map[string]string{"drive": "Google Drive", "dropbox": "Dropbox", "onedrive": "OneDrive", "mediafire": "Mediafire"}[hebergeur(lien)]
}

// lienDirect transforme un lien d'hébergeur en lien vers le fichier lui-même
func lienDirect(ctx context.Context, d *DL, lien string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(lien))
	if err != nil {
		return "", err
	}
	switch hebergeur(lien) {
	case "drive":
		id := u.Query().Get("id")
		if m := reDriveID.FindStringSubmatch(u.Path); m != nil {
			id = m[1]
		}
		if id == "" {
			return "", errors.New("Google Drive : identifiant du fichier introuvable dans le lien")
		}
		// « confirm=t » évite la page « impossible d'analyser ce fichier » des gros fichiers
		return "https://drive.usercontent.google.com/download?id=" + url.QueryEscape(id) + "&export=download&confirm=t", nil
	case "dropbox":
		q := u.Query()
		q.Del("dl")
		q.Set("dl", "1")
		u.RawQuery = q.Encode()
		return u.String(), nil
	case "onedrive":
		// API publique : « u! » + lien de partage en base64 « URL » sans remplissage
		code := strings.TrimRight(base64.URLEncoding.EncodeToString([]byte(lien)), "=")
		return "https://api.onedrive.com/v1.0/shares/u!" + code + "/root/content", nil
	case "mediafire":
		return lienMediafire(ctx, d, lien)
	}
	return lien, nil
}

// lienMediafire lit la page du fichier et récupère l'adresse du bouton « Download »
func lienMediafire(ctx context.Context, d *DL, page string) (string, error) {
	req, err := requete(ctx, d, page)
	if err != nil {
		return "", err
	}
	r, err := client(30 * time.Second).Do(req)
	if err != nil {
		return "", errors.New("Mediafire : " + errCourt(err))
	}
	defer r.Body.Close()
	corps, _ := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if m := reMediafire.FindSubmatch(corps); m != nil {
		return html.UnescapeString(string(m[1])), nil
	}
	// Version récente de la page : l'adresse est cachée en base64
	if m := reMediafireB64.FindSubmatch(corps); m != nil {
		if b, err := base64.StdEncoding.DecodeString(string(m[1])); err == nil && strings.HasPrefix(string(b), "http") {
			return string(b), nil
		}
	}
	return "", errors.New("Mediafire : fichier supprimé ou lien incorrect")
}
