<p align="center"><img src="frontend/dist/logo.png" width="128" alt="Turbo-Downloader"></p>

<h1 align="center">Turbo-Downloader</h1>

<p align="center">
  <a href="https://github.com/kutatherman/turbo-downloader/releases/latest/download/Turbo-Downloader-Setup.exe"><img src="https://img.shields.io/badge/T%C3%A9l%C3%A9charger%20%2F%20Download-Windows%2010%2F11-ffb400?style=for-the-badge&logo=windows&logoColor=white" alt="Télécharger / Download"></a>
  <br>
  <a href="https://kutatherman.github.io/turbo-downloader/">Site / Website</a>
</p>

<p align="center"><b>Français</b> · <a href="#english">English</a></p>

Gestionnaire de téléchargements pour Windows, pensé pour les connexions instables :
un téléchargement coupé reprend toujours là où il s'était arrêté, jamais de zéro.

## Fonctions

- **Reprise après coupure** à l'octet près, même après un redémarrage du PC.
- **Plusieurs connexions par fichier** (jusqu'à 16) pour aller plus vite.
- **Vérification** des fichiers reçus : taille, MD5, SHA-256.
- **Proxy** HTTP ou SOCKS, avec identifiant et mot de passe, détection automatique du proxy Windows.
- **Capture des téléchargements** de Chrome, Edge et Firefox (extension fournie).
- **Analyse d'une page** pour lister les fichiers à télécharger.
- **Vidéos des pages web** : choix de la qualité, audio seul (MP3 / M4A), sous-titres, listes de lecture (moteur [yt-dlp](https://github.com/yt-dlp/yt-dlp)).
- **Torrents et liens magnet**, avec passage possible par un service en ligne (TorBox, Real-Debrid, AllDebrid) quand le réseau bloque le pair-à-pair.
- **Limites de vitesse** (Bas / Moyen / Haut), téléchargements simultanés réglables.
- **Après le téléchargement** : analyse antivirus (Microsoft Defender ou autre), lancement d'un programme.
- **Programmation** (forfait nuit, heures creuses) et **plafond de données par jour**, compteur des Mo consommés.
- **Relance automatique** des téléchargements en erreur dès que la connexion revient.
- **Veille ou arrêt du PC** quand toute la file est terminée (60 s pour annuler).
- **Mises à jour automatiques** de l'application et de yt-dlp.
- **Icône près de l'horloge** et notifications Windows : la fenêtre se ferme, les téléchargements continuent.
- **Rangement automatique** par type (Vidéos, Musique, Documents…).
- **Liens Google Drive, Mediafire, Dropbox et OneDrive** : le vrai fichier est trouvé tout seul.
- **Envoi depuis le téléphone** par le Wi-Fi (page web protégée par un code).
- **Presse-papiers** : un lien de fichier copié est proposé au téléchargement.
- **Abonnements** à des chaînes et playlists YouTube : les nouvelles vidéos arrivent toutes seules.
- **Langue audio** au choix pour les vidéos doublées.
- **Alerte « déjà téléchargé »** et **sauvegarde des réglages** dans un fichier.
- Interface en **français et en anglais**, 4 palettes de couleurs, mode clair / sombre, interface adaptée aux petites fenêtres.

## Installation

Télécharge `Turbo-Downloader-Setup.exe` dans les [Releases](../../releases), puis lance-le.
Sans installation : `Turbo-Downloader-portable.zip` (à décompresser, par exemple sur une clé USB).
L'installateur propose d'ouvrir les fichiers `.torrent` et les liens magnet avec l'application,
et de préparer l'extension pour Chrome ou Edge.

Si Windows affiche « Windows a protégé votre ordinateur » : **Informations complémentaires** → **Exécuter quand même**
(le programme n'a pas encore de signature payante).

Extension Firefox : sur [addons.mozilla.org](https://addons.mozilla.org/firefox/addon/turbo-downloader-capture/).

## Compiler depuis le code

Prérequis : [Go](https://go.dev/dl/) 1.27 ou plus récent, Windows 10/11 64 bits (WebView2 est inclus dans Windows 11).

```powershell
go build -tags desktop,production -ldflags "-s -w -H windowsgui" -o build\Turbo-Downloader.exe .
```

L'icône et le manifeste Windows sont déjà dans `rsrc_windows_amd64.syso`. Pour les refaire :

```powershell
go install github.com/akavel/rsrc@latest
rsrc -manifest app.manifest -ico logo.ico -arch amd64 -o rsrc_windows_amd64.syso
```

Installateur : [Inno Setup 6](https://jrsoftware.org/isinfo.php), puis `ISCC.exe installateur.iss`.

## Confidentialité

L'application ne collecte aucune donnée et n'envoie rien à un serveur tiers.
L'extension de navigateur ne parle qu'à l'application locale (127.0.0.1).
Détails : [politique de confidentialité](https://kutatherman.github.io/turbo-downloader/confidentialite.html).

---

<a id="english"></a>

## English

Download manager for Windows, built for unstable connections: an interrupted download always
resumes where it stopped, never from zero.

**Features**: byte-exact resume (even after a reboot), up to 16 connections per file, file
verification (size, MD5, SHA-256), HTTP/SOCKS proxy with authentication, download capture from
Chrome, Edge and Firefox, page analysis, web page videos (quality, audio only, subtitles, playlists,
powered by yt-dlp), torrents and magnet links with optional online services when peer-to-peer is
blocked, speed limits, antivirus scan after download, scheduling (night plans) and daily data cap,
automatic retry when the connection comes back, sleep or shutdown when the queue is done, automatic
updates, tray icon with Windows notifications, sorting by file type, Google Drive / Mediafire / Dropbox /
OneDrive links, sending links from your phone over Wi-Fi, clipboard monitoring, YouTube channel and
playlist subscriptions, audio language choice, "already downloaded" warning, settings backup, French and English interface,
light / dark themes.

**Install**: get `Turbo-Downloader-Setup.exe` (or the portable `Turbo-Downloader-portable.zip`) from the [Releases](../../releases). If Windows shows
"Windows protected your PC", click **More info** → **Run anyway** (the program is not code-signed yet).

**Build**: Go 1.27+, then
`go build -tags desktop,production -ldflags "-s -w -H windowsgui" -o build\Turbo-Downloader.exe .`

**Privacy**: no data collection; the browser extension only talks to the local application
(127.0.0.1). See the [privacy policy](https://kutatherman.github.io/turbo-downloader/confidentialite.html).

---

© Herman — tous droits réservés / all rights reserved.
