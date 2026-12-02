// Traduction de l'interface. Le français est la langue d'origine (textes du HTML, d'app.js et
// messages du moteur Go). En anglais, chaque texte affiché, y compris ceux ajoutés plus tard
// (liste, messages, notifications), est remplacé d'après le dictionnaire EN et les motifs MOTIFS.
// Changer de langue recharge la page (voir app.js) : il n'y a pas de retour arrière à gérer.
"use strict";

let LANGUE = "fr";

// Textes exacts (espaces multiples ramenés à un seul)
const EN = {
  // Barre latérale, barre d'outils, liste
  "Tous": "All", "En cours": "Active", "Terminés": "Finished", "En pause": "Paused", "Erreurs": "Errors",
  "Torrents": "Torrents", "Vidéo Tube": "Video Tube", "Débrideur": "Debrid service", "Préférences": "Settings",
  "＋ Ajouter": "＋ Add", "⇅ Torrent": "⇅ Torrent", "▶ Vidéo YouTube": "▶ YouTube video",
  "Rechercher dans les téléchargements…": "Search downloads…",
  "Nombre de téléchargements en même temps": "Number of downloads at the same time",
  "Simultanés": "Simultaneous", "Tout reprendre": "Resume all", "Tout mettre en pause": "Pause all",
  "Retirer les terminés de la liste": "Remove finished downloads from the list",
  "Nouveautés": "What's new", "Installer maintenant": "Install now", "Plus tard": "Later",
  "Nom": "Name", "Taille": "Size", "Progression": "Progress", "Vitesse": "Speed", "Restant": "Remaining", "Ajouté": "Added",
  "Aucun téléchargement": "No downloads", "Clique sur": "Click",
  "pour coller un ou plusieurs liens, ou lance un téléchargement depuis Chrome, Edge ou Firefox.":
    "to paste one or more links, or start a download from Chrome, Edge or Firefox.",
  "⚠ Hors ligne": "⚠ Offline", "Ouvrir la programmation": "Open the schedule",
  "Données téléchargées aujourd'hui": "Data downloaded today",
  "Changer le mode de vitesse (Bas / Moyen / Haut)": "Change the speed mode (Low / Medium / High)",
  "Pause / reprendre": "Pause / resume", "Ouvrir le dossier": "Open folder", "Mettre en pause": "Pause", "Reprendre": "Resume",
  "En attente": "Waiting", "Vérification": "Verifying", "Terminé": "Done", "Erreur": "Error",
  "⚡ BAS": "⚡ LOW", "⚡ MOYEN": "⚡ MEDIUM", "⚡ HAUT": "⚡ HIGH",
  "Capture navigateur : active": "Browser capture: on", "Capture navigateur : coupée": "Browser capture: off",
  "Proxy : système": "Proxy: system", "Sans proxy": "No proxy",

  // Menu clic droit
  "Ouvrir le fichier": "Open file", "Changer le lien…": "Change link…", "⚡ Débrider ce torrent": "⚡ Send this torrent to the debrid service",
  "Copier le lien": "Copy link", "Retirer de la liste": "Remove from list", "Supprimer avec les fichiers…": "Delete with files…",

  // Fenêtre « Ajouter »
  "Ajouter des téléchargements": "Add downloads",
  "Colle un ou plusieurs liens (un par ligne) : fichiers directs, liens magnet, ou l'adresse d'une page à analyser.":
    "Paste one or more links (one per line): direct files, magnet links, or the address of a page to scan.",
  "🔍 Analyser la page (1er lien)": "🔍 Scan the page (1st link)", "Fichiers trouvés sur la page": "Files found on the page",
  "Tout cocher": "Select all", "Tout décocher": "Select none", "Enregistrer dans": "Save to", "Parcourir…": "Browse…",
  "Annuler": "Cancel", "Télécharger": "Download", "Envoyé par le navigateur": "Sent by the browser",
  "Analyse en cours…": "Scanning…", "C'est déjà un fichier direct : il sera téléchargé tel quel.": "This is already a direct file: it will be downloaded as is.",
  "Aucun fichier trouvé sur cette page.": "No files found on this page.", "Aucun lien à télécharger": "No link to download",
  "Colle d'abord un lien": "Paste a link first",
  "aucun lien http://, https:// ou magnet: valide": "no valid http://, https:// or magnet: link",

  // Fenêtre « Torrent »
  "Ajouter un torrent": "Add a torrent", "Colle un lien magnet, ou choisis un fichier .torrent.": "Paste a magnet link, or choose a .torrent file.",
  "📄 Choisir un fichier .torrent…": "📄 Choose a .torrent file…", "Méthode de téléchargement": "Download method",
  "BitTorrent direct (depuis les autres utilisateurs)": "Direct BitTorrent (from other users)",
  "⚡ Débrideur (le service télécharge, puis lien direct par le proxy)": "⚡ Debrid service (it downloads, then a direct link through the proxy)",
  "Colle un lien magnet ou choisis un fichier .torrent": "Paste a magnet link or choose a .torrent file",
  "Torrent ajouté": "Torrent added", "Torrent confié au débrideur": "Torrent sent to the debrid service",
  "Configure d'abord un débrideur (menu ⚡ Débrideur)": "Set up a debrid service first (⚡ Debrid service menu)",

  // Fenêtre « Vidéo »
  "Télécharger une vidéo": "Download a video", "Première utilisation : installer les outils vidéo": "First use: install the video tools",
  "yt-dlp (lecture des vidéos YouTube et de 1 800 autres sites) et ffmpeg (assemblage image + son, conversion MP3). Gratuits, environ 160 Mo, téléchargés une seule fois, avec reprise en cas de coupure.":
    "yt-dlp (reads videos from YouTube and 1,800 other sites) and ffmpeg (joins picture + sound, converts to MP3). Free, about 160 MB, downloaded once, resumed if the connection drops.",
  "Installer les outils vidéo": "Install the video tools",
  "Colle le lien d'une vidéo ou d'une playlist YouTube, puis clique sur Analyser.": "Paste the link of a YouTube video or playlist, then click Analyze.",
  "Analyser": "Analyze", "Analyse…": "Analyzing…", "Voir la playlist entière…": "See the whole playlist…",
  "Type": "Type", "Vidéo": "Video", "Audio seulement": "Audio only", "Qualité": "Quality", "Format": "Format",
  "Débit MP3": "MP3 bitrate", "320 kbit/s (meilleur)": "320 kbit/s (best)", "192 kbit/s (recommandé)": "192 kbit/s (recommended)",
  "128 kbit/s (fichier léger)": "128 kbit/s (small file)", "Variable (qualité maximale)": "Variable (highest quality)",
  "Sous-titres (français et anglais, intégrés à la vidéo)": "Subtitles (French and English, embedded in the video)",
  "MP3 (lisible partout)": "MP3 (plays everywhere)", "M4A (qualité d'origine, sans conversion)": "M4A (original quality, no conversion)",
  "MP4 (lisible partout)": "MP4 (plays everywhere)", "MKV (meilleure qualité possible)": "MKV (best possible quality)",
  "La meilleure disponible": "Best available", "Colle d'abord le lien de la vidéo": "Paste the video link first",
  "Lecture de la playlist…": "Reading the playlist…", "Connexion à YouTube…": "Connecting to YouTube…",
  "Lecture de la page YouTube…": "Reading the YouTube page…", "Recherche des qualités disponibles…": "Looking for available qualities…",
  "Téléchargement des outils…": "Downloading the tools…", "Outils vidéo installés": "Video tools installed",
  "Playlist": "Playlist",

  // Changer le lien, confirmation, fin de file
  "Changer le lien": "Change the link",
  "Colle un nouveau lien vers le même fichier. La partie déjà téléchargée est conservée.": "Paste a new link to the same file. The part already downloaded is kept.",
  "Remplacer": "Replace", "Confirmer": "Confirm", "Lien copié": "Link copied", "Retiré de la liste": "Removed from the list",
  "Supprimer avec les fichiers ?": "Delete with the files?",
  "Colle un lien qui commence par http:// ou https://": "Paste a link starting with http:// or https://",
  "Lien remplacé : le téléchargement continue là où il s'était arrêté": "Link replaced: the download continues where it stopped",
  "Tous les téléchargements sont terminés.": "All downloads are finished.", "Mise en veille du PC": "Putting the PC to sleep",
  "Arrêt du PC": "Shutting down the PC", "Action annulée : le PC reste allumé": "Cancelled: the PC stays on",

  // Préférences : onglets
  "Général": "General", "Réseau et proxy": "Network and proxy", "Vitesse et moteur": "Speed and engine", "Navigateurs": "Browsers",
  "BitTorrent": "BitTorrent", "Antivirus et automatisation": "Antivirus and automation", "Programmation et données": "Schedule and data",
  "Notifications et veille": "Notifications and sleep", "Apparence et langue": "Appearance and language", "Mises à jour": "Updates",

  // Général
  "Dossier de téléchargement par défaut": "Default download folder", "Téléchargements simultanés (1 à 10)": "Simultaneous downloads (1 to 10)",
  "Si le fichier existe déjà": "If the file already exists", "Réactualiser": "Refresh",
  ": si ce fichier est déjà en cours ou bloqué, le nouveau lien remplace l'ancien et le téléchargement reprend où il en était (recommandé)":
    ": if this file is already in progress or stuck, the new link replaces the old one and the download resumes where it was (recommended)",
  "Renommer": "Rename", ": nouveau téléchargement à part (« fichier (1).zip »)": ": separate new download (\"file (1).zip\")",
  ": nouveau téléchargement qui écrase l'ancien fichier": ": new download that overwrites the old file",
  "Ranger les fichiers par type dans des sous-dossiers (Vidéos, Musique, Images, Documents, Archives, Programmes)":
    "Sort files by type into subfolders (Videos, Music, Pictures, Documents, Archives, Programs)",
  "La croix ferme la fenêtre mais garde l'application près de l'horloge (les téléchargements continuent)":
    "The close button hides the window but keeps the application next to the clock (downloads continue)",
  "Torrents : application par défaut": "Torrents: default application",
  "Ouvrir les .torrent et les liens magnet avec Turbo-Downloader": "Open .torrent files and magnet links with Turbo-Downloader",
  "✔ Déjà l'application par défaut — refaire l'association": "✔ Already the default application — set it again",
  "Turbo-Downloader ouvre les fichiers .torrent et les liens magnet.": "Turbo-Downloader opens .torrent files and magnet links.",
  "Une autre application ouvre encore les torrents.": "Another application still opens torrents.",
  "Windows demande ta confirmation : dans la fenêtre qui s'ouvre, choisis Turbo-Downloader pour .torrent et MAGNET.":
    "Windows asks for your confirmation: in the window that opens, choose Turbo-Downloader for .torrent and MAGNET.",

  // Réseau
  "Proxy": "Proxy", "Proxy système (celui de Windows)": "System proxy (the Windows one)", "Pas de proxy": "No proxy",
  "Configurer manuellement": "Manual configuration", "Adresse": "Address", "Port": "Port", "facultatif": "optional",
  "Identifiant": "Username", "si le proxy en demande un": "if the proxy requires one", "Mot de passe": "Password",
  "Afficher": "Show", "Masquer": "Hide", "Détecter le proxy du PC": "Detect this PC's proxy",
  "Le mot de passe est chiffré par Windows : seul ton compte peut le relire. Les torrents ne passent pas par le proxy.":
    "The password is encrypted by Windows: only your account can read it. Torrents do not go through the proxy.",
  "Proxy Windows détecté.": "Windows proxy detected.",
  "Windows utilise un script de configuration automatique : renseigne le proxy à la main.": "Windows uses an automatic configuration script: enter the proxy manually.",
  "Aucun proxy configuré sur ce PC : connexion directe.": "No proxy set on this PC: direct connection.",

  // Vitesse et moteur
  "Trois modes de vitesse, à basculer d'un clic en bas à droite de la fenêtre. Valeurs en Ko/s, 0 = illimitée.":
    "Three speed modes, switched with one click at the bottom right of the window. Values in KB/s, 0 = unlimited.",
  "Bas": "Low", "Moyen": "Medium", "Haut": "High", "Vitesse maximale": "Maximum speed", "Mode actif": "Active mode",
  "Bas — garder la connexion pour le reste": "Low — keep the connection for everything else", "Haut — pleine vitesse": "High — full speed",
  "Moteur de téléchargement": "Download engine", "Automatique : moteur intégré, puis": "Automatic: built-in engine, then",
  "après 3 coupures (recommandé)": "after 3 drops (recommended)", "Moteur intégré uniquement": "Built-in engine only",
  "curl uniquement (le plus robuste sur connexion instable)": "curl only (the most robust on an unstable connection)",
  "Connexions par fichier": "Connections per file", "Nombre de connexions simultanées pour un même fichier": "Number of simultaneous connections for one file",
  "1 (une seule)": "1 (just one)", "8 (recommandé)": "8 (recommended)",
  "Le fichier est découpé en morceaux téléchargés en même temps, puis recollé. Plus rapide, surtout quand le serveur limite la vitesse de chaque connexion. Utilisé pour les fichiers de plus de 4 Mo sur les serveurs qui l'acceptent ; le moteur « curl uniquement » reste à une connexion.":
    "The file is split into pieces downloaded at the same time, then joined. Faster, especially when the server limits the speed of each connection. Used for files over 4 MB on servers that allow it; the \"curl only\" engine stays at one connection.",
  "✔ curl est disponible sur ce PC (fourni avec Windows) : rien à installer.": "✔ curl is available on this PC (included with Windows): nothing to install.",
  "curl est introuvable sur ce PC : le mode automatique utilisera seulement le moteur intégré.": "curl was not found on this PC: automatic mode will only use the built-in engine.",
  "illimitée": "unlimited",

  // BitTorrent
  "Activer DHT pour trouver plus de pairs": "Enable DHT to find more peers", "Activer PeX (échange de pairs)": "Enable PeX (peer exchange)",
  "Ouvrir le port automatiquement (UPnP / NAT-PMP)": "Open the port automatically (UPnP / NAT-PMP)",
  "Continuer à partager après la fin du téléchargement": "Keep sharing after the download finishes", "Chiffrement": "Encryption",
  "Préférer le chiffrement": "Prefer encryption", "Exiger le chiffrement": "Require encryption", "Désactiver": "Disable",
  "Port des connexions entrantes (0 = choisi par Windows)": "Port for incoming connections (0 = chosen by Windows)",
  "Ces réglages sont appliqués au prochain démarrage de l'application. Certains réseaux d'entreprise ou de FAI bloquent BitTorrent : dans ce cas aucun pair n'est trouvé.":
    "These settings apply the next time the application starts. Some company or ISP networks block BitTorrent: then no peer is found.",

  // Débrideur
  "Débrideur : télécharger les torrents quand ta connexion les bloque": "Debrid service: download torrents when your connection blocks them",
  "Un service en ligne télécharge le torrent sur ses serveurs, puis Turbo-Downloader récupère les fichiers en lien direct sécurisé, qui passe par ton proxy. Il faut un compte chez le service et sa clé API. Une fois réglé, tous les nouveaux torrents passent par lui.":
    "An online service downloads the torrent on its servers, then Turbo-Downloader fetches the files through a secure direct link that goes through your proxy. You need an account with the service and its API key. Once set up, you can choose it for each new torrent.",
  "Service": "Service", "Aucun (BitTorrent normal)": "None (normal BitTorrent)", "TorBox — offre gratuite limitée": "TorBox — limited free plan",
  "Real-Debrid — payant": "Real-Debrid — paid", "AllDebrid — payant": "AllDebrid — paid", "Clé API": "API key",
  "Colle ici la clé API du service": "Paste the service's API key here", "une fois connecté.": "once signed in.",
  "Ta clé API se trouve sur": "Your API key is on",

  // Antivirus et automatisation
  "Analyser chaque fichier avec un antivirus quand il est terminé": "Scan each file with an antivirus when it is finished",
  "Antivirus (vide = Microsoft Defender)": "Antivirus (empty = Microsoft Defender)", "Arguments (%path% = chemin du fichier)": "Arguments (%path% = file path)",
  "Lancer un programme à la fin de chaque téléchargement": "Run a program at the end of each download", "Programme": "Program",
  "Analyse antivirus…": "Antivirus scan…", "antivirus : aucune menace": "antivirus: no threat", "analyse antivirus impossible": "antivirus scan failed",
  "⚠ Menace détectée par Microsoft Defender": "⚠ Threat detected by Microsoft Defender",

  // Programmation et données
  "Programmation": "Schedule", "Télécharger seulement dans cette plage horaire (forfait nuit, heures creuses)": "Download only during these hours (night plan, off-peak hours)",
  "De": "From", "à": "to", "En dehors de la plage, les téléchargements attendent et reprennent seuls à l'heure du début.":
    "Outside these hours, downloads wait and resume by themselves at the start time.",
  "Plafond de données": "Data cap", "Arrêter quand la quantité du jour est atteinte": "Stop when today's amount is reached",
  "Plafond par jour (Mo)": "Daily cap (MB)", "Quand toute la file est terminée (une seule fois)": "When the whole queue is finished (once)",
  "Ne rien faire": "Do nothing", "Mettre le PC en veille": "Put the PC to sleep", "Éteindre le PC": "Shut down the PC",
  "Tu as 60 secondes pour annuler. Le choix revient ensuite à « Ne rien faire ».": "You have 60 seconds to cancel. The choice then goes back to \"Do nothing\".",

  // Mises à jour
  "Rechercher les mises à jour automatiquement (application et outils vidéo)": "Check for updates automatically (application and video tools)",
  "Rechercher une mise à jour": "Check for an update", "Outils vidéo (yt-dlp)": "Video tools (yt-dlp)",
  "Les sites vidéo changent souvent : une version de yt-dlp vieille de quelques semaines peut cesser de marcher. Elle est vérifiée chaque semaine.":
    "Video sites change often: a yt-dlp version a few weeks old can stop working. It is checked every week.",
  "Mettre à jour yt-dlp": "Update yt-dlp", "Recherche…": "Checking…", "✔ Tu as la dernière version.": "✔ You have the latest version.",
  "Vérification…": "Checking…", "Téléchargement de la mise à jour…": "Downloading the update…", "Installation de la nouvelle version…": "Installing the new version…",

  // Notifications, navigateurs, apparence
  "Me signaler les téléchargements terminés": "Tell me when downloads finish", "Me signaler les téléchargements échoués": "Tell me when downloads fail",
  "Jouer un son à la fin d'un téléchargement": "Play a sound when a download finishes",
  "Empêcher la mise en veille du PC pendant un téléchargement": "Keep the PC awake during a download",
  "Capturer les téléchargements de Chrome, Edge et Firefox": "Capture downloads from Chrome, Edge and Firefox",
  "Me demander confirmation avant d'ajouter": "Ask me before adding", "Ne pas capturer les fichiers plus petits que (Mo, 0 = tous)": "Do not capture files smaller than (MB, 0 = all)",
  "Extensions ignorées (séparées par des virgules)": "Ignored extensions (comma separated)", "Installer l'extension (une seule fois)": "Install the extension (only once)",
  "Chrome et Edge interdisent aux programmes d'installer une extension seuls (protection anti-logiciels espions) : ce bouton prépare tout, il te reste 3 clics.":
    "Chrome and Edge do not let programs install an extension by themselves (anti-spyware protection): this button prepares everything, you only have 3 clicks left.",
  "Installer dans Chrome": "Install in Chrome", "Installer dans Edge": "Install in Edge",
  "Dans la page des extensions qui s'ouvre, active le": "On the extensions page that opens, turn on", "Mode développeur": "Developer mode",
  "(en haut à droite).": "(top right).", "Charger l'extension non empaquetée": "Load unpacked", "Dans la fenêtre de choix, fais": "In the folder window, press",
  "puis": "then", "Entrée": "Enter", ": le chemin du dossier est déjà copié.": ": the folder path is already copied.",
  ": installe l'extension depuis addons.mozilla.org.":
    ": install the extension from addons.mozilla.org.",
  "Ouvrir le dossier des extensions": "Open the extensions folder", "Couleurs": "Colors", "Violet et corail": "Purple and coral",
  "Nuit et émeraude": "Night and emerald", "Ocre et terre": "Ochre and earth", "Graphite et jaune": "Graphite and yellow", "Mode": "Mode",
  "Comme Windows": "Same as Windows", "Clair": "Light", "Sombre": "Dark", "Réinitialiser les réglages": "Reset settings", "Enregistrer": "Save",
  "Réinitialiser les réglages ?": "Reset settings?",
  "Tous les réglages reviennent aux valeurs d'origine (la liste des téléchargements est conservée).": "All settings go back to their original values (the download list is kept).",
  "Valeurs d'origine chargées : clique sur Enregistrer pour les garder": "Original values loaded: click Save to keep them",
  "Préférences enregistrées": "Settings saved", "Tout est en pause": "Everything is paused", "Reprise de tous les téléchargements": "Resuming all downloads",
  "Téléchargements terminés retirés de la liste": "Finished downloads removed from the list",
  "⇩ Dépose ici un fichier .torrent ou une liste de liens": "⇩ Drop a .torrent file or a list of links here",

  // Messages du moteur
  "Connexion…": "Connecting…", "Téléchargement…": "Downloading…", "Téléchargement": "Downloading", "Préparation…": "Preparing…",
  "Téléchargement via curl (connexion instable)…": "Downloading with curl (unstable connection)…",
  "Vérification du fichier…": "Verifying the file…", "Taille vérifiée": "Size verified", "Taille et MD5 vérifiés": "Size and MD5 verified",
  "Taille incorrecte après téléchargement": "Wrong size after download",
  "Fichier corrompu (MD5 différent de la source) : il sera retéléchargé si tu le relances": "Corrupted file (MD5 differs from the source): it will be downloaded again if you restart it",
  "Échec du téléchargement": "Download failed", "Lien invalide : clic droit > Changer le lien": "Invalid link: right-click > Change link",
  "Lien actualisé : reprise là où le téléchargement s'était arrêté": "Link refreshed: resuming where the download stopped",
  "Recherche des pairs et des informations…": "Looking for peers and information…", "Recherche de pairs…": "Looking for peers…",
  "Torrent terminé (morceaux vérifiés)": "Torrent finished (pieces verified)", "partage en cours": "sharing",
  "Torrent (recherche du nom…)": "Torrent (looking up the name…)",
  "Assemblage de l'image et du son…": "Joining picture and sound…", "Conversion audio…": "Converting audio…", "Ajout des sous-titres…": "Adding subtitles…",
  "Outils vidéo non installés : bouton ▶ Vidéo > Installer": "Video tools not installed: ▶ Video button > Install",
  "outils vidéo non installés": "video tools not installed", "réponse illisible de yt-dlp": "unreadable answer from yt-dlp",
  "connexion trop instable, réessaie plus tard (la partie reçue est gardée)": "connection too unstable, try again later (the part received is kept)",
  "Envoi au débrideur…": "Sending to the debrid service…", "Confié au débrideur": "Sent to the debrid service",
  "Débrideur : aucun fichier renvoyé par le service": "Debrid service: no file returned",
  "Débrideur non configuré : menu ⚡ Débrideur": "Debrid service not set up: ⚡ Debrid service menu",
  "aucun débrideur choisi": "no debrid service chosen", "fichier .torrent illisible": "unreadable .torrent file", "fichier .torrent invalide": "invalid .torrent file",
  "clé API refusée : vérifie-la dans Préférences > Débrideur": "API key refused: check it in Settings > Debrid service",
  "Aucun lien ni torrent trouvé dans ce fichier": "No link or torrent found in this file",
  "Dossier des extensions introuvable : réinstalle l'application": "Extensions folder not found: reinstall the application",
  "Navigateur introuvable sur ce PC": "Browser not found on this PC",
  "Chemin du dossier copié : active le Mode développeur, « Charger l'extension non empaquetée », puis Ctrl+V et Entrée":
    "Folder path copied: turn on Developer mode, \"Load unpacked\", then Ctrl+V and Enter",
  "Connexion revenue : nouvel essai": "Connection is back: trying again", "lien invalide": "invalid link",
  // 2.3 : hébergeurs, presse-papiers, téléphone, abonnements, sauvegarde
  "Lien copié :": "Link copied:", "Ignorer": "Ignore", "Langue audio": "Audio language", "Langue d'origine": "Original language",
  "🔔 Suivre": "🔔 Follow", "🔔 Suivre cette chaîne": "🔔 Follow this channel", "🔔 Suivre cette playlist": "🔔 Follow this playlist",
  "Abonnements vidéo": "Video subscriptions", "Téléphone": "Phone",
  "Proposer de télécharger les liens que je copie (fichiers, vidéos, Google Drive, Mediafire, magnet…)": "Offer to download the links I copy (files, videos, Google Drive, Mediafire, magnet…)",
  "Sauvegarde des réglages": "Settings backup",
  "Pour changer de PC ou réinstaller Windows : réglages et abonnements dans un fichier.": "To change PC or reinstall Windows: settings and subscriptions in one file.",
  "Inclure le mot de passe du proxy et les clés API (le fichier n'est pas chiffré)": "Include the proxy password and API keys (the file is not encrypted)",
  "Exporter les réglages…": "Export settings…", "Importer une sauvegarde…": "Import a backup…",
  "Pour suivre une chaîne ou une playlist : ouvre-la dans ▶ Vidéo, choisis la qualité, puis clique sur « 🔔 Suivre ». Les nouvelles vidéos sont ajoutées toutes seules, et la programmation horaire s'applique.":
    "To follow a channel or a playlist: open it in ▶ Video, choose the quality, then click \"🔔 Follow\". New videos are added automatically, and the schedule applies.",
  "Vérifier les nouvelles vidéos": "Check for new videos", "toutes les heures": "every hour", "toutes les 3 heures": "every 3 hours",
  "toutes les 6 heures": "every 6 hours", "toutes les 12 heures": "every 12 hours", "une fois par jour": "once a day",
  "Vérifier maintenant": "Check now", "Aucun abonnement pour l'instant.": "No subscriptions yet.", "Ne plus suivre": "Unfollow",
  "Aucune nouvelle vidéo": "No new videos",
  "Recevoir des liens depuis mon téléphone (même Wi-Fi que le PC)": "Receive links from my phone (same Wi-Fi as the PC)",
  "Sur le téléphone, ouvre cette adresse dans le navigateur :": "On the phone, open this address in the browser:",
  "Puis tape ce code :": "Then type this code:", "Changer le code": "Change the code", "Aucun réseau Wi-Fi trouvé": "No Wi-Fi network found",
  "Le téléphone et le PC doivent être sur le même Wi-Fi. La première fois, Windows peut demander d'autoriser Turbo-Downloader sur le réseau : clique sur « Autoriser ». Seuls les appareils de ton réseau local, avec le code, peuvent envoyer des liens ; 5 codes faux bloquent l'appareil 10 minutes.":
    "The phone and the PC must be on the same Wi-Fi. The first time, Windows may ask to allow Turbo-Downloader on the network: click \"Allow\". Only devices on your local network, with the code, can send links; 5 wrong codes block the device for 10 minutes.",
  "Nouveau code : l'ancien ne marche plus": "New code: the old one no longer works", "Sauvegarde importée": "Backup imported",
  "Déjà téléchargé": "Already downloaded", "Recherche du lien direct…": "Looking for the direct link…",
  "Google Drive : identifiant du fichier introuvable dans le lien": "Google Drive: file ID not found in the link",
  "Mediafire : fichier supprimé ou lien incorrect": "Mediafire: file deleted or wrong link",
  "Réessayer": "Try again", "Télécharger depuis le site": "Download from the website",
  "Google Drive": "Google Drive", "Dropbox": "Dropbox", "OneDrive": "OneDrive", "Mediafire": "Mediafire",
};

