// Réglages de l'application : lecture/écriture dans %APPDATA%\Telechargeur\reglages.json,
// proxy (système / aucun / manuel HTTP ou SOCKS5, avec identifiant) et détection du proxy Windows.
// Le mot de passe du proxy est chiffré avec DPAPI : seul le compte Windows courant peut le relire.
package main

import (
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

type Reglages struct {
	Dossier       string `json:"dossier"`
	MaxSimultanes int    `json:"maxSimultanes"`
	FichierExiste string `json:"fichierExiste"` // "actualiser", "renommer" ou "ecraser"
	Theme         string `json:"theme"`         // "systeme", "clair" ou "sombre"
	Langue        string `json:"langue"`        // "" (celle de Windows), "fr" ou "en"
	Ranger        bool   `json:"ranger"`        // sous-dossiers par type (Vidéos, Musique…)
	MajAuto       bool   `json:"majAuto"`       // rechercher les mises à jour (application et yt-dlp)
	ZoneNotif     bool   `json:"zoneNotif"`     // la croix réduit près de l'horloge au lieu de quitter

	// Programmation, plafond de données, action de fin de file
	ProgActive   bool   `json:"progActive"`
	ProgDebut    string `json:"progDebut"` // « 23:00 »
	ProgFin      string `json:"progFin"`   // « 06:00 »
	PlafondActif bool   `json:"plafondActif"`
	PlafondMo    int    `json:"plafondMo"`
	FinAction    string `json:"finAction"` // "rien", "veille" ou "eteindre" (une seule fois)

	PressePapiers bool   `json:"pressePapiers"` // proposer les liens copiés
	Telephone     bool   `json:"telephone"`     // recevoir des liens du téléphone (Wi-Fi)
	TelephoneCode string `json:"telephoneCode"` // code à 6 chiffres demandé par la page du téléphone
	AboHeures     int    `json:"aboHeures"`     // vérification des abonnements, en heures
	Palette       string `json:"palette"`       // "violet", "emeraude", "ocre" ou "graphite"

	// Vitesse : trois modes réglables, comme un variateur (0 = illimité)
	ModeVitesse    string `json:"modeVitesse"` // "bas", "moyen" ou "haut"
	VitesseBasKo   int    `json:"vitesseBasKo"`
	VitesseMoyenKo int    `json:"vitesseMoyenKo"`
	VitesseHautKo  int    `json:"vitesseHautKo"`
	Moteur         string `json:"moteur"`     // "auto", "integre" ou "curl"
	Connexions     int    `json:"connexions"` // connexions par fichier (1 à 16)

	// Notifications et alimentation
	Notifications  bool `json:"notifications"`  // fin de téléchargement
	NotifErreurs   bool `json:"notifErreurs"`   // échecs
	Son            bool `json:"son"`            // petit son à la fin
	EmpecherVeille bool `json:"empecherVeille"` // pas de mise en veille pendant un téléchargement

	// Après le téléchargement
	Antivirus       bool   `json:"antivirus"`
	AntivirusChemin string `json:"antivirusChemin"` // vide = Microsoft Defender
	AntivirusArgs   string `json:"antivirusArgs"`
	Automatisation  bool   `json:"automatisation"`
	AutoChemin      string `json:"autoChemin"`
	AutoArgs        string `json:"autoArgs"`

	// BitTorrent (pris en compte au prochain démarrage de l'application)
	BTDHT         bool   `json:"btDht"`
	BTPEX         bool   `json:"btPex"`
	BTUPnP        bool   `json:"btUpnp"`
	BTChiffrement string `json:"btChiffrement"` // "preferer", "exiger" ou "desactiver"
	BTPort        int    `json:"btPort"`        // 0 = choisi par Windows
	BTPartager    bool   `json:"btPartager"`    // continuer à partager après la fin

	ProxyMode      string `json:"proxyMode"` // "systeme", "aucun" ou "manuel"
	ProxyHTTPHote  string `json:"proxyHttpHote"`
	ProxyHTTPPort  string `json:"proxyHttpPort"`
	ProxySOCKSHote string `json:"proxySocksHote"`
	ProxySOCKSPort string `json:"proxySocksPort"`
	ProxyUser      string `json:"proxyUser"`
	ProxyMdp       string `json:"proxyMdp"`        // en clair en mémoire seulement
	ProxyMdpChif   string `json:"proxyMdpChiffre"` // version chiffrée écrite sur disque

	// Débrideur : le service télécharge le torrent sur ses serveurs, puis on récupère
	// les fichiers en HTTPS (passe par le proxy, contrairement au BitTorrent)
	Debrideur         string            `json:"debrideur"`            // "", "realdebrid", "alldebrid" ou "torbox"
	DebrideurCle      string            `json:"debrideurCle"`         // clé du service choisi (déduite de DebrideurCles)
	DebrideurCles     map[string]string `json:"debrideurCles"`        // une clé par service, en clair en mémoire seulement
	DebrideurClesChif string            `json:"debrideurClesChiffre"` // toutes les clés, chiffrées, écrites sur disque

	Capture            bool   `json:"capture"`
	CaptureConfirmer   bool   `json:"captureConfirmer"`
	CaptureTailleMinMo int    `json:"captureTailleMinMo"`
	CaptureIgnorer     string `json:"captureIgnorer"` // extensions séparées par des virgules
}

var (
	reglages   Reglages
	reglagesMu sync.Mutex
)

func dossierAppli() string {
	d := filepath.Join(os.Getenv("APPDATA"), "Telechargeur")
	os.MkdirAll(d, 0755)
	return d
}

func reglagesParDefaut() Reglages {
	return Reglages{
		Dossier:          filepath.Join(os.Getenv("USERPROFILE"), "Downloads"),
		MaxSimultanes:    3,
		FichierExiste:    "actualiser",
		Theme:            "systeme",
		Palette:          "violet",
		MajAuto:          true,
		ZoneNotif:        true,
		ProgDebut:        "23:00",
		ProgFin:          "06:00",
		PlafondMo:        2048,
		FinAction:        "rien",
		PressePapiers:    true,
		AboHeures:        6,
		ModeVitesse:      "haut",
		VitesseBasKo:     256,
		VitesseMoyenKo:   4096,
		Moteur:           "auto",
		Connexions:       8,
		Notifications:    true,
		NotifErreurs:     true,
		EmpecherVeille:   true,
		AntivirusArgs:    "%path%",
		AutoArgs:         "%path%",
		BTDHT:            true,
		BTPEX:            true,
		BTUPnP:           true,
		BTChiffrement:    "preferer",
		ProxyMode:        "systeme",
		Capture:          true,
		CaptureConfirmer: true,
		CaptureIgnorer:   ".html,.htm,.json,.xml",
	}
}

// dpapi chiffre (proteger=true) ou déchiffre des octets pour le compte Windows courant.
func dpapi(data []byte, proteger bool) ([]byte, error) {
	if len(data) == 0 {
		return nil, nil
	}
	in := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var out windows.DataBlob
	var err error
	if proteger {
		err = windows.CryptProtectData(&in, nil, nil, 0, nil, 0, &out)
	} else {
		err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, 0, &out)
	}
	if err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return append([]byte(nil), unsafe.Slice(out.Data, out.Size)...), nil
}

