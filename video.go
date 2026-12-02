// Vidéos YouTube (et les ~1800 sites gérés par yt-dlp) : analyse, choix de la qualité,
// vidéo ou audio seul, sous-titres, playlists. Moteur : yt-dlp (libre, gratuit), avec
// ffmpeg pour assembler image + son en haute qualité et convertir en MP3.
// Les deux outils sont téléchargés à la demande dans %APPDATA%\Telechargeur\outils.
package main

import (
	"archive/zip"
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	urlYtdlp  = "https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp.exe"
	urlFfmpeg = "https://github.com/yt-dlp/FFmpeg-Builds/releases/download/latest/ffmpeg-master-latest-win64-gpl.zip"
)

func dossierOutils() string { return filepath.Join(dossierAppli(), "outils") }

func cheminOutil(nom string) string {
	p := filepath.Join(dossierOutils(), nom)
	if st, err := os.Stat(p); err == nil && st.Size() > 0 {
		return p
	}
	return ""
}

// estVideo : liens de pages vidéo reconnus d'office (les autres passent par « Ajouter »)
var reVideo = regexp.MustCompile(`(?i)^https?://((www|m|music)\.)?(youtube\.com/(watch|shorts/|playlist|live/|embed/|@|channel/|c/|user/)|youtu\.be/)`)

func estVideo(lien string) bool { return reVideo.MatchString(strings.TrimSpace(lien)) }

// Chaîne YouTube : youtube.com/@nom, /channel/…, /c/…, /user/… (avec ou sans onglet)
var reChaine = regexp.MustCompile(`(?i)^(https?://(?:(?:www|m)\.)?youtube\.com/(?:@[^/?#]+|channel/[^/?#]+|c/[^/?#]+|user/[^/?#]+))(/[^?#]*)?`)

// lienChaine : pour une chaîne, renvoie l'adresse de son onglet « Vidéos » (sans les Shorts ni
// les directs, qu'yt-dlp listerait comme des sous-playlists)
func lienChaine(lien string) (string, bool) {
	m := reChaine.FindStringSubmatch(strings.TrimSpace(lien))
	if m == nil {
		return lien, false
	}
	onglet := strings.TrimSuffix(strings.ToLower(m[2]), "/")
	if onglet == "" || onglet == "/featured" || onglet == "/home" {
		return m[1] + "/videos", true
	}
	return m[1] + m[2], true
}

// ---------- Installation des outils ----------

type EtatOutils struct {
	Ytdlp  bool `json:"ytdlp"`
	Ffmpeg bool `json:"ffmpeg"`
}

func etatOutils() EtatOutils {
	return EtatOutils{Ytdlp: cheminOutil("yt-dlp.exe") != "", Ffmpeg: cheminOutil("ffmpeg.exe") != ""}
}

// clientOutils : délais d'attente pour la connexion et la réponse. Sans eux, un proxy qui
// accepte la connexion puis ne répond plus bloquait le téléchargement sans fin et sans message.
func clientOutils() *http.Client {
	return &http.Client{Transport: &http.Transport{
		Proxy:                 proxyCourant,
		DialContext:           (&net.Dialer{Timeout: 20 * time.Second}).DialContext,
		TLSHandshakeTimeout:   20 * time.Second,
		ResponseHeaderTimeout: 40 * time.Second,
	}}
}

