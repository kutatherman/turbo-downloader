// Moteur HTTP : reprise à l'octet près (.part + en-tête Range), changement de lien à chaud,
// relance infinie, limite de vitesse, puis vérification (taille, MD5 via ETag, SHA256).
// Contient aussi l'analyse d'une page web pour lister les fichiers téléchargeables.
package main

import (
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const uaDefaut = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0 Safari/537.36"

// client HTTP commun : passe par le proxy réglé (timeout 0 = illimité)
func client(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, Transport: &http.Transport{Proxy: proxyCourant}}
}

// errCourt : cause d'une erreur réseau sans répéter l'URL (souvent très longue)
func errCourt(err error) string {
	var ue *url.Error
	if errors.As(err, &ue) {
		err = ue.Err
	}
	s := err.Error()
	if len(s) > 120 {
		s = s[:117] + "…"
	}
	return s
}

func requete(ctx context.Context, d *DL, lien string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", lien, nil)
	if err != nil {
		return nil, err
	}
	ua := d.UA
	if ua == "" {
		ua = uaDefaut
	}
	req.Header.Set("User-Agent", ua)
	if d.Referer != "" {
		req.Header.Set("Referer", d.Referer)
	}
	if d.Cookie != "" {
		req.Header.Set("Cookie", d.Cookie)
	}
	return req, nil
}

// nomFichierSur : nom proposé, sinon déduit du lien ; nettoyé des caractères interdits par Windows
func nomFichierSur(nom, lien string) string {
	if nom == "" {
		if pu, err := url.Parse(lien); err == nil {
			nom, _ = url.PathUnescape(path.Base(pu.Path))
		}
	}
	nom = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"/\|?*`, r) || r < 32 {
			return '_'
		}
		return r
	}, strings.TrimSpace(filepath.Base(nom)))
	if nom == "" || nom == "." || nom == "/" || nom == "_" {
		nom = "fichier"
	}
	return nom
}

// infos : taille totale, ETag, nom annoncé par le serveur et code HTTP
func infos(ctx context.Context, d *DL, lien string) (total int64, etag, nom string, code int, err error) {
	req, err := requete(ctx, d, lien)
	if err != nil {
		return -1, "", "", 0, err
	}
	req.Header.Set("Range", "bytes=0-0")
	r, err := client(30 * time.Second).Do(req)
	if err != nil {
		return -1, "", "", 0, err
	}
	defer r.Body.Close()
	total = -1
	if cr := r.Header.Get("Content-Range"); cr != "" {
		fmt.Sscanf(cr[strings.LastIndex(cr, "/")+1:], "%d", &total)
	} else if r.StatusCode == 200 && r.ContentLength >= 0 {
		total = r.ContentLength
	}
	if _, p, e := mime.ParseMediaType(r.Header.Get("Content-Disposition")); e == nil && p["filename"] != "" {
		nom = p["filename"]
	}
	return total, strings.Trim(r.Header.Get("ETag"), `"W/`), nom, r.StatusCode, nil
}

func fsize(p string) int64 {
	if st, err := os.Stat(p); err == nil {
		return st.Size()
	}
	return 0
}

// patienter attend d secondes ; renvoie false si le téléchargement a été annulé
func patienter(ctx context.Context, d time.Duration) bool {
	select {
	case <-time.After(d):
		return true
	case <-ctx.Done():
		return false
	}
}

