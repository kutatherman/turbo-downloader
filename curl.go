// Moteur curl : utilise curl.exe (fourni avec Windows 10/11) quand la connexion casse les
// longs transferts sécurisés (« tls: bad record MAC »). curl reprend à l'octet près (-C -).
// Les données sensibles (cookies, mot de passe du proxy) passent par un fichier de
// configuration temporaire, jamais par la ligne de commande.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// cheminCurl : curl.exe de Windows, sinon celui livré à côté du programme
func cheminCurl() string {
	exe, _ := os.Executable()
	for _, c := range []string{
		filepath.Join(os.Getenv("SystemRoot"), "System32", "curl.exe"),
		filepath.Join(filepath.Dir(exe), "curl", "curl.exe"),
	} {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}

// guillemets pour le fichier de configuration curl
func cfgVal(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", "", "\r", "").Replace(s) + `"`
}

// telechargerCurl continue le fichier .part avec curl jusqu'à la fin ou une erreur.
// suivi(octets reçus) est appelé régulièrement pour la progression.
func telechargerCurl(ctx context.Context, d *DL, lien, part string, limiteKo int, suivi func(int64)) error {
	curl := cheminCurl()
	if curl == "" {
		return errors.New("curl.exe introuvable")
	}

	// Fichier de configuration temporaire (supprimé à la fin)
	var cfg strings.Builder
	ua := d.UA
	if ua == "" {
		ua = uaDefaut
	}
	fmt.Fprintf(&cfg, "user-agent = %s\n", cfgVal(ua))
	if d.Referer != "" {
		fmt.Fprintf(&cfg, "referer = %s\n", cfgVal(d.Referer))
	}
	if d.Cookie != "" {
		fmt.Fprintf(&cfg, "header = %s\n", cfgVal("Cookie: "+d.Cookie))
	}
	if p, _ := proxyCourant(nil); p != nil {
		if p.User != nil {
			mdp, _ := p.User.Password()
			fmt.Fprintf(&cfg, "proxy-user = %s\n", cfgVal(p.User.Username()+":"+mdp))
			p.User = nil
		}
		fmt.Fprintf(&cfg, "proxy = %s\n", cfgVal(p.String()))
	}
	fmt.Fprintf(&cfg, "url = %s\n", cfgVal(lien))
	tmp, err := os.CreateTemp("", "telechargeur-curl-*.cfg")
	if err != nil {
		return err
	}
	tmp.WriteString(cfg.String())
	tmp.Close()
	defer os.Remove(tmp.Name())

	args := []string{"-K", tmp.Name(), "-L", "-f", "-s", "-S", "-C", "-", "-o", part,
		"--connect-timeout", "30", "--speed-limit", "1", "--speed-time", "60"}
	if limiteKo > 0 {
		args = append(args, "--limit-rate", fmt.Sprintf("%dk", limiteKo))
	}
	cmd := exec.CommandContext(ctx, curl, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // pas de fenêtre noire
	var errSortie strings.Builder
	cmd.Stderr = &errSortie
	if err := cmd.Start(); err != nil {
		return err
	}

	// Suivi de la progression en lisant la taille du fichier
	fin := make(chan error, 1)
	go func() { fin <- cmd.Wait() }()
	tic := time.NewTicker(700 * time.Millisecond)
	defer tic.Stop()
	for {
		select {
		case err := <-fin:
			suivi(fsize(part))
			if err != nil && ctx.Err() == nil {
				msg := strings.TrimSpace(errSortie.String())
				if msg == "" {
					msg = err.Error()
				}
				return errors.New("curl : " + msg)
			}
			return ctx.Err()
		case <-tic.C:
			suivi(fsize(part))
		}
	}
}