// telechargerOutil : téléchargement avec reprise (.part + Range), relancé sur coupure ;
// la progression part vers l'interface par l'évènement evt (avec l'étape en cours)
func (a *App) telechargerOutil(lien, dest, libelle, evt string) error {
	part := dest + ".part"
	complet := false
	derniereErreur := ""
	for essai := 0; essai < 40; essai++ {
		etape := tr("Connexion…", "Connecting…")
		if essai > 0 {
			etape = fmt.Sprintf(tr("Nouvel essai %d/40 (%s)…", "Retry %d/40 (%s)…"), essai, derniereErreur)
		}
		wr.EventsEmit(a.ctx, evt, map[string]any{"libelle": libelle, "recu": fsize(part), "total": 0, "etape": etape})
		// Flux bloqué (plus aucun octet pendant 45 s) : on coupe et on reprend où on en était
		ctx, couper := context.WithCancel(context.Background())
		chien := time.AfterFunc(45*time.Second, couper)
		req, _ := http.NewRequestWithContext(ctx, "GET", lien, nil)
		req.Header.Set("User-Agent", uaDefaut)
		deb := fsize(part)
		if deb > 0 {
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-", deb))
		}
		r, err := clientOutils().Do(req)
		if err != nil {
			chien.Stop()
			couper()
			derniereErreur = errCourt(err)
			time.Sleep(3 * time.Second)
			continue
		}
		if r.StatusCode == 416 { // déjà complet
			r.Body.Close()
			chien.Stop()
			couper()
			complet = true
			break
		}
		if r.StatusCode != 200 && r.StatusCode != 206 {
			r.Body.Close()
			chien.Stop()
			couper()
			return fmt.Errorf("serveur : code %d", r.StatusCode)
		}
		if r.StatusCode == 200 {
			deb = 0
		}
		total := deb + r.ContentLength
		f, err := os.OpenFile(part, os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			r.Body.Close()
			chien.Stop()
			couper()
			return err
		}
		f.Truncate(deb)
		f.Seek(deb, io.SeekStart)
		buf, cur, dernier := make([]byte, 64<<10), deb, time.Now()
		var errL error
		for {
			n, e := r.Body.Read(buf)
			if n > 0 {
				chien.Reset(45 * time.Second) // des octets arrivent : le flux n'est pas bloqué
				if _, errL = f.Write(buf[:n]); errL != nil {
					break
				}
				cur += int64(n)
			}
			if time.Since(dernier) > 500*time.Millisecond || e != nil {
				wr.EventsEmit(a.ctx, evt, map[string]any{"libelle": libelle, "recu": cur, "total": total})
				dernier = time.Now()
			}
			if e != nil {
				if e != io.EOF {
					errL = e
				}
				break
			}
		}
		r.Body.Close()
		f.Close()
		chien.Stop()
		couper()
		if errL != nil {
			derniereErreur = errCourt(errL)
		}
		if errL == nil && (r.ContentLength < 0 || cur >= total) {
			complet = true
			break
		}
		time.Sleep(3 * time.Second) // coupure : on reprend où on en était
	}
	if !complet {
		return errors.New("connexion trop instable, réessaie plus tard (la partie reçue est gardée) : " + derniereErreur)
	}
	os.Remove(dest)
	return os.Rename(part, dest)
}

// installerOutils télécharge yt-dlp puis ffmpeg (seulement ceux qui manquent)
func (a *App) installerOutils() error {
	os.MkdirAll(dossierOutils(), 0755)
	if cheminOutil("yt-dlp.exe") == "" {
		if err := a.telechargerOutil(urlYtdlp, filepath.Join(dossierOutils(), "yt-dlp.exe"), "yt-dlp", "outils"); err != nil {
			return errors.New("yt-dlp : " + err.Error())
		}
	}
	if cheminOutil("ffmpeg.exe") == "" {
		z := filepath.Join(dossierOutils(), "ffmpeg.zip")
		if err := a.telechargerOutil(urlFfmpeg, z, "ffmpeg", "outils"); err != nil {
			return errors.New("ffmpeg : " + err.Error())
		}
		if err := extraireFfmpeg(z); err != nil {
			os.Remove(z) // archive abîmée : elle sera retéléchargée
			return errors.New("ffmpeg : " + err.Error())
		}
		os.Remove(z)
	}
	return nil
}

// extraireFfmpeg ne garde que ffmpeg.exe et ffprobe.exe de l'archive
func extraireFfmpeg(z string) error {
	zr, err := zip.OpenReader(z)
	if err != nil {
		return err
	}
	defer zr.Close()
	trouve := false
	for _, f := range zr.File {
		nom := filepath.Base(f.Name)
		if nom != "ffmpeg.exe" && nom != "ffprobe.exe" {
			continue
		}
		src, err := f.Open()
		if err != nil {
			return err
		}
		dst, err := os.Create(filepath.Join(dossierOutils(), nom))
		if err != nil {
			src.Close()
			return err
		}
		_, err = io.Copy(dst, src)
		src.Close()
		dst.Close()
		if err != nil {
			return err
		}
		trouve = trouve || nom == "ffmpeg.exe"
	}
	if !trouve {
		return errors.New("ffmpeg.exe absent de l'archive")
	}
	return nil
}

// ---------- Lancement de yt-dlp ----------