func (g *Gestion) executerHTTP(ctx context.Context, d *DL) {
	lienCourant := func() string {
		g.mu.Lock()
		defer g.mu.Unlock()
		if d.Direct != "" {
			return d.Direct
		}
		return d.URL
	}

	// 0) Lien d'hébergeur (Google Drive, Mediafire…) : lien direct recalculé à chaque départ
	for service := hebergeur(d.URL); service != ""; {
		g.maj(d, func(d *DL) { d.Message, d.Direct = "Recherche du lien direct…", "" })
		direct, err := lienDirect(ctx, d, d.URL)
		if ctx.Err() != nil {
			return
		}
		if err == nil {
			g.maj(d, func(d *DL) { d.Direct = direct })
			break
		}
		g.maj(d, func(d *DL) { d.Message = err.Error() + " — nouvel essai dans 10 s" })
		if !patienter(ctx, 10*time.Second) {
			return
		}
	}

	// 1) Informations sur le fichier (relance tant que le serveur ne répond pas)
	var total int64
	var etag string
	var codeInfos int // 206 = le serveur accepte les morceaux (Range)
	for {
		t, e, nomServ, code, err := infos(ctx, d, lienCourant())
		if ctx.Err() != nil {
			return
		}
		if err == nil && (code == 200 || code == 206) {
			total, etag, codeInfos = t, e, code
			g.maj(d, func(d *DL) {
				d.Taille = t
				// Nom annoncé par le serveur, si rien n'a encore été écrit
				if nomServ != "" && d.NomAuto && fsize(filepath.Join(d.Dossier, d.Nom)+".part") == 0 {
					// Rangement par type : le vrai nom (et son extension) n'est connu qu'ici
					if r := lireReglages(); r.Ranger && strings.EqualFold(filepath.Clean(d.Dossier), filepath.Clean(r.Dossier)) {
						d.Dossier = dossierRange(d.Dossier, nomServ)
					}
					d.Nom = g.nomLibre(d.Dossier, nomFichierSur(nomServ, ""))
					d.NomAuto = false
				}
			})
			break
		}
		msg := fmt.Sprintf("Le serveur refuse (code %d) : lien expiré ? Clic droit > Changer le lien. Nouvel essai dans 10 s", code)
		if err != nil {
			msg = "Connexion impossible : " + errCourt(err) + " — nouvel essai dans 10 s"
		}
		g.maj(d, func(d *DL) { d.Message = msg })
		if !patienter(ctx, 10*time.Second) {
			return
		}
	}

	if err := os.MkdirAll(d.Dossier, 0755); err != nil {
		g.erreur(d, "Dossier inaccessible : "+err.Error())
		return
	}
	final := filepath.Join(d.Dossier, d.Nom)
	part := final + ".part"
	if total < 0 {
		os.Remove(part) // taille inconnue : pas de reprise possible, on repart de zéro
	}

	// 2a) Plusieurs connexions en parallèle, si le serveur et les réglages le permettent
	if total > 0 && segmentsPossibles(part, total, codeInfos) {
		if !g.telechargerSegments(ctx, d, lienCourant, part, total) {
			return
		}
	}

	// 2b) Une seule connexion, avec continuation (ou fin déjà atteinte par 2a)
	essai := 0
	for total < 0 || fsize(part) < total {
		deb := fsize(part)

		// Moteur curl : choisi dans les réglages, ou en secours après 3 coupures (mode auto)
		if rg := lireReglages(); total >= 0 && cheminCurl() != "" && (rg.Moteur == "curl" || (rg.Moteur == "auto" && essai >= 3)) {
			g.maj(d, func(d *DL) { d.Message = "Téléchargement via curl (connexion instable)…" })
			dernier, prec := time.Now(), deb
			err := telechargerCurl(ctx, d, lienCourant(), part, rg.limiteKo(), func(n int64) {
				vit := int64(float64(n-prec) / time.Since(dernier).Seconds())
				if vit < 0 {
					vit = 0
				}
				dernier, prec = time.Now(), n
				g.maj(d, func(d *DL) { d.Recu, d.Vitesse = n, vit })
			})
			if ctx.Err() != nil {
				return
			}
			if err != nil {
				essai++
				g.maj(d, func(d *DL) {
					d.Message = fmt.Sprintf("%s — reprise dans 5 s (tentative %d)", errCourt(err), essai)
					d.Vitesse = 0
				})
				if !patienter(ctx, 5*time.Second) {
					return
				}
			}
			continue
		}

		req, err := requete(ctx, d, lienCourant())
		if err != nil {
			g.erreur(d, "Lien invalide : clic droit > Changer le lien")
			return
		}
		if deb > 0 {
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-", deb))
		}
		r, err := client(0).Do(req)
		if ctx.Err() != nil {
			if err == nil {
				r.Body.Close()
			}
			return
		}
		if err == nil && (r.StatusCode == 403 || r.StatusCode == 404 || r.StatusCode == 410) {
			r.Body.Close()
			g.maj(d, func(d *DL) {
				d.Message = fmt.Sprintf("Lien expiré (code %d) : clic droit > Changer le lien. La partie reçue est gardée.", r.StatusCode)
				d.Vitesse = 0
			})
			if !patienter(ctx, 10*time.Second) {
				return
			}
			continue
		}
		if err != nil || (r.StatusCode != 206 && !(r.StatusCode == 200 && deb == 0)) {
			if err == nil {
				r.Body.Close()
			}
			essai++
			g.maj(d, func(d *DL) {
				d.Message = fmt.Sprintf("Connexion coupée (tentative %d), reprise dans 5 s…", essai)
				d.Vitesse = 0
			})
			if !patienter(ctx, 5*time.Second) {
				return
			}
			continue
		}
		f, err := os.OpenFile(part, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			r.Body.Close()
			g.erreur(d, "Écriture impossible : "+err.Error())
			return
		}
		g.maj(d, func(d *DL) { d.Message = "Téléchargement…" })

		// Coupe la connexion si plus rien n'arrive pendant 60 s
		chien := time.AfterFunc(60*time.Second, func() { r.Body.Close() })
		buf := make([]byte, 32*1024)
		cur, dernier, octetsDernier := deb, time.Now(), deb
		var errEcriture, errLecture error
		for {
			chien.Reset(60 * time.Second)
			n, e := r.Body.Read(buf)
			if n > 0 {
				if _, errEcriture = f.Write(buf[:n]); errEcriture != nil {
					break
				}
				cur += int64(n)
				g.lim.attendre(ctx, n)
			}
			if el := time.Since(dernier); el > 700*time.Millisecond || e != nil {
				vit := int64(float64(cur-octetsDernier) / el.Seconds())
				c := cur
				g.maj(d, func(d *DL) { d.Recu, d.Vitesse = c, vit })
				dernier, octetsDernier = time.Now(), cur
			}
			if e != nil || ctx.Err() != nil {
				if e != nil && e != io.EOF {
					errLecture = e
				}
				break
			}
		}
		chien.Stop()
		r.Body.Close()
		f.Close()
		if ctx.Err() != nil {
			return
		}
		if errEcriture != nil {
			g.erreur(d, "Écriture impossible (disque plein ?) : "+errEcriture.Error())
			return
		}
		if errLecture != nil { // coupure en plein transfert : compte pour le passage à curl
			essai++
		}
		if total < 0 { // taille inconnue : la fin du flux marque la fin du fichier
			total = fsize(part)
			g.maj(d, func(d *DL) { d.Taille = total })
		}
	}

	// 3) Vérification
	g.maj(d, func(d *DL) { d.Etat, d.Message, d.Vitesse = EtatVerif, "Vérification du fichier…", 0 })
	if fsize(part) != total {
		g.erreur(d, "Taille incorrecte après téléchargement")
		return
	}
	f, err := os.Open(part)
	if err != nil {
		g.erreur(d, "Lecture impossible : "+err.Error())
		return
	}
	hm, hs := md5.New(), sha256.New()
	_, err = io.Copy(io.MultiWriter(hm, hs), f)
	f.Close()
	if err != nil {
		g.erreur(d, "Lecture impossible : "+err.Error())
		return
	}
	msg := "Taille vérifiée"
	if regexp.MustCompile(`^[a-fA-F0-9]{32}$`).MatchString(etag) {
		if !strings.EqualFold(hex.EncodeToString(hm.Sum(nil)), etag) {
			os.Remove(part)
			g.erreur(d, "Fichier corrompu (MD5 différent de la source) : il sera retéléchargé si tu le relances")
			return
		}
		msg = "Taille et MD5 vérifiés"
	}
	os.Remove(final)
	if err := os.Rename(part, final); err != nil {
		g.erreur(d, "Renommage impossible : "+err.Error())
		return
	}
	g.maj(d, func(d *DL) {
		d.Message, d.Recu, d.SHA256 = msg, total, hex.EncodeToString(hs.Sum(nil))
	})
	g.apresTelechargement(d) // antivirus et automatisation
	g.maj(d, func(d *DL) { d.Etat, d.Fini = EtatTermine, time.Now().UnixMilli() })
	g.termine(d)
}

