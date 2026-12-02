package main

import (
	"net/http"
	"os"
	"testing"
)

// Test réseau réel (GitHub, par le proxy réglé) : lancé seulement avec TD_RESEAU=1,
// pour ne pas consommer de données à chaque série de tests.
func TestMiseAJourReseau(t *testing.T) {
	if os.Getenv("TD_RESEAU") != "1" {
		t.Skip("test réseau : TD_RESEAU=1 pour le lancer")
	}
	chargerReglages()
	rel, err := derniereRelease(depotGitHub)
	if err != nil {
		t.Fatal("lecture de la dernière version :", err)
	}
	var lien string
	for _, a := range rel.Assets {
		if a.Nom == nomInstallateur {
			lien = a.URL
		}
	}
	if lien == "" {
		t.Fatal("installateur absent de", rel.Tag)
	}
	// Premier mégaoctet seulement, avec le client de mise à jour (délais d'attente compris)
	req, _ := http.NewRequest("GET", lien, nil)
	req.Header.Set("User-Agent", uaDefaut)
	req.Header.Set("Range", "bytes=0-1048575")
	r, err := clientOutils().Do(req)
	if err != nil {
		t.Fatal("téléchargement :", err)
	}
	defer r.Body.Close()
	if r.StatusCode != 206 && r.StatusCode != 200 {
		t.Fatal("code", r.StatusCode)
	}
	t.Logf("%s : %s, code %d, %d octets annoncés", rel.Tag, lien, r.StatusCode, r.ContentLength)
}