// configYtdlp : proxy dans un fichier temporaire (le mot de passe n'apparaît jamais
// dans la liste des processus) ; renvoie les arguments communs et une fonction de nettoyage
func configYtdlp() ([]string, func()) {
	args := []string{"--ignore-config", "--no-warnings", "--encoding", "utf-8"}
	req, _ := http.NewRequest("GET", "https://www.youtube.com/", nil)
	u, _ := proxyCourant(req)
	if u == nil {
		return args, func() {}
	}
	f, err := os.CreateTemp("", "td-ytdlp-*.conf")
	if err != nil {
		return args, func() {}
	}
	fmt.Fprintf(f, "--proxy %q\n", u.String())
	f.Close()
	return append(args, "--config-locations", f.Name()), func() { os.Remove(f.Name()) }
}

func commandeYtdlp(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, cheminOutil("yt-dlp.exe"), args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	// yt-dlp.exe lance un sous-processus : on arrête tout l'arbre (pause, suppression)
	cmd.Cancel = func() error {
		k := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid))
		k.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
		return k.Run()
	}
	return cmd
}

// ---------- Analyse ----------

// EntreeVideo : une vidéo d'une playlist (pour cocher celles à télécharger)
type EntreeVideo struct {
	URL   string `json:"url"`
	Titre string `json:"titre"`
	Duree int    `json:"duree"`
}

type InfoVideo struct {
	URL       string        `json:"url"`
	Titre     string        `json:"titre"`
	Chaine    string        `json:"chaine"`
	Miniature string        `json:"miniature"`
	Duree     int           `json:"duree"`    // secondes
	Hauteurs  []int         `json:"hauteurs"` // qualités disponibles (1080, 720…), de la meilleure à la plus basse
	Playlist  bool          `json:"playlist"`
	EstChaine bool          `json:"estChaine"` // chaîne YouTube (on peut s'y abonner)
	Langues   []LangueAudio `json:"langues"`   // pistes audio disponibles (vidéos doublées)
	Entrees   []EntreeVideo `json:"entrees"`   // vidéos de la playlist
	ListeURL  string        `json:"listeURL"`  // vidéo ouverte depuis une playlist : lien de la playlist entière
}

// LangueAudio : une piste audio d'une vidéo proposée en plusieurs langues
type LangueAudio struct {
	Code string `json:"code"` // « fr », « en-US »…
	Nom  string `json:"nom"`  // « French (France) original »…
}