func (g *Gestion) erreur(d *DL, msg string) {
	g.maj(d, func(d *DL) { d.Etat, d.Message, d.Vitesse = EtatErreur, msg, 0 })
	if lireReglages().NotifErreurs {
		g.toast("erreur", d.Nom+" : "+msg)
		if g.app != nil {
			g.app.notifier(tr("Échec du téléchargement", "Download failed"), d.Nom+" : "+msg)
		}
	}
}

// ---------- Analyse d'une page web ----------

// Extensions considérées comme « fichier téléchargeable »
var extsFichiers = map[string]bool{
	".zip": true, ".rar": true, ".7z": true, ".tar": true, ".gz": true, ".bz2": true, ".xz": true,
	".exe": true, ".msi": true, ".apk": true, ".dmg": true, ".iso": true, ".img": true, ".bin": true, ".deb": true, ".rpm": true,
	".pdf": true, ".doc": true, ".docx": true, ".xls": true, ".xlsx": true, ".ppt": true, ".pptx": true, ".epub": true, ".txt": true, ".csv": true,
	".mp4": true, ".mkv": true, ".avi": true, ".mov": true, ".webm": true, ".flv": true, ".m4v": true,
	".mp3": true, ".wav": true, ".flac": true, ".m4a": true, ".ogg": true, ".aac": true,
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true, ".svg": true, ".torrent": true,
}

