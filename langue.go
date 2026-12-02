// Langue de l'application : choisie dans les préférences (« fr » ou « en »), sinon celle de
// Windows. L'interface web se traduit elle-même (frontend/dist/i18n.js) ; tr() sert aux textes
// affichés par Windows (zone de notification, notifications, fenêtres de choix de fichier).
package main

import "golang.org/x/sys/windows"

var procGetUserDefaultUILanguage = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage")

func langueEffective() string {
	if l := lireReglages().Langue; l == "fr" || l == "en" {
		return l
	}
	// Identifiant de langue Windows : les 10 bits de poids faible valent 0x0C pour le français
	if id, _, _ := procGetUserDefaultUILanguage.Call(); id&0x3ff == 0x0c {
		return "fr"
	}
	return "en"
}

// tr choisit le texte selon la langue de l'application
func tr(fr, en string) string {
	if langueEffective() == "en" {
		return en
	}
	return fr
}
