package main

import (
	"testing"
	"time"
)

// Plage horaire, y compris celle qui passe minuit (forfait nuit)
func TestDansPlage(t *testing.T) {
	a := func(h, m int) time.Time { return time.Date(2026, 12, 2, h, m, 0, 0, time.Local) }
	cas := []struct {
		t          time.Time
		debut, fin string
		attendu    bool
	}{
		{a(23, 30), "23:00", "06:00", true},
		{a(5, 59), "23:00", "06:00", true},
		{a(6, 0), "23:00", "06:00", false},
		{a(12, 0), "23:00", "06:00", false},
		{a(10, 0), "08:00", "18:00", true},
		{a(18, 0), "08:00", "18:00", false},
		{a(3, 0), "nimporte", "06:00", true}, // heure invalide : jamais bloqué
	}
	for _, c := range cas {
		if r := dansPlage(c.t, c.debut, c.fin); r != c.attendu {
			t.Errorf("%s dans %s→%s : %v, attendu %v", c.t.Format("15:04"), c.debut, c.fin, r, c.attendu)
		}
	}
}

func TestPlusRecente(t *testing.T) {
	cas := []struct {
		a, b    string
		attendu bool
	}{
		{"v2.2.0", "2.1.0", true}, {"2.10.0", "2.9.9", true}, {"v2.1.0", "2.1.0", false},
		{"2.1", "2.1.0", false}, {"2.0.9", "2.1.0", false}, {"3.0.0", "2.99.99", true},
	}
	for _, c := range cas {
		if r := plusRecente(c.a, c.b); r != c.attendu {
			t.Errorf("plusRecente(%s, %s) = %v, attendu %v", c.a, c.b, r, c.attendu)
		}
	}
}

// Rangement : sous-dossier choisi d'après l'extension, rien si le réglage est coupé
func TestDossierRange(t *testing.T) {
	reglagesMu.Lock()
	ancien := reglages
	reglages = Reglages{Ranger: true, Langue: "fr"}
	reglagesMu.Unlock()
	defer func() { reglagesMu.Lock(); reglages = ancien; reglagesMu.Unlock() }()
	cas := map[string]string{"film.MKV": `D:\Dl\Vidéos`, "a.zip": `D:\Dl\Archives`, "x.mp3": `D:\Dl\Musique`, "sans": `D:\Dl`, "b.inconnu": `D:\Dl`}
	for nom, attendu := range cas {
		if r := dossierRange(`D:\Dl`, nom); r != attendu {
			t.Errorf("%s → %s, attendu %s", nom, r, attendu)
		}
	}
}