// analyserVideo : un lien « watch?v=…&list=… » désigne la vidéo seule (la playlist est
// proposée à part, via ListeURL) ; playlist=true analyse la playlist elle-même.
// limite > 0 : seulement les N premières vidéos (une chaîne en compte souvent des milliers).
func analyserVideo(lien string, playlist bool, limite int, suivi func(string)) (InfoVideo, error) {
	if cheminOutil("yt-dlp.exe") == "" {
		return InfoVideo{}, errors.New("outils vidéo non installés")
	}
	l, chaine := lienChaine(lien)
	if chaine {
		lien, playlist = l, true
		if limite == 0 {
			limite = 100
		}
	}
	listeURL := ""
	// Les « Mix » (list=RD…) ne s'ouvrent que par le lien de la vidéo, pas par /playlist :
	// on garde donc le lien d'origine et c'est --no-playlist / --yes-playlist qui décide.
	if u, err := url.Parse(lien); err == nil && u.Query().Get("list") != "" {
		if u.Query().Get("v") == "" {
			playlist = true
		} else if !playlist {
			listeURL = lien
		}
	}
	base, nettoyer := configYtdlp()
	defer nettoyer()
	ctx, fin := context.WithTimeout(context.Background(), 120*time.Second)
	defer fin()
	args := append(base, "-J", "--flat-playlist")
	if limite > 0 {
		args = append(args, "--playlist-end", strconv.Itoa(limite))
	}
	if playlist {
		args = append(args, "--yes-playlist")
	} else {
		args = append(args, "--no-playlist")
	}
	cmd := commandeYtdlp(ctx, append(args, lien)...)
	var errSortie strings.Builder
	cmd.Stderr = &ecrivainLignes{tout: &errSortie, suivi: suivi}
	sortie, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(errSortie.String())
		if i := strings.LastIndex(msg, "ERROR:"); i >= 0 {
			msg = strings.TrimSpace(msg[i+6:])
		}
		if msg == "" {
			msg = err.Error()
		}
		return InfoVideo{}, errors.New(msg)
	}
	var j struct {
		Type      string  `json:"_type"`
		Titre     string  `json:"title"`
		Chaine    string  `json:"uploader"`
		Miniature string  `json:"thumbnail"`
		Duree     float64 `json:"duration"`
		Entries   []struct {
			ID    string  `json:"id"`
			URL   string  `json:"url"`
			Titre string  `json:"title"`
			Duree float64 `json:"duration"`
		} `json:"entries"`
		Formats []struct {
			Hauteur int    `json:"height"`
			Vcodec  string `json:"vcodec"`
			Acodec  string `json:"acodec"`
			Langue  string `json:"language"`
			Note    string `json:"format_note"`
		} `json:"formats"`
	}
	if err := json.Unmarshal(sortie, &j); err != nil {
		return InfoVideo{}, errors.New("réponse illisible de yt-dlp")
	}
	info := InfoVideo{URL: lien, Titre: j.Titre, Chaine: j.Chaine, Miniature: j.Miniature, Duree: int(j.Duree), ListeURL: listeURL, EstChaine: chaine}
	if j.Type == "playlist" {
		info.Playlist = true
		info.Hauteurs = []int{2160, 1440, 1080, 720, 480, 360}
		for _, e := range j.Entries {
			u := e.URL
			if u == "" && e.ID != "" {
				u = "https://www.youtube.com/watch?v=" + e.ID
			}
			if u != "" {
				info.Entrees = append(info.Entrees, EntreeVideo{URL: u, Titre: e.Titre, Duree: int(e.Duree)})
			}
		}
		return info, nil
	}
	vus := map[int]bool{}
	langues := map[string]bool{}
	for _, f := range j.Formats {
		if f.Hauteur > 0 && f.Vcodec != "none" && !vus[f.Hauteur] {
			vus[f.Hauteur] = true
			info.Hauteurs = append(info.Hauteurs, f.Hauteur)
		}
		// Pistes audio seules avec une langue : vidéo doublée en plusieurs langues
		if f.Vcodec == "none" && f.Acodec != "none" && f.Langue != "" && !langues[f.Langue] {
			langues[f.Langue] = true
			nom, _, _ := strings.Cut(f.Note, ",")
			if nom = strings.TrimSpace(nom); nom == "" {
				nom = f.Langue
			}
			info.Langues = append(info.Langues, LangueAudio{Code: f.Langue, Nom: nom})
		}
	}
	if len(info.Langues) < 2 {
		info.Langues = nil // une seule langue : rien à choisir
	}
	sort.Sort(sort.Reverse(sort.IntSlice(info.Hauteurs)))
	return info, nil
}

// ecrivainLignes garde toute la sortie d'erreur de yt-dlp et transmet chaque ligne
// d'avancement (« Downloading page 3 ») à l'interface pendant l'analyse
type ecrivainLignes struct {
	tout  *strings.Builder
	suivi func(string)
	reste string
}

var reNbPages = regexp.MustCompile(`Downloading (?:API JSON )?page (\d+)`)

func (e *ecrivainLignes) Write(p []byte) (int, error) {
	e.tout.Write(p)
	e.reste += string(p)
	for {
		i := strings.IndexByte(e.reste, '\n')
		if i < 0 {
			break
		}
		l := strings.TrimSpace(e.reste[:i])
		e.reste = e.reste[i+1:]
		switch {
		case reNbPages.MatchString(l):
			e.suivi("Lecture de la playlist : page " + reNbPages.FindStringSubmatch(l)[1] + "…")
		case strings.Contains(l, "Downloading webpage"):
			e.suivi("Lecture de la page YouTube…")
		case strings.Contains(l, "player") || strings.Contains(l, "Downloading m3u8") || strings.Contains(l, "android") || strings.Contains(l, "tv"):
			e.suivi("Recherche des qualités disponibles…")
		}
	}
	return len(p), nil
}

// ---------- Téléchargement ----------

