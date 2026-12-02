// Actions lancées quand un téléchargement se termine : analyse antivirus
// (Microsoft Defender ou antivirus choisi) puis programme externe (automatisation).
package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// argsAvecChemin découpe les arguments et remplace %path% par le chemin du fichier
func argsAvecChemin(args, chemin string) []string {
	var out []string
	for _, a := range strings.Fields(args) {
		out = append(out, strings.ReplaceAll(a, "%path%", chemin))
	}
	if !strings.Contains(args, "%path%") {
		out = append(out, chemin)
	}
	return out
}

// apresTelechargement : antivirus puis automatisation, selon les réglages
func (g *Gestion) apresTelechargement(d *DL) {
	r := lireReglages()
	chemin := filepath.Join(d.Dossier, d.Nom)

	if r.Antivirus {
		g.maj(d, func(d *DL) { d.Message = "Analyse antivirus…" })
		var cmd *exec.Cmd
		if r.AntivirusChemin == "" {
			defender := filepath.Join(os.Getenv("ProgramFiles"), "Windows Defender", "MpCmdRun.exe")
			cmd = exec.Command(defender, "-Scan", "-ScanType", "3", "-File", chemin)
		} else {
			cmd = exec.Command(r.AntivirusChemin, argsAvecChemin(r.AntivirusArgs, chemin)...)
		}
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
		err := cmd.Run()
		switch {
		case err == nil:
			g.maj(d, func(d *DL) { d.Message += " · antivirus : aucune menace" })
		case r.AntivirusChemin == "" && cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 2:
			g.maj(d, func(d *DL) { d.Message = "⚠ Menace détectée par Microsoft Defender" })
			g.toast("erreur", "Menace détectée dans "+d.Nom+" : Defender l'a traitée")
		default:
			g.maj(d, func(d *DL) { d.Message += " · analyse antivirus impossible" })
		}
	}

	if r.Automatisation && r.AutoChemin != "" {
		cmd := exec.Command(r.AutoChemin, argsAvecChemin(r.AutoArgs, chemin)...)
		cmd.Dir = d.Dossier
		if cmd.Start() != nil {
			g.toast("erreur", "Programme de fin de téléchargement introuvable : "+r.AutoChemin)
		}
	}
}
