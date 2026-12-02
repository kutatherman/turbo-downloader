package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

// Serveur local : 24 Mo, Range accepté, une connexion sur 5 coupée en route.
// Vérifie : fichier identique octet pour octet, reprise après pause, .seg effacé à la fin.
func TestSegments(t *testing.T) {
	donnees := make([]byte, 24<<20)
	rand.Read(donnees)
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if n.Add(1)%5 == 0 && r.Header.Get("Range") != "bytes=0-0" {
			var deb int
			fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-", &deb)
			w.Header().Set("Content-Length", "1000000")
			w.WriteHeader(206)
			w.Write(donnees[deb : deb+1000]) // bons octets, puis coupure volontaire
			return
		}
		http.ServeContent(w, r, "f.bin", time.Time{}, bytes.NewReader(donnees))
	}))
	defer srv.Close()

	chargerReglages()
	g := nouvelleGestion()
	dir := t.TempDir()
	d := &DL{ID: "t", URL: srv.URL + "/f.bin", Nom: "f.bin", Dossier: dir}

	// 1re passe interrompue (pause) puis reprise
	ctx, stop := context.WithTimeout(context.Background(), 150*time.Millisecond)
	g.executerHTTP(ctx, d)
	stop()
	_, errSeg := os.Stat(filepath.Join(dir, "f.bin.part.seg"))
	t.Logf("après pause : .seg présent = %v, reçu = %d", errSeg == nil, d.Recu)

	g.executerHTTP(context.Background(), d)
	got, err := os.ReadFile(filepath.Join(dir, "f.bin"))
	if err != nil || !bytes.Equal(got, donnees) {
		t.Fatalf("fichier différent (err %v, taille %d) — message : %s", err, len(got), d.Message)
	}
	if _, err := os.Stat(filepath.Join(dir, "f.bin.part.seg")); err == nil {
		t.Fatal(".seg pas effacé")
	}
	t.Logf("OK, %d requêtes, message : %s", n.Load(), d.Message)
}