// ChoixVideo : ce que l'utilisateur a choisi dans la fenêtre « Vidéo ». Une playlist est
// ajoutée vidéo par vidéo (celles cochées), rangées dans SousDossier.
type ChoixVideo struct {
	URL         string `json:"url"`
	Titre       string `json:"titre"`
	Mode        string `json:"mode"`    // "video" ou "audio"
	Hauteur     int    `json:"hauteur"` // 0 = la meilleure
	Format      string `json:"format"`  // mp4, mkv (vidéo) ; mp3, m4a (audio)
	Debit       int    `json:"debit"`   // MP3 : kbit/s (0 = meilleure qualité variable)
	SousTitres  bool   `json:"sousTitres"`
	SousDossier string `json:"sousDossier"` // nom de la playlist
	Langue      string `json:"langue"`      // langue audio voulue (« fr »…) ; vide = langue d'origine
	Dossier     string `json:"dossier"`
}

func (g *Gestion) ajouterVideo(c ChoixVideo) *DL {
	if c.Dossier == "" || strings.EqualFold(filepath.Clean(c.Dossier), filepath.Clean(lireReglages().Dossier)) {
		c.Dossier = lireReglages().Dossier
		ext := ".mp4" // seule l'extension compte pour choisir Vidéos ou Musique
		if c.Mode == "audio" {
			ext = ".mp3"
		}
		c.Dossier = dossierRange(c.Dossier, ext)
	}
	if c.SousDossier != "" {
		c.Dossier = filepath.Join(c.Dossier, nomFichierSur(c.SousDossier, ""))
	}
	brut, _ := json.Marshal(c)
	d := &DL{
		ID: nouvelID(), Type: "video", URL: c.URL, Nom: c.Titre, Dossier: c.Dossier, Taille: -1,
		Etat: EtatAttente, Message: "En attente", Ajoute: time.Now().UnixMilli(), Video: string(brut),
	}
	if d.Nom == "" {
		d.Nom = "Vidéo"
	}
	g.mu.Lock()
	g.items = append([]*DL{d}, g.items...)
	g.sale = true
	g.mu.Unlock()
	return d
}

// argumentsFormat traduit le choix en options yt-dlp
func argumentsFormat(c ChoixVideo) []string {
	// Langue audio : la piste demandée d'abord, sinon celle d'origine (pas d'échec si elle manque)
	lang := ""
	if c.Langue != "" {
		lang = "[language^=" + strings.ReplaceAll(c.Langue, "]", "") + "]"
	}
	avecLangue := func(choix ...string) string {
		var out []string
		if lang != "" {
			for _, x := range choix {
				out = append(out, strings.ReplaceAll(x, "ba", "ba"+lang))
			}
		}
		return strings.Join(append(out, choix...), "/")
	}
	if c.Mode == "audio" {
		if c.Format == "m4a" {
			return []string{"-f", avecLangue("ba[ext=m4a]", "ba"), "-x", "--audio-format", "m4a"}
		}
		q := "0" // meilleure qualité variable
		if c.Debit > 0 {
			q = fmt.Sprintf("%dK", c.Debit)
		}
		return []string{"-f", avecLangue("ba") + "/b", "-x", "--audio-format", "mp3", "--audio-quality", q}
	}
	h := ""
	if c.Hauteur > 0 {
		h = fmt.Sprintf("[height<=%d]", c.Hauteur)
	}
	format := c.Format
	if format != "mkv" {
		format = "mp4"
	}
	// mp4 : on préfère les flux H.264/AAC, lisibles partout (TV, téléphone, lecteur Windows)
	sel := avecLangue("bv*"+h+"+ba") + "/b" + h
	if format == "mp4" {
		sel = avecLangue("bv*"+h+"[vcodec^=avc1]+ba[ext=m4a]", "bv*"+h+"+ba") + "/b" + h
	}
	a := []string{"-f", sel, "--merge-output-format", format}
	if c.SousTitres {
		// Langues exactes seulement : « fr.* » demandait des dizaines de traductions automatiques
		// et YouTube répondait « 429 Too Many Requests », ce qui faisait échouer la vidéo
		a = append(a, "--write-subs", "--write-auto-subs", "--sub-langs", "fr,fr-FR,en,en-US,en-GB", "--embed-subs")
	}
	return a
}

var reProgres = regexp.MustCompile(`^TD (\S+)\|(\S+)\|(\S+)\|(\S+)$`)

