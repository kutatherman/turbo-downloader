// Application par défaut pour les fichiers .torrent et les liens magnet.
// Enregistrement dans HKCU (pas besoin de droits administrateur) + déclaration
// « RegisteredApplications » pour que Windows propose l'application dans
// Paramètres > Applications par défaut. Si l'utilisateur a déjà choisi une autre
// application, Windows protège ce choix : on ouvre alors la page des paramètres.
package main

import (
	"os"
	"os/exec"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	progTorrent = "TurboDownloader.torrent"
	progMagnet  = "TurboDownloader.magnet"
)

type EtatDefaut struct {
	Torrent bool   `json:"torrent"` // .torrent s'ouvre avec l'application
	Magnet  bool   `json:"magnet"`  // magnet: s'ouvre avec l'application
	Message string `json:"message"`
}

func ecrireCle(chemin string, valeurs map[string]string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, chemin, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	for nom, v := range valeurs {
		if err := k.SetStringValue(nom, v); err != nil {
			return err
		}
	}
	return nil
}

func lireValeur(chemin, nom string) string {
	k, err := registry.OpenKey(registry.CURRENT_USER, chemin, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	v, _, _ := k.GetStringValue(nom)
	return v
}

// choixUtilisateur : application choisie par l'utilisateur dans Windows ("" si aucune)
func choixTorrent() string {
	return lireValeur(`Software\Microsoft\Windows\CurrentVersion\Explorer\FileExts\.torrent\UserChoice`, "ProgId")
}
func choixMagnet() string {
	return lireValeur(`Software\Microsoft\Windows\Shell\Associations\UrlAssociations\magnet\UserChoice`, "ProgId")
}

func etatParDefaut() EtatDefaut {
	ct, cm := choixTorrent(), choixMagnet()
	t := ct == progTorrent || (ct == "" && lireValeur(`Software\Classes\.torrent`, "") == progTorrent)
	m := cm == progMagnet || (cm == "" && lireValeur(`Software\Classes\magnet\shell\open\command`, "") == commandeOuvrir())
	e := EtatDefaut{Torrent: t, Magnet: m}
	switch {
	case t && m:
		e.Message = "Turbo-Downloader ouvre les fichiers .torrent et les liens magnet."
	default:
		e.Message = "Une autre application ouvre encore les torrents."
	}
	return e
}

func commandeOuvrir() string {
	exe, _ := os.Executable()
	return `"` + exe + `" "%1"`
}

// definirParDefaut enregistre l'application puis, si Windows protège un autre choix,
// ouvre la page « Applications par défaut » pour que l'utilisateur confirme.
func definirParDefaut() EtatDefaut {
	exe, _ := os.Executable()
	icone := exe + ",0"
	cmd := commandeOuvrir()
	cles := []struct {
		chemin  string
		valeurs map[string]string
	}{
		{`Software\Classes\` + progTorrent, map[string]string{"": "Fichier torrent"}},
		{`Software\Classes\` + progTorrent + `\DefaultIcon`, map[string]string{"": icone}},
		{`Software\Classes\` + progTorrent + `\shell\open\command`, map[string]string{"": cmd}},
		{`Software\Classes\.torrent`, map[string]string{"": progTorrent, "Content Type": "application/x-bittorrent"}},
		{`Software\Classes\.torrent\OpenWithProgids`, map[string]string{progTorrent: ""}},
		{`Software\Classes\` + progMagnet, map[string]string{"": "Lien magnet", "URL Protocol": ""}},
		{`Software\Classes\` + progMagnet + `\DefaultIcon`, map[string]string{"": icone}},
		{`Software\Classes\` + progMagnet + `\shell\open\command`, map[string]string{"": cmd}},
		{`Software\Classes\magnet`, map[string]string{"": "URL:Magnet", "URL Protocol": ""}},
		{`Software\Classes\magnet\DefaultIcon`, map[string]string{"": icone}},
		{`Software\Classes\magnet\shell\open\command`, map[string]string{"": cmd}},
		// Déclaration auprès de Windows (liste des applications par défaut)
		{`Software\Turbo-Downloader\Capabilities`, map[string]string{"ApplicationName": "Turbo-Downloader", "ApplicationDescription": "Gestionnaire de téléchargements et de torrents"}},
		{`Software\Turbo-Downloader\Capabilities\FileAssociations`, map[string]string{".torrent": progTorrent}},
		{`Software\Turbo-Downloader\Capabilities\URLAssociations`, map[string]string{"magnet": progMagnet}},
		{`Software\RegisteredApplications`, map[string]string{"Turbo-Downloader": `Software\Turbo-Downloader\Capabilities`}},
	}
	for _, c := range cles {
		if err := ecrireCle(c.chemin, c.valeurs); err != nil {
			return EtatDefaut{Message: "Écriture dans le registre impossible : " + err.Error()}
		}
	}
	// Prévient l'Explorateur que les associations ont changé
	windows.NewLazySystemDLL("shell32.dll").NewProc("SHChangeNotify").Call(0x08000000, 0, 0, 0)

	e := etatParDefaut()
	if !e.Torrent || !e.Magnet {
		// Choix protégé par Windows : l'utilisateur doit confirmer dans les Paramètres
		exec.Command("cmd", "/c", "start", "", "ms-settings:defaultapps?registeredAppUser=Turbo-Downloader").Start()
		e.Message = "Windows demande ta confirmation : dans la fenêtre qui s'ouvre, choisis Turbo-Downloader pour .torrent et MAGNET."
	}
	return e
}