func chargerReglages() {
	r := reglagesParDefaut()
	if b, err := os.ReadFile(filepath.Join(dossierAppli(), "reglages.json")); err == nil {
		json.Unmarshal(b, &r)
		if chif, err := base64.StdEncoding.DecodeString(r.ProxyMdpChif); err == nil {
			if clair, err := dpapi(chif, false); err == nil {
				r.ProxyMdp = string(clair)
			}
		}
		if chif, err := base64.StdEncoding.DecodeString(r.DebrideurClesChif); err == nil {
			if clair, err := dpapi(chif, false); err == nil {
				json.Unmarshal(clair, &r.DebrideurCles)
			}
		}
	}
	if r.MaxSimultanes < 1 {
		r.MaxSimultanes = 1
	}
	r.DebrideurCle = r.DebrideurCles[r.Debrideur] // clé du service actif
	reglagesMu.Lock()
	reglages = r
	reglagesMu.Unlock()
}

func sauverReglages(r Reglages) error {
	if r.MaxSimultanes < 1 {
		r.MaxSimultanes = 1
	}
	if r.MaxSimultanes > 10 {
		r.MaxSimultanes = 10
	}
	r.DebrideurCle = r.DebrideurCles[r.Debrideur] // clé du service actif
	reglagesMu.Lock()
	reglages = r
	reglagesMu.Unlock()

	disque := r
	disque.ProxyMdp = ""
	disque.ProxyMdpChif = ""
	if chif, err := dpapi([]byte(r.ProxyMdp), true); err == nil && chif != nil {
		disque.ProxyMdpChif = base64.StdEncoding.EncodeToString(chif)
	}
	disque.DebrideurCle, disque.DebrideurCles, disque.DebrideurClesChif = "", nil, ""
	if clair, _ := json.Marshal(r.DebrideurCles); len(r.DebrideurCles) > 0 {
		if chif, err := dpapi(clair, true); err == nil && chif != nil {
			disque.DebrideurClesChif = base64.StdEncoding.EncodeToString(chif)
		}
	}
	b, _ := json.MarshalIndent(disque, "", "  ")
	return os.WriteFile(filepath.Join(dossierAppli(), "reglages.json"), b, 0600)
}

