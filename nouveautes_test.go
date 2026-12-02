package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Liens d'hébergeurs transformés en liens directs
func TestLienDirect(t *testing.T) {
	cas := map[string]string{
		"https://drive.google.com/file/d/1AbCdEfGhIjKlMnOp/view?usp=sharing": "https://drive.usercontent.google.com/download?id=1AbCdEfGhIjKlMnOp&export=download&confirm=t",
		"https://drive.google.com/open?id=1AbCdEfGhIjKlMnOp":                  "https://drive.usercontent.google.com/download?id=1AbCdEfGhIjKlMnOp&export=download&confirm=t",
		"https://www.dropbox.com/s/abc/film.mp4?dl=0":                         "https://www.dropbox.com/s/abc/film.mp4?dl=1",
	}
	for lien, attendu := range cas {
		if r, err := lienDirect(context.Background(), &DL{}, lien); err != nil || r != attendu {
			t.Errorf("%s → %s (%v), attendu %s", lien, r, err, attendu)
		}
	}
	if r, _ := lienDirect(context.Background(), &DL{}, "https://1drv.ms/u/s!AbC"); !strings.HasPrefix(r, "https://api.onedrive.com/v1.0/shares/u!") {
		t.Errorf("OneDrive : %s", r)
	}
	if hebergeur("https://example.com/a.zip") != "" || hebergeur("https://www.mediafire.com/file/x/a.zip/file") != "mediafire" {
		t.Error("reconnaissance des hébergeurs incorrecte")
	}
	if n := nomProvisoire("https://www.mediafire.com/file/abc123/mon%20jeu.zip/file"); n != "mon jeu.zip" {
		t.Errorf("nom Mediafire : %q", n)
	}
}

// Page Mediafire : ancien bouton et adresse cachée en base64
func TestMediafire(t *testing.T) {
	pages := []string{
		`<a aria-label="Download file" href="https://download1234.mediafire.com/abc/jeu.zip" id="downloadButton">`,
		`<a id="downloadButton" data-scrambled-url="aHR0cHM6Ly9kb3dubG9hZDEubWVkaWFmaXJlLmNvbS94L2p1LnppcA==">`,
	}
	attendus := []string{"https://download1234.mediafire.com/abc/jeu.zip", "https://download1.mediafire.com/x/ju.zip"}
	for i, p := range pages {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(p)) }))
		r, err := lienMediafire(context.Background(), &DL{}, srv.URL)
		srv.Close()
		if err != nil || r != attendus[i] {
			t.Errorf("page %d : %s (%v)", i, r, err)
		}
	}
}

func TestLienChaineEtCle(t *testing.T) {
	if l, ok := lienChaine("https://www.youtube.com/@Exemple"); !ok || l != "https://www.youtube.com/@Exemple/videos" {
		t.Errorf("chaîne : %s %v", l, ok)
	}
	if _, ok := lienChaine("https://www.youtube.com/watch?v=abc"); ok {
		t.Error("une vidéo n'est pas une chaîne")
	}
	if cleLien("https://www.youtube.com/watch?v=abc&list=X") != cleLien("https://youtube.com/watch?v=abc") {
		t.Error("même vidéo YouTube : clés différentes")
	}
	if cleLien("https://x.com/a.zip?token=1") != cleLien("https://X.com/a.zip?token=2") {
		t.Error("même fichier, jeton différent : clés différentes")
	}
}

func TestLienInteressant(t *testing.T) {
	oui := []string{"https://x.com/film.mkv", "magnet:?xt=urn:btih:abc", "https://youtu.be/abc", "https://drive.google.com/file/d/1AbCdEfGhIjK/view"}
	non := []string{"https://x.com/article", "bonjour tout le monde", "https://x.com/a.zip et https://y.com/b.zip", ""}
	for _, s := range oui {
		if !lienInteressant(s) {
			t.Errorf("devrait être proposé : %s", s)
		}
	}
	for _, s := range non {
		if lienInteressant(s) {
			t.Errorf("ne devrait pas être proposé : %s", s)
		}
	}
}

// Langue audio : la piste voulue d'abord, l'originale en secours
func TestFormatLangue(t *testing.T) {
	a := strings.Join(argumentsFormat(ChoixVideo{Mode: "video", Format: "mp4", Langue: "fr"}), " ")
	if !strings.Contains(a, "ba[language^=fr][ext=m4a]") || !strings.Contains(a, "+ba[ext=m4a]/") {
		t.Errorf("vidéo : %s", a)
	}
	b := strings.Join(argumentsFormat(ChoixVideo{Mode: "audio", Format: "mp3"}), " ")
	if strings.Contains(b, "language") || !strings.Contains(b, "ba/b") {
		t.Errorf("audio sans langue : %s", b)
	}
}

// Téléphone : code exigé, réseau local seulement, blocage après 5 erreurs
func TestTelephoneCode(t *testing.T) {
	reglagesMu.Lock()
	ancien := reglages
	reglages = Reglages{TelephoneCode: "123456"}
	reglagesMu.Unlock()
	defer func() { reglagesMu.Lock(); reglages = ancien; reglagesMu.Unlock() }()
	a := &App{g: nouvelleGestion()}
	h := a.telAutorise(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	appel := func(ip, code string) int {
		req := httptest.NewRequest("GET", "/api/liste", nil)
		req.RemoteAddr = ip + ":5000"
		req.Header.Set("X-Code", code)
		w := httptest.NewRecorder()
		h(w, req)
		return w.Code
	}
	if c := appel("192.168.1.20", "123456"); c != 200 {
		t.Errorf("bon code refusé : %d", c)
	}
	if c := appel("8.8.8.8", "123456"); c != 403 {
		t.Errorf("adresse Internet acceptée : %d", c)
	}
	for i := 0; i < 5; i++ {
		appel("192.168.1.30", "000000")
	}
	if c := appel("192.168.1.30", "123456"); c != 429 {
		t.Errorf("pas de blocage après 5 erreurs : %d", c)
	}
}