var reLien = regexp.MustCompile(`(?i)(?:href|src)\s*=\s*["']([^"'#]+)["']`)

type LienTrouve struct {
	URL string `json:"url"`
	Nom string `json:"nom"`
}

type Analyse struct {
	Direct bool         `json:"direct"` // le lien est déjà un fichier
	Liens  []LienTrouve `json:"liens"`
}

func analyserPage(page string) (Analyse, error) {
	if strings.HasPrefix(strings.ToLower(page), "magnet:") {
		return Analyse{Direct: true, Liens: []LienTrouve{{page, nomMagnet(page)}}}, nil
	}
	req, err := http.NewRequest("GET", page, nil)
	if err != nil {
		return Analyse{}, errors.New("lien invalide")
	}
	req.Header.Set("User-Agent", uaDefaut)
	r, err := client(30 * time.Second).Do(req)
	if err != nil {
		return Analyse{}, errors.New("page inaccessible : " + errCourt(err) + " (lien expiré ou proxy injoignable ?)")
	}
	defer r.Body.Close()
	if r.StatusCode >= 400 {
		return Analyse{}, fmt.Errorf("le serveur refuse (code %d) : lien expiré ?", r.StatusCode)
	}
	if !strings.Contains(strings.ToLower(r.Header.Get("Content-Type")), "text/html") {
		return Analyse{Direct: true, Liens: []LienTrouve{{page, nomFichierSur("", page)}}}, nil
	}
	corps, _ := io.ReadAll(io.LimitReader(r.Body, 10<<20))
	base := r.Request.URL
	vus := map[string]bool{}
	var res Analyse
	for _, m := range reLien.FindAllStringSubmatch(string(corps), -1) {
		ref, err := url.Parse(strings.TrimSpace(html.UnescapeString(m[1])))
		if err != nil {
			continue
		}
		abs := base.ResolveReference(ref)
		s := abs.String()
		if strings.HasPrefix(s, "magnet:") || ((abs.Scheme == "http" || abs.Scheme == "https") && extsFichiers[strings.ToLower(path.Ext(abs.Path))]) {
			if !vus[s] {
				vus[s] = true
				nom := nomFichierSur("", s)
				if strings.HasPrefix(s, "magnet:") {
					nom = nomMagnet(s)
				}
				res.Liens = append(res.Liens, LienTrouve{s, nom})
			}
		}
	}
	return res, nil
}