// limiteKo : vitesse maximale du mode choisi (0 = illimitée)
func (r Reglages) limiteKo() int {
	switch r.ModeVitesse {
	case "bas":
		return r.VitesseBasKo
	case "moyen":
		return r.VitesseMoyenKo
	}
	return r.VitesseHautKo
}

func lireReglages() Reglages {
	reglagesMu.Lock()
	defer reglagesMu.Unlock()
	return reglages
}

// proxyCourant renvoie le proxy à utiliser pour une requête (nil = connexion directe).
// Les adresses locales (ce PC, réseau local) ne passent jamais par le proxy.
func proxyCourant(req *http.Request) (*url.URL, error) {
	h := req.URL.Hostname()
	if ip := net.ParseIP(h); h == "localhost" || (ip != nil && (ip.IsLoopback() || ip.IsPrivate())) {
		return nil, nil
	}
	r := lireReglages()
	var hote, port, schema string
	switch r.ProxyMode {
	case "manuel":
		if r.ProxyHTTPHote != "" {
			hote, port, schema = r.ProxyHTTPHote, r.ProxyHTTPPort, "http"
		} else if r.ProxySOCKSHote != "" {
			hote, port, schema = r.ProxySOCKSHote, r.ProxySOCKSPort, "socks5"
		}
	case "systeme":
		d := DetecterProxySysteme()
		hote, port, schema = d.Hote, d.Port, "http"
	}
	if hote == "" {
		return nil, nil
	}
	u := &url.URL{Scheme: schema, Host: strings.TrimSpace(hote)}
	if port != "" {
		u.Host += ":" + strings.TrimSpace(port)
	}
	if r.ProxyMode == "manuel" && r.ProxyUser != "" {
		u.User = url.UserPassword(r.ProxyUser, r.ProxyMdp)
	}
	return u, nil
}

// DetectionProxy : résultat renvoyé à l'interface.
type DetectionProxy struct {
	Hote    string `json:"hote"`
	Port    string `json:"port"`
	Message string `json:"message"`
}

// DetecterProxySysteme lit le proxy réglé dans Windows (Paramètres > Réseau > Proxy).
func DetecterProxySysteme() DetectionProxy {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Internet Settings`, registry.QUERY_VALUE)
	if err == nil {
		defer k.Close()
		actif, _, _ := k.GetIntegerValue("ProxyEnable")
		serveur, _, _ := k.GetStringValue("ProxyServer")
		if actif == 1 && serveur != "" {
			choisi := serveur
			// Format par protocole : « http=h:p;https=h:p »
			if strings.Contains(serveur, "=") {
				for _, part := range strings.Split(serveur, ";") {
					kv := strings.SplitN(part, "=", 2)
					if len(kv) == 2 && (kv[0] == "https" || kv[0] == "http") {
						choisi = kv[1]
						if kv[0] == "https" {
							break
						}
					}
				}
			}
			h, p := separerHotePort(choisi)
			return DetectionProxy{h, p, "Proxy Windows détecté."}
		}
		if pac, _, _ := k.GetStringValue("AutoConfigURL"); pac != "" {
			return DetectionProxy{"", "", "Windows utilise un script de configuration automatique : renseigne le proxy à la main."}
		}
	}
	for _, v := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy"} {
		if s := os.Getenv(v); s != "" {
			if u, err := url.Parse(s); err == nil && u.Host != "" {
				return DetectionProxy{u.Hostname(), u.Port(), "Proxy détecté (variable " + v + ")."}
			}
		}
	}
	return DetectionProxy{"", "", "Aucun proxy configuré sur ce PC : connexion directe."}
}

func separerHotePort(s string) (string, string) {
	s = strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(s), "http://"), "https://")
	if i := strings.LastIndex(s, ":"); i > 0 {
		return s[:i], s[i+1:]
	}
	return s, ""
}