// Textes avec une partie variable : [motif, remplacement]
const MOTIFS = [
  [/^(\d+) actifs?$/, (m, n) => n + " active"],
  [/^Terminé : (.+)$/s, "Done: $1"],
  [/^Supprimé : (.+)$/s, "Deleted: $1"],
  [/^Ajouté : (.+)$/s, "Added: $1"],
  [/^Ajouté depuis le navigateur : (.+)$/s, "Added from the browser: $1"],
  [/^Aujourd'hui : (.+?)( téléchargés)?$/, (m, q, t) => "Today: " + q + (t ? " downloaded" : "")],
  [/^Version installée : (.+)$/, "Installed version: $1"],
  [/^Version ([\d.]+)$/, "Version $1"],
  [/^Version ([\d.]+) disponible : voir le bandeau en haut de la liste\.$/, "Version $1 available: see the banner above the list."],
  [/^Turbo-Downloader ([\d.]+) est disponible\.$/, "Turbo-Downloader $1 is available."],
  [/^Version ([\d.]+) disponible\.$/, "Version $1 available."],
  [/^Installer la version ([\d.]+)$/, "Install version $1"],
  [/^Mise à jour : (.+)$/s, (m, x) => "Update: " + tr(x)],
  [/^Téléchargement de la mise à jour : (.+)$/, "Downloading the update: $1"],
  [/^Proxy : (.+)$/, "Proxy: $1"],
  [/^Mode de vitesse : (.+)$/, (m, x) => "Speed mode: " + ({ BAS: "LOW", MOYEN: "MEDIUM", HAUT: "HIGH" }[x] || x)],
  [/^Vitesse : (.+?)\/s maximum — cliquer pour changer$/, "Speed: $1/s maximum — click to change"],
  [/^Vitesse : illimitée — cliquer pour changer$/, "Speed: unlimited — click to change"],
  [/^(\d+) téléchargement\(s\) en même temps$/, "$1 download(s) at the same time"],
  [/^(\d+) téléchargement\(s\) ajouté\(s\)$/, "$1 download(s) added"],
  [/^(\d+) fichier\(s\) trouvé\(s\) : coche ceux à télécharger\.$/, "$1 file(s) found: tick the ones to download."],
  [/^(\d+) vidéo\(s\) cochée\(s\) sur (\d+)$/, "$1 of $2 video(s) selected"],
  [/^(\d+) vidéo\(s\) ajoutée\(s\)$/, "$1 video(s) added"],
  [/^(\d+) vidéo\(s\)$/, "$1 video(s)"],
  [/^(\d+) torrent\(s\) ajouté\(s\)$/, "$1 torrent(s) added"],
  [/^(\d+) fichier\(s\) enregistré\(s\)$/, "$1 file(s) saved"],
  [/^« (.+) » sera retiré de la liste et ses fichiers effacés du disque\. C'est définitif\.$/s, "\"$1\" will be removed from the list and its files deleted from the disk. This cannot be undone."],
  [/^Lien actualisé pour « (.+) » : le téléchargement reprend où il en était$/s, "Link refreshed for \"$1\": the download resumes where it was"],
  [/^(.+) \((\d+) s\)$/, (m, e, s) => tr(e) + " (" + s + " s)"],
  [/^Lecture de la playlist : page (\d+)…$/, "Reading the playlist: page $1…"],
  [/^Téléchargement — (\d+) connexion\(s\) active\(s\)$/, "Downloading — $1 active connection(s)"],
  [/^Téléchargement depuis (\d+) pair\(s\)$/, "Downloading from $1 peer(s)"],
  [/^Connexion coupée \(tentative (\d+)\), reprise dans 5 s…$/, "Connection dropped (attempt $1), resuming in 5 s…"],
  [/^(.+) — reprise dans 5 s \(tentative (\d+)\)$/s, "$1 — resuming in 5 s (attempt $2)"],
  [/^Le serveur refuse \(code (\d+)\) : lien expiré \? Clic droit > Changer le lien\. Nouvel essai dans 10 s$/, "The server refuses (code $1): link expired? Right-click > Change link. Retrying in 10 s"],
  [/^Lien expiré \(code (\d+)\) : clic droit > Changer le lien\. La partie reçue est gardée\.$/, "Link expired (code $1): right-click > Change link. The part received is kept."],
  [/^le serveur refuse \(code (\d+)\) : lien expiré \?$/, "the server refuses (code $1): link expired?"],
  [/^page inaccessible : (.+) \(lien expiré ou proxy injoignable \?\)$/s, "page unreachable: $1 (link expired or proxy unreachable?)"],
  [/^Connexion impossible : (.+) — nouvel essai dans 10 s$/s, "Cannot connect: $1 — retrying in 10 s"],
  [/^Connexion revenue : (\d+) téléchargement\(s\) relancé\(s\)$/, "Connection is back: $1 download(s) restarted"],
  [/^Programmé : reprise à (.+)$/, "Scheduled: resuming at $1"],
  [/^⏸ (.+)$/s, (m, x) => "⏸ " + tr(x)],
  [/^Dernière vérification : (.+)$/, "Last check: $1"],
  [/^(\d+) nouvelle\(s\) vidéo\(s\) ajoutée\(s\)$/, "$1 new video(s) added"],
  [/^(.+) : (\d+) nouvelle\(s\) vidéo\(s\) ajoutée\(s\)$/s, "$1: $2 new video(s) added"],
  [/^Abonné à « (.+) » : les prochaines vidéos seront téléchargées toutes seules$/s, "Following \"$1\": next videos will be downloaded automatically"],
  [/^Abonnement retiré : (.+)$/s, "Unfollowed: $1"],
  [/^« (.+) » a déjà été téléchargé le (.+)\. Le télécharger à nouveau \?$/s, "\"$1\" was already downloaded on $2. Download it again?"],
  [/^(\d+) fichier\(s\) déjà téléchargé\(s\) : (.+)\. Les télécharger à nouveau \?$/s, "$1 file(s) already downloaded: $2. Download them again?"],
  [/^Attention : « (.+) » avait déjà été téléchargé$/s, "Warning: \"$1\" had already been downloaded"],
  [/^Reçu du téléphone : (\d+) lien\(s\)$/, "Received from phone: $1 link(s)"],
  [/^Réglages enregistrés dans (.+)$/s, "Settings saved to $1"],
  [/^Import impossible : (.+)$/s, (m, x) => "Import failed: " + tr(x)],
  [/^Envoi depuis le téléphone impossible : port (\d+) déjà utilisé$/, "Phone sending unavailable: port $1 already in use"],
  [/^(.+) — nouvel essai dans 10 s$/s, (m, x) => tr(x) + " — retrying in 10 s"],
  [/^Mediafire : (.+)$/s, "Mediafire: $1"],
  [/^connexion trop instable, réessaie plus tard \(la partie reçue est gardée\) : (.*)$/s, "connection too unstable, try again later (the part received is kept): $1"],
  [/^Plafond du jour atteint \((\d+) Mo\) : reprise demain$/, "Daily cap reached ($1 MB): resuming tomorrow"],
  [/^Débrideur : (.+) \((\d+) %\) — le service télécharge pour toi$/, "Debrid service: $1 ($2 %) — the service is downloading for you"],
  [/^Débridé : (\d+) fichier\(s\) ajouté\(s\) en téléchargement direct$/, "Debrided: $1 file(s) added as direct downloads"],
  [/^(.+) : (\d+) fichier\(s\) en téléchargement direct$/s, "$1: $2 file(s) as direct downloads"],
  [/^le service ne peut pas récupérer ce torrent \((.+)\)$/, "the service cannot fetch this torrent ($1)"],
  [/^le service répond (\d+) : (.*)$/s, "the service answers $1: $2"],
  [/^envoi refusé : (.+)$/s, "sending refused: $1"],
  [/^Menace détectée dans (.+) : Defender l'a traitée$/s, "Threat detected in $1: Defender handled it"],
  [/^Proxy détecté \(variable (.+)\)\.$/, "Proxy detected (variable $1)."],
  [/^Échec : (.+?)( — clique à nouveau pour reprendre\.)?$/s, (m, x, r) => "Failed: " + tr(x) + (r ? " — click again to resume." : "")],
  // Préfixes suivis d'un détail (souvent un message d'erreur déjà en anglais)
  [/^(Analyse impossible|Mise à jour|Installation des outils|Enregistrement impossible|Recherche impossible|Écriture impossible \(disque plein \?\)|Écriture impossible|Lecture impossible|Renommage impossible|Lancement impossible|Lancement de yt-dlp impossible|Dossier inaccessible|Ajout du torrent impossible|Programme de fin de téléchargement introuvable|Écriture dans le registre impossible|Débrideur|Vidéo) : (.*)$/s,
    (m, p, x) => ({
      "Analyse impossible": "Analysis failed", "Mise à jour": "Update", "Installation des outils": "Tool installation",
      "Enregistrement impossible": "Cannot save", "Recherche impossible": "Check failed", "Écriture impossible (disque plein ?)": "Cannot write (disk full?)",
      "Écriture impossible": "Cannot write", "Lecture impossible": "Cannot read", "Renommage impossible": "Cannot rename",
      "Lancement impossible": "Cannot start", "Lancement de yt-dlp impossible": "Cannot start yt-dlp", "Dossier inaccessible": "Folder not accessible",
      "Ajout du torrent impossible": "Cannot add the torrent", "Programme de fin de téléchargement introuvable": "End-of-download program not found",
      "Écriture dans le registre impossible": "Cannot write to the registry", "Débrideur": "Debrid service", "Vidéo": "Video",
    }[p]) + ": " + tr(x)],
];

const cache = new Map();

// tr : traduction d'un texte (le texte d'origine s'il n'est pas connu)
function tr(texte) {
  if (LANGUE !== "en") return texte;
  const cle = texte.replace(/\s+/g, " ").trim();
  if (!cle || !/[A-Za-zÀ-ÿ]/.test(cle)) return texte;
  if (cache.has(cle)) return cache.get(cle);
  let r = EN[cle];
  if (r === undefined) {
    for (const [motif, remplacement] of MOTIFS) {
      if (motif.test(cle)) { r = cle.replace(motif, remplacement); break; }
    }
  }
  // Messages composés « A · B · C » : chaque morceau séparément
  if (r === undefined && cle.includes(" · ")) {
    const morceaux = cle.split(" · ");
    const traduits = morceaux.map((m) => tr(m));
    if (traduits.some((t, i) => t !== morceaux[i])) r = traduits.join(" · ");
  }
  if (r === undefined) r = cle;
  if (cache.size > 3000) cache.clear();
  cache.set(cle, r);
  return r;
}

const ATTRIBUTS = ["title", "placeholder", "aria-label"];

function traduireAttributs(el) {
  for (const a of ATTRIBUTS) {
    const v = el.getAttribute(a);
    if (v) { const t = tr(v); if (t !== v) el.setAttribute(a, t); }
  }
}

function traduireNoeud(n) {
  if (n.nodeType === Node.TEXT_NODE) {
    const p = n.parentNode;
    if (!p || p.nodeName === "SCRIPT" || p.nodeName === "STYLE" || p.nodeName === "TEXTAREA") return;
    const cle = n.data.replace(/\s+/g, " ").trim();
    if (!cle) return; // espaces seuls
    const t = tr(cle);
    if (t === cle) return; // rien de connu à traduire
    // On garde les espaces autour (« Clique sur <b>…</b> pour… »)
    const nouveau = (/^\s/.test(n.data) ? " " : "") + t + (/\s$/.test(n.data) ? " " : "");
    if (nouveau !== n.data) n.data = nouveau;
    return;
  }
  if (n.nodeType !== Node.ELEMENT_NODE) return;
  traduireAttributs(n);
  for (const c of n.childNodes) traduireNoeud(c);
}

// definirLangue : appelée au démarrage (app.js) avec la langue choisie par le moteur
function definirLangue(l) {
  LANGUE = l === "en" ? "en" : "fr";
  document.documentElement.lang = LANGUE;
  if (LANGUE !== "en") return;
  traduireNoeud(document.body);
  new MutationObserver((changements) => {
    for (const c of changements) {
      if (c.type === "characterData") traduireNoeud(c.target);
      else if (c.type === "attributes") traduireAttributs(c.target);
      else c.addedNodes.forEach(traduireNoeud);
    }
  }).observe(document.body, { subtree: true, childList: true, characterData: true, attributes: true, attributeFilter: ATTRIBUTS });
}