func (g *Gestion) executerVideo(ctx context.Context, d *DL) {
	if cheminOutil("yt-dlp.exe") == "" || cheminOutil("ffmpeg.exe") == "" {
		g.erreur(d, "Outils vidéo non installés : bouton ▶ Vidéo > Installer")
		return
	}
	var c ChoixVideo
	json.Unmarshal([]byte(d.Video), &c)
	base, nettoyer := configYtdlp()
	defer nettoyer()

	const modele = "%(title)s.%(ext)s"
	args := append(base, "--newline", "--continue", "--no-overwrites", "--windows-filenames",
		"--ffmpeg-location", dossierOutils(), "-P", d.Dossier,
		"--progress-template", "download:TD %(progress.downloaded_bytes)s|%(progress.total_bytes)s|%(progress.total_bytes_estimate)s|%(progress.speed)s",
		"--print", "after_move:FICHIER %(filepath)s",
		"--progress") // --print rend yt-dlp silencieux : --progress garde la progression
	args = append(args, "--no-playlist") // une playlist est ajoutée vidéo par vidéo
	// Une erreur secondaire (sous-titres indisponibles) ne doit pas faire échouer la vidéo
	args = append(args, "--ignore-errors")
	if k := lireReglages().limiteKo(); k > 0 {
		args = append(args, "--limit-rate", fmt.Sprintf("%dK", k))
	}
	args = append(append(args, "-o", modele), argumentsFormat(c)...)
	args = append(args, d.URL)

	cmd := commandeYtdlp(ctx, args...)
	sortie, _ := cmd.StdoutPipe()
	var errSortie strings.Builder
	cmd.Stderr = &errSortie
	if err := cmd.Start(); err != nil {
		g.erreur(d, "Lancement de yt-dlp impossible : "+err.Error())
		return
	}
	g.maj(d, func(d *DL) { d.Message = "Préparation…" })
	var fichiers []string
	sc := bufio.NewScanner(sortie)
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		switch {
		case reProgres.MatchString(l):
			m := reProgres.FindStringSubmatch(l)
			recu, _ := strconv.ParseFloat(m[1], 64)
			total, err := strconv.ParseFloat(m[2], 64)
			if err != nil {
				total, _ = strconv.ParseFloat(m[3], 64)
			}
			vit, _ := strconv.ParseFloat(m[4], 64)
			g.maj(d, func(d *DL) {
				d.Recu, d.Vitesse = int64(recu), int64(vit)
				if total > 0 {
					d.Taille = int64(total)
				}
				d.Message = "Téléchargement"
			})
		case strings.HasPrefix(l, "FICHIER "):
			fichiers = append(fichiers, strings.TrimPrefix(l, "FICHIER "))
		case strings.HasPrefix(l, "[Merger]"):
			g.maj(d, func(d *DL) { d.Message, d.Vitesse = "Assemblage de l'image et du son…", 0 })
		case strings.HasPrefix(l, "[ExtractAudio]"):
			g.maj(d, func(d *DL) { d.Message, d.Vitesse = "Conversion audio…", 0 })
		case strings.HasPrefix(l, "[EmbedSubtitle]"):
			g.maj(d, func(d *DL) { d.Message, d.Vitesse = "Ajout des sous-titres…", 0 })
		}
	}
	err := cmd.Wait()
	if ctx.Err() != nil {
		return // pause ou suppression : yt-dlp reprendra grâce à --continue
	}
	if err != nil && len(fichiers) == 0 {
		msg := strings.TrimSpace(errSortie.String())
		if i := strings.LastIndex(msg, "ERROR:"); i >= 0 {
			msg = strings.TrimSpace(msg[i+6:])
		}
		if len(msg) > 200 {
			msg = msg[:197] + "…"
		}
		g.erreur(d, "Vidéo : "+msg)
		return
	}
	var total int64
	for _, f := range fichiers {
		total += fsize(f)
	}
	g.maj(d, func(d *DL) {
		if len(fichiers) == 1 { // un seul fichier : on affiche son vrai nom (ouvrir, supprimer)
			d.Dossier, d.Nom = filepath.Dir(fichiers[0]), filepath.Base(fichiers[0])
		} else if len(fichiers) > 1 {
			d.Dossier = filepath.Dir(fichiers[0])
		}
		d.Taille, d.Recu, d.Vitesse = total, total, 0
		d.Message = fmt.Sprintf("%d fichier(s) enregistré(s)", len(fichiers))
	})
	g.apresTelechargement(d)
	g.maj(d, func(d *DL) { d.Etat, d.Fini = EtatTermine, time.Now().UnixMilli() })
	g.termine(d)
}
