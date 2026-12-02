// Interface du Turbo-Downloader : liste, filtres, fenêtres, préférences, notifications.
// Le moteur Go est appelé via window.go.main.App (fourni par Wails).
"use strict";

const $ = (s) => document.querySelector(s);
const $$ = (s) => [...document.querySelectorAll(s)];
const App = () => window.go.main.App;

let donnees = [];      // dernière liste reçue du moteur
let filtre = "tous";
let choisi = null;      // id du téléchargement sous le menu clic droit
let capture = null;     // en-têtes transmis par le navigateur (fenêtre « Ajouter »)
let reglages = null;

// ---------- Formatage ----------
function taille(o) {
  if (o == null || o < 0) return "—";
  const u = LANGUE === "en" ? ["B", "KB", "MB", "GB", "TB"] : ["o", "Ko", "Mo", "Go", "To"];
  let i = 0;
  while (o >= 1024 && i < u.length - 1) { o /= 1024; i++; }
  return (i === 0 ? o : o.toFixed(o < 10 ? 2 : 1)) + " " + u[i];
}
function duree(s) {
  if (!isFinite(s) || s <= 0) return "—";
  if (s < 60) return Math.ceil(s) + " s";
  if (s < 3600) return Math.floor(s / 60) + " min " + String(Math.floor(s % 60)).padStart(2, "0");
  return Math.floor(s / 3600) + " h " + String(Math.floor((s % 3600) / 60)).padStart(2, "0");
}
function date(ms) {
  const d = new Date(ms), auj = new Date(), loc = LANGUE === "en" ? "en-GB" : "fr-FR";
  if (d.toDateString() === auj.toDateString()) return d.toLocaleTimeString(loc, { hour: "2-digit", minute: "2-digit" });
  return d.toLocaleDateString(loc, { day: "numeric", month: "short" });
}
const libelleEtat = { attente: "En attente", encours: "En cours", pause: "En pause", verification: "Vérification", termine: "Terminé", erreur: "Erreur" };

// ---------- Notifications animées ----------
function toast(msg, genre = "info") {
  const t = document.createElement("div");
  t.className = "toast " + genre;
  t.textContent = msg;
  $("#toasts").appendChild(t);
  setTimeout(() => { t.classList.add("sortie"); setTimeout(() => t.remove(), 320); }, genre === "erreur" ? 6000 : 3500);
}

// ---------- Liste ----------
function correspond(d) {
  const q = $("#recherche").value.trim().toLowerCase();
  if (q && !(d.nom.toLowerCase().includes(q) || d.url.toLowerCase().includes(q))) return false;
  switch (filtre) {
    case "encours": return d.etat === "encours" || d.etat === "attente" || d.etat === "verification";
    case "torrent": return d.type === "torrent";
    case "video": return d.type === "video";
    case "tous": return true;
    default: return d.etat === filtre;
  }
}

function creerRang(d) {
  const r = document.createElement("div");
  r.className = "rang";
  r.dataset.id = d.id;
  r.innerHTML = `
    <div class="type"></div>
    <div class="nom"><div class="titre"></div><div class="msg"></div></div>
    <div class="chiffre c-taille"></div>
    <div><div class="barre"><i></i></div><div class="pourcent"></div></div>
    <div class="chiffre c-vitesse"></div>
    <div class="chiffre c-restant"></div>
    <div class="chiffre c-date"></div>
    <button class="action" title="Pause / reprendre"></button>`;
  r.querySelector(".action").addEventListener("click", (e) => {
    e.stopPropagation();
    const x = donnees.find((y) => y.id === r.dataset.id);
    if (!x) return;
    if (x.etat === "encours" || x.etat === "attente") App().Pause(x.id);
    else if (x.etat === "pause" || x.etat === "erreur") App().Reprendre(x.id);
    else if (x.etat === "termine") App().OuvrirDossier(x.id);
  });
  r.addEventListener("dblclick", () => {
    const x = donnees.find((y) => y.id === r.dataset.id);
    if (x && x.etat === "termine") App().OuvrirFichier(x.id);
  });
  r.addEventListener("contextmenu", (e) => { e.preventDefault(); ouvrirMenu(r.dataset.id, e.clientX, e.clientY); });
  return r;
}

function majRang(r, d) {
  r.className = "rang " + d.etat + (choisi === d.id && !$("#menu").hidden ? " choisi" : "");
  const type = r.querySelector(".type");
  type.textContent = d.type === "torrent" ? "BT" : d.type === "video" ? "▶" : (d.nom.split(".").pop() || "").slice(0, 3).toUpperCase() || "↓";
  type.classList.toggle("t", d.type === "torrent");
  type.classList.toggle("v", d.type === "video");
  r.querySelector(".titre").textContent = d.nom;
  r.querySelector(".titre").title = d.url.startsWith("magnet:") || d.type === "http" ? d.url : d.nom;
  const msg = d.etat === "termine" && d.sha256 ? d.message + " · SHA256 " + d.sha256.slice(0, 16) + "…" : d.message || libelleEtat[d.etat];
  r.querySelector(".msg").textContent = msg;
  r.querySelector(".msg").title = d.sha256 ? "SHA256 : " + d.sha256 : msg;
  r.querySelector(".c-taille").textContent = taille(d.taille);
  const pct = d.taille > 0 ? Math.min(100, (d.recu / d.taille) * 100) : (d.etat === "termine" ? 100 : 0);
  r.querySelector(".barre i").style.width = pct + "%";
  r.querySelector(".pourcent").textContent = d.taille > 0 ? pct.toFixed(1) + " %  ·  " + taille(d.recu) : libelleEtat[d.etat];
  const actif = d.etat === "encours";
  r.querySelector(".c-vitesse").textContent = actif && d.vitesse > 0 ? taille(d.vitesse) + "/s" : "—";
  // Restant : quantité (Ko, Mo, Go) puis temps estimé à la vitesse actuelle
  const reste = d.taille > 0 ? d.taille - d.recu : -1;
  r.querySelector(".c-restant").textContent = actif && reste > 0 ? taille(reste) + (d.vitesse > 0 ? " · " + duree(reste / d.vitesse) : "") : "—";
  r.querySelector(".c-date").textContent = date(d.ajoute);
  const b = r.querySelector(".action");
  b.textContent = d.etat === "termine" ? "📂" : (actif || d.etat === "attente" ? "❚❚" : "▶");
  b.title = d.etat === "termine" ? "Ouvrir le dossier" : (actif || d.etat === "attente" ? "Mettre en pause" : "Reprendre");
}

function afficher() {
  const liste = $("#liste");
  const visibles = donnees.filter(correspond);
  const existants = new Map([...liste.children].map((r) => [r.dataset.id, r]));
  visibles.forEach((d, i) => {
    let r = existants.get(d.id);
    if (!r) r = creerRang(d);
    existants.delete(d.id);
    majRang(r, d);
    if (liste.children[i] !== r) liste.insertBefore(r, liste.children[i] || null);
  });
  existants.forEach((r) => r.remove());
  $("#vide").classList.toggle("visible", visibles.length === 0);
  liste.style.display = visibles.length ? "" : "none";

  // Compteurs et barre d'état
  const n = { tous: donnees.length, encours: 0, termine: 0, pause: 0, erreur: 0, torrent: 0, video: 0 };
  let vitesse = 0;
  donnees.forEach((d) => {
    if (d.etat === "encours" || d.etat === "attente" || d.etat === "verification") n.encours++;
    else if (n[d.etat] !== undefined) n[d.etat]++;
    if (d.type === "torrent") n.torrent++;
    if (d.type === "video") n.video++;
    if (d.etat === "encours") vitesse += d.vitesse;
  });
  $$("[data-n]").forEach((b) => (b.textContent = n[b.dataset.n]));
  $("#etatVitesse").textContent = "↓ " + taille(vitesse) + "/s";
  const actifs = donnees.filter((d) => d.etat === "encours").length;
  $("#etatActifs").textContent = actifs + (actifs > 1 ? " actifs" : " actif");
}

// ---------- Menu clic droit ----------
function ouvrirMenu(id, x, y) {
  choisi = id;
  const d = donnees.find((v) => v.id === id);
  const m = $("#menu");
  const fini = d.etat === "termine";
  m.querySelector('[data-a="ouvrir"]').disabled = !fini;
  m.querySelector('[data-a="pause"]').disabled = !(d.etat === "encours" || d.etat === "attente");
  m.querySelector('[data-a="reprendre"]').disabled = !(d.etat === "pause" || d.etat === "erreur");
  m.querySelector('[data-a="lien"]').disabled = d.type !== "http" || fini;
  m.querySelector('[data-a="debrider"]').hidden = d.type !== "torrent" || fini || d.debrider;
  m.querySelector('[data-a="copier"]').disabled = d.type === "torrent" && !d.url.startsWith("magnet:");
  m.hidden = false;
  m.style.left = Math.min(x, innerWidth - m.offsetWidth - 8) + "px";
  m.style.top = Math.min(y, innerHeight - m.offsetHeight - 8) + "px";
  afficher();
}
document.addEventListener("click", () => { if (!$("#menu").hidden) { $("#menu").hidden = true; afficher(); } });
document.addEventListener("keydown", (e) => { if (e.key === "Escape") $("#menu").hidden = true; });

$("#menu").addEventListener("click", async (e) => {
  const a = e.target.dataset.a;
  const d = donnees.find((v) => v.id === choisi);
  if (!a || !d) return;
  switch (a) {
    case "ouvrir": App().OuvrirFichier(d.id); break;
    case "dossier": App().OuvrirDossier(d.id); break;
    case "pause": App().Pause(d.id); break;
    case "reprendre": App().Reprendre(d.id); break;
    case "copier": navigator.clipboard.writeText(d.url).then(() => toast("Lien copié", "succes")); break;
    case "lien": $("#liNouveau").value = ""; $("#dlgLien").showModal(); break;
    case "debrider":
      if (!(await App().DebrideurPret())) { toast("Configure d'abord un débrideur (menu ⚡ Débrideur)", "erreur"); break; }
      App().Debrider(d.id);
      toast("Torrent confié au débrideur", "succes");
      break;
    case "retirer": App().Supprimer(d.id, false); toast("Retiré de la liste"); break;
    case "effacer":
      if (await confirmer("Supprimer avec les fichiers ?", "« " + d.nom + " » sera retiré de la liste et ses fichiers effacés du disque. C'est définitif.")) {
        App().Supprimer(d.id, true);
        toast("Supprimé : " + d.nom);
      }
      break;
  }
});

$("#liValider").addEventListener("click", () => {
  const l = $("#liNouveau").value.trim();
  if (!/^https?:\/\//i.test(l)) return toast("Colle un lien qui commence par http:// ou https://", "erreur");
  App().ChangerLien(choisi, l);
  $("#dlgLien").close();
  toast("Lien remplacé : le téléchargement continue là où il s'était arrêté", "succes");
});

// ---------- Déjà téléchargé ----------
// Vrai si on peut continuer : aucun doublon, ou l'utilisateur confirme
async function accepterDoublons(liens) {
  const d = await App().DejaTelecharges(liens);
  if (!d || !d.length) return true;
  const texte = d.length === 1
    ? "« " + d[0].nom + " » a déjà été téléchargé le " + new Date(d[0].fini).toLocaleDateString(LANGUE === "en" ? "en-GB" : "fr-FR") + ". Le télécharger à nouveau ?"
    : d.length + " fichier(s) déjà téléchargé(s) : " + d.map((x) => x.nom).slice(0, 5).join(", ") + ". Les télécharger à nouveau ?";
  return confirmer("Déjà téléchargé", texte);
}

// ---------- Confirmation ----------
function confirmer(titre, texte) {
  return new Promise((ok) => {
    $("#coTitre").textContent = titre;
    $("#coTexte").textContent = texte;
    const dlg = $("#dlgConfirmer");
    const valider = () => { nettoyer(); dlg.close(); ok(true); };
    const fermer = () => { nettoyer(); ok(false); };
    const nettoyer = () => { $("#coValider").removeEventListener("click", valider); dlg.removeEventListener("close", fermer); };
    $("#coValider").addEventListener("click", valider);
    dlg.addEventListener("close", fermer);
    dlg.showModal();
  });
}

// ---------- Fenêtre « Ajouter » ----------
function ouvrirAjouter(liens = "", infos = null) {
  if (estVideo(liens)) return ouvrirVideo(liens.trim()); // lien YouTube : choix de qualité
  capture = infos;
  $("#ajLiens").value = liens;
  $("#ajDossier").value = reglages.dossier;
  $("#ajTrouves").hidden = true;
  $("#ajTrouvesListe").innerHTML = "";
  $("#ajInfo").textContent = infos ? "Envoyé par le navigateur" : "";
  $("#dlgAjouter").showModal();
  $("#ajLiens").focus();
}

$("#btnAjouter").addEventListener("click", () => ouvrirAjouter());
$("#ajParcourir").addEventListener("click", async () => {
  const d = await App().ChoisirDossier($("#ajDossier").value);
  if (d) $("#ajDossier").value = d;
});

$("#ajAnalyser").addEventListener("click", async () => {
  const premier = $("#ajLiens").value.split(/\s+/).find((l) => l);
  if (!premier) return toast("Colle d'abord un lien", "erreur");
  const b = $("#ajAnalyser");
  b.disabled = true;
  $("#ajInfo").textContent = "Analyse en cours…";
  try {
    const r = await App().AnalyserPage(premier);
    if (r.direct) {
      $("#ajInfo").textContent = "C'est déjà un fichier direct : il sera téléchargé tel quel.";
      return;
    }
    const zone = $("#ajTrouvesListe");
    zone.innerHTML = "";
    (r.liens || []).forEach((l) => {
      const lab = document.createElement("label");
      lab.className = "trouve";
      const c = document.createElement("input");
      c.type = "checkbox";
      c.value = l.url;
      const s = document.createElement("span");
      s.textContent = l.nom;
      s.title = l.url;
      lab.append(c, s);
      zone.appendChild(lab);
    });
    $("#ajTrouves").hidden = !(r.liens || []).length;
    $("#ajInfo").textContent = (r.liens || []).length ? r.liens.length + " fichier(s) trouvé(s) : coche ceux à télécharger." : "Aucun fichier trouvé sur cette page.";
  } catch (e) {
    $("#ajInfo").textContent = "";
    toast(String(e), "erreur");
  } finally {
    b.disabled = false;
  }
});
$("#ajTout").addEventListener("click", () => $$("#ajTrouvesListe input").forEach((c) => (c.checked = true)));
$("#ajRien").addEventListener("click", () => $$("#ajTrouvesListe input").forEach((c) => (c.checked = false)));

$("#ajValider").addEventListener("click", async () => {
  const coches = $$("#ajTrouvesListe input:checked").map((c) => c.value);
  // Si des fichiers ont été cochés après analyse, on télécharge ceux-là ; sinon les liens collés
  const liens = coches.length ? coches : $("#ajLiens").value.split(/\s+/).filter((l) => l);
  if (!liens.length) return toast("Aucun lien à télécharger", "erreur");
  if (!(await accepterDoublons(liens))) return;
  try {
    const c = capture || {};
    const n = await App().Ajouter(liens, $("#ajDossier").value.trim(), c.referrer || "", c.cookie || "", c.userAgent || "");
    $("#dlgAjouter").close();
    toast(n + " téléchargement(s) ajouté(s)", "succes");
  } catch (e) {
    toast(String(e), "erreur");
  }
});

// ---------- Fenêtre « Torrent » ----------
let fichierTorrent = "";
// Fenêtre « Torrent », éventuellement préremplie (fichier déposé, lien magnet reçu)
async function ouvrirTorrent(fichier = "", magnet = "") {
  fichierTorrent = fichier;
  $("#toMagnet").value = magnet;
  $("#toNom").textContent = fichier ? fichier.split("\\").pop() : "";
  $("#toDossier").value = reglages.dossier;
  $("#toMethode").hidden = !(await App().DebrideurPret());
  $('[name="toMeth"][value="bt"]').checked = true;
  if (!$("#dlgTorrent").open) $("#dlgTorrent").showModal();
}
$("#btnTorrent").addEventListener("click", () => ouvrirTorrent());
$("#toFichier").addEventListener("click", async () => {
  const f = await App().ChoisirTorrent();
  if (f) { fichierTorrent = f; $("#toNom").textContent = f.split("\\").pop(); }
});
$("#toParcourir").addEventListener("click", async () => {
  const d = await App().ChoisirDossier($("#toDossier").value);
  if (d) $("#toDossier").value = d;
});
$("#toValider").addEventListener("click", async () => {
  const dossier = $("#toDossier").value.trim();
  const magnets = $("#toMagnet").value.split(/\s+/).filter((l) => /^magnet:/i.test(l));
  if (!fichierTorrent && !magnets.length) return toast("Colle un lien magnet ou choisis un fichier .torrent", "erreur");
  const debrider = !$("#toMethode").hidden && $('[name="toMeth"]:checked').value === "debrideur";
  try {
    await App().AjouterTorrents(fichierTorrent, magnets, dossier, debrider);
    $("#dlgTorrent").close();
    toast(debrider ? "Torrent confié au débrideur" : "Torrent ajouté", "succes");
  } catch (e) {
    toast(String(e), "erreur");
  }
});

// ---------- Fenêtre « Vidéo YouTube » ----------
const estVideo = (t) => /^https?:\/\/((www|m|music)\.)?(youtube\.com\/(watch|shorts\/|playlist|live\/|embed\/|@|channel\/|c\/|user\/)|youtu\.be\/)\S*$/i.test((t || "").trim());
let infoVideo = null;
let etapeAnalyse = ""; // dernière étape annoncée par yt-dlp pendant l'analyse

function dureeVideo(s) {
  const h = Math.floor(s / 3600), m = Math.floor((s % 3600) / 60), x = String(s % 60).padStart(2, "0");
  return h ? `${h}:${String(m).padStart(2, "0")}:${x}` : `${m}:${x}`;
}

// Efface le résultat d'une analyse précédente
function viderAnalyse() {
  infoVideo = null;
  $("#viInfo").hidden = $("#viChoix").hidden = $("#viListeBloc").hidden = $("#viVoirListe").hidden = true;
  $("#viSuivre").hidden = $("#viLangueBloc").hidden = true;
  $("#viMini").removeAttribute("src");
  $("#viTitre").textContent = $("#viDetail").textContent = "";
  $("#viListe").innerHTML = "";
  $("#viValider").disabled = true;
}

async function ouvrirVideo(lien = "") {
  viderAnalyse();
  $("#viLien").value = lien;
  $("#viDossier").value = reglages.dossier;
  const o = await App().EtatOutils();
  const prets = o.ytdlp && o.ffmpeg;
  $("#viOutils").hidden = prets;
  $("#viCorps").classList.toggle("grise", !prets);
  if (!$("#dlgVideo").open) $("#dlgVideo").showModal();
  if (prets && lien) analyserVideo();
}

// Formats proposés selon le type choisi ; débit seulement pour le MP3
function majFormats() {
  const audio = $('[name="viMode"]:checked').value === "audio";
  const avant = $("#viFormat").value;
  $("#viFormat").innerHTML = audio
    ? '<option value="mp3">MP3 (lisible partout)</option><option value="m4a">M4A (qualité d\'origine, sans conversion)</option>'
    : '<option value="mp4">MP4 (lisible partout)</option><option value="mkv">MKV (meilleure qualité possible)</option>';
  if ([...$("#viFormat").options].some((o) => o.value === avant)) $("#viFormat").value = avant;
  $("#viQualiteBloc").hidden = $("#viSousBloc").hidden = audio;
  $("#viDebitBloc").hidden = !(audio && $("#viFormat").value === "mp3");
}

// Compteur des vidéos cochées (bouton Télécharger désactivé à zéro)
function majCompte() {
  const cases = $$("#viListe input");
  const n = cases.filter((c) => c.checked).length;
  $("#viCompte").textContent = `${n} vidéo(s) cochée(s) sur ${cases.length}`;
  $("#viValider").disabled = n === 0;
}

function afficherListe(entrees) {
  $("#viListe").innerHTML = "";
  entrees.forEach((e, i) => {
    const l = document.createElement("label");
    l.className = "elt-playlist";
    const c = document.createElement("input");
    c.type = "checkbox"; c.checked = true; c.dataset.i = i;
    c.addEventListener("change", majCompte);
    const t = document.createElement("span");
    t.textContent = `${String(i + 1).padStart(2, "0")}. ${e.titre || e.url}`;
    const d = document.createElement("small");
    d.textContent = e.duree ? dureeVideo(e.duree) : "";
    l.append(c, t, d);
    $("#viListe").appendChild(l);
  });
  majCompte();
}

async function analyserVideo(playlist = false) {
  const lien = playlist ? infoVideo.listeURL : $("#viLien").value.trim();
  if (!lien) return toast("Colle d'abord le lien de la vidéo", "erreur");
  viderAnalyse();
  const b = $("#viAnalyser");
  b.disabled = true; b.textContent = "Analyse…";
  // Indicateur d'activité : une grosse playlist peut demander une minute ou plus
  const debut = Date.now();
  etapeAnalyse = playlist ? "Lecture de la playlist…" : "Connexion à YouTube…";
  const majAttente = () => ($("#viEtape").textContent = `${etapeAnalyse} (${Math.round((Date.now() - debut) / 1000)} s)`);
  majAttente();
  $("#viAttente").hidden = false;
  const minuteur = setInterval(majAttente, 1000);
  try {
    infoVideo = await App().AnalyserVideo(lien, playlist);
    $("#viMini").src = infoVideo.miniature || "logo.png";
    $("#viTitre").textContent = infoVideo.titre || lien;
    $("#viDetail").textContent = infoVideo.playlist
      ? `Playlist · ${(infoVideo.entrees || []).length} vidéo(s)`
      : [infoVideo.chaine, infoVideo.duree ? dureeVideo(infoVideo.duree) : ""].filter(Boolean).join(" · ");
    $("#viVoirListe").hidden = !infoVideo.listeURL;
    // Abonnement possible pour une chaîne ou une playlist
    $("#viSuivre").hidden = !infoVideo.playlist;
    $("#viSuivre").textContent = infoVideo.estChaine ? "🔔 Suivre cette chaîne" : "🔔 Suivre cette playlist";
    // Langue audio : pistes trouvées (vidéo doublée) ; pour une liste, langues courantes
    const langues = infoVideo.langues && infoVideo.langues.length ? infoVideo.langues
      : infoVideo.playlist ? [{ code: "fr", nom: "Français" }, { code: "en", nom: "English" }] : [];
    $("#viLangue").textContent = "";
    [{ code: "", nom: "Langue d'origine" }, ...langues].forEach((l) => {
      const o = document.createElement("option");
      o.value = l.code;
      o.textContent = l.nom;
      $("#viLangue").appendChild(o);
    });
    $("#viLangueBloc").hidden = langues.length === 0;
    $("#viQualite").innerHTML = '<option value="0">La meilleure disponible</option>' +
      (infoVideo.hauteurs || []).map((h) => `<option value="${h}">${h >= 2160 ? "4K · " : h >= 1440 ? "2K · " : ""}${h}p</option>`).join("");
    majFormats();
    $("#viInfo").hidden = $("#viChoix").hidden = false;
    if (infoVideo.playlist) {
      $("#viListeBloc").hidden = false;
      afficherListe(infoVideo.entrees || []);
    } else {
      $("#viValider").disabled = false;
    }
  } catch (e) {
    toast("Analyse impossible : " + e, "erreur");
  } finally {
    clearInterval(minuteur);
    $("#viAttente").hidden = true;
    b.disabled = false; b.textContent = "Analyser";
  }
}

$("#btnVideo").addEventListener("click", () => ouvrirVideo());
$("#viAnalyser").addEventListener("click", () => analyserVideo());
$("#viLien").addEventListener("keydown", (e) => { if (e.key === "Enter") analyserVideo(); });
$("#viVoirListe").addEventListener("click", () => analyserVideo(true));
$("#viTout").addEventListener("click", () => { $$("#viListe input").forEach((c) => (c.checked = true)); majCompte(); });
$("#viRien").addEventListener("click", () => { $$("#viListe input").forEach((c) => (c.checked = false)); majCompte(); });
$$('[name="viMode"]').forEach((x) => x.addEventListener("change", majFormats));
$("#viFormat").addEventListener("change", majFormats);
$("#viParcourir").addEventListener("click", async () => {
  const d = await App().ChoisirDossier($("#viDossier").value);
  if (d) $("#viDossier").value = d;
});
$("#viInstaller").addEventListener("click", () => {
  $("#viInstaller").disabled = true;
  $("#viBarre").hidden = false;
  $("#viProgres").textContent = "Téléchargement des outils…";
  App().InstallerOutils();
});
// Choix de la fenêtre « Vidéo » : servent au téléchargement et aux abonnements
function choixVideo() {
  return {
    mode: $('[name="viMode"]:checked').value, hauteur: parseInt($("#viQualite").value, 10) || 0,
    format: $("#viFormat").value, debit: parseInt($("#viDebit").value, 10) || 0,
    sousTitres: $("#viSous").checked, dossier: $("#viDossier").value.trim(), langue: $("#viLangue").value || "",
  };
}

$("#viSuivre").addEventListener("click", async () => {
  if (!infoVideo || !infoVideo.playlist) return;
  const vues = (infoVideo.entrees || []).map((e) => e.url);
  await App().Suivre(infoVideo.url, infoVideo.titre || infoVideo.url, choixVideo(), vues);
  toast("Abonné à « " + (infoVideo.titre || infoVideo.url) + " » : les prochaines vidéos seront téléchargées toutes seules", "succes");
});

$("#viValider").addEventListener("click", async () => {
  if (!infoVideo) return;
  const commun = choixVideo();
  if (!infoVideo.playlist && !(await accepterDoublons([infoVideo.url]))) return;
  if (infoVideo.playlist) {
    // Seulement les vidéos cochées, chacune comme un téléchargement à part, dans un dossier au nom de la playlist
    const choisies = $$("#viListe input").filter((c) => c.checked).map((c) => infoVideo.entrees[c.dataset.i]);
    for (const e of choisies) {
      await App().AjouterVideo({ ...commun, url: e.url, titre: e.titre || e.url, sousDossier: infoVideo.titre });
    }
    toast(`${choisies.length} vidéo(s) ajoutée(s)`, "succes");
  } else {
    await App().AjouterVideo({ ...commun, url: infoVideo.url, titre: infoVideo.titre, sousDossier: "" });
    toast("Ajouté : " + infoVideo.titre, "succes");
  }
  $("#dlgVideo").close();
});

// ---------- Préférences ----------
function appliquerTheme(t, palette) {
  if (t === "clair" || t === "sombre") document.documentElement.dataset.theme = t;
  else delete document.documentElement.dataset.theme;
  document.documentElement.dataset.palette = palette || (reglages && reglages.palette) || "violet";
}

// Bouton de mode de vitesse (barre d'état) : Bas → Moyen → Haut
const nomsModes = { bas: "BAS", moyen: "MOYEN", haut: "HAUT" };
function majMode() {
  const b = $("#btnMode");
  b.textContent = "⚡ " + nomsModes[reglages.modeVitesse];
  b.className = "mode-vitesse " + reglages.modeVitesse;
  const ko = { bas: reglages.vitesseBasKo, moyen: reglages.vitesseMoyenKo, haut: reglages.vitesseHautKo }[reglages.modeVitesse];
  b.title = "Vitesse : " + (ko > 0 ? taille(ko * 1024) + "/s maximum" : "illimitée") + " — cliquer pour changer";
}
async function enregistrerVite(modif, message) {
  const r = Object.assign({}, reglages, modif);
  await App().EnregistrerReglages(r);
  reglages = r;
  majMode();
  if (message) toast(message, "succes");
}
$("#btnMode").addEventListener("click", () => {
  const suivant = { bas: "moyen", moyen: "haut", haut: "bas" }[reglages.modeVitesse] || "haut";
  enregistrerVite({ modeVitesse: suivant }, "Mode de vitesse : " + nomsModes[suivant]);
});
$("#selSimult").addEventListener("change", (e) => {
  enregistrerVite({ maxSimultanes: parseInt(e.target.value, 10) }, e.target.value + " téléchargement(s) en même temps");
});

// Petit son de fin (généré, aucun fichier)
function jouerSon() {
  try {
    const ctx = new AudioContext();
    [660, 880].forEach((f, i) => {
      const o = ctx.createOscillator(), g = ctx.createGain();
      o.frequency.value = f;
      g.gain.setValueAtTime(0.0001, ctx.currentTime + i * 0.12);
      g.gain.exponentialRampToValueAtTime(0.2, ctx.currentTime + i * 0.12 + 0.02);
      g.gain.exponentialRampToValueAtTime(0.0001, ctx.currentTime + i * 0.12 + 0.25);
      o.connect(g).connect(ctx.destination);
      o.start(ctx.currentTime + i * 0.12);
      o.stop(ctx.currentTime + i * 0.12 + 0.3);
    });
  } catch (e) { /* pas de son disponible */ }
}

function majBarreEtat() {
  const p = { systeme: "Proxy : système", aucun: "Sans proxy", manuel: "Proxy : " + (reglages.proxyHttpHote || reglages.proxySocksHote || "manuel") };
  $("#etatProxy").textContent = p[reglages.proxyMode] || "";
  $("#etatCapture").textContent = reglages.capture ? "Capture navigateur : active" : "Capture navigateur : coupée";
}

function remplirPrefs(r) {
  $("#pDossier").value = r.dossier;
  $("#pSimultanes").value = r.maxSimultanes;
  $$('[name="pExiste"]').forEach((x) => (x.checked = x.value === r.fichierExiste));
  $$('[name="pProxy"]').forEach((x) => (x.checked = x.value === r.proxyMode));
  $("#pHttpHote").value = r.proxyHttpHote; $("#pHttpPort").value = r.proxyHttpPort;
  $("#pSocksHote").value = r.proxySocksHote; $("#pSocksPort").value = r.proxySocksPort;
  $("#pUser").value = r.proxyUser; $("#pMdp").value = r.proxyMdp;
  $("#pVBas").value = r.vitesseBasKo; $("#pVMoyen").value = r.vitesseMoyenKo; $("#pVHaut").value = r.vitesseHautKo;
  $$('[name="pMode"]').forEach((x) => (x.checked = x.value === r.modeVitesse));
  $$('[name="pMoteur"]').forEach((x) => (x.checked = x.value === r.moteur));
  $("#pConnexions").value = String(r.connexions || 8);
  $("#pCapture").checked = r.capture; $("#pConfirmer").checked = r.captureConfirmer;
  $("#pTailleMin").value = r.captureTailleMinMo; $("#pIgnorer").value = r.captureIgnorer;
  $("#pDht").checked = r.btDht; $("#pPex").checked = r.btPex; $("#pUpnp").checked = r.btUpnp;
  clesDebrideur = Object.assign({}, r.debrideurCles || {});
  $("#pDebrideur").value = r.debrideur || "";
  $("#pDebrideurCle").value = clesDebrideur[r.debrideur] || "";
  serviceAffiche = r.debrideur || "";
  majDebrideur();
  $("#pPartager").checked = r.btPartager; $("#pChiffrement").value = r.btChiffrement; $("#pPort").value = r.btPort;
  $("#pAntivirus").checked = r.antivirus; $("#pAvChemin").value = r.antivirusChemin; $("#pAvArgs").value = r.antivirusArgs;
  $("#pAuto").checked = r.automatisation; $("#pAutoChemin").value = r.autoChemin; $("#pAutoArgs").value = r.autoArgs;
  $("#pNotif").checked = r.notifications; $("#pNotifErr").checked = r.notifErreurs;
  $("#pSon").checked = r.son; $("#pVeille").checked = r.empecherVeille;
  $$('[name="pTheme"]').forEach((x) => (x.checked = x.value === r.theme));
  $$('[name="pPalette"]').forEach((x) => (x.checked = x.value === r.palette));
  $("#pLangue").value = r.langue || "";
  $("#pPresse").checked = r.pressePapiers; $("#pTelephone").checked = r.telephone;
  $("#pAboHeures").value = String(r.aboHeures || 6);
  majTelephone();
  App().Abonnements().then(afficherAbos);
  $("#pRanger").checked = r.ranger; $("#pZone").checked = r.zoneNotif; $("#pMajAuto").checked = r.majAuto;
  $("#pProg").checked = r.progActive; $("#pProgDebut").value = r.progDebut || "23:00"; $("#pProgFin").value = r.progFin || "06:00";
  $("#pPlafond").checked = r.plafondActif; $("#pPlafondMo").value = r.plafondMo || 2048;
  $$('[name="pFin"]').forEach((x) => (x.checked = x.value === (r.finAction || "rien")));
  App().Consommation().then((c) => ($("#pConso").textContent = "Aujourd'hui : " + taille(c.octets) + " téléchargés"));
  App().Version().then((v) => ($("#pMajVersion").textContent = "Version installée : " + v));
  $("#pMajEtat").textContent = $("#pOutilsEtat").textContent = "";
  majEtatDefaut();
  App().CurlDisponible().then((ok) => ($("#pCurlEtat").textContent = ok
    ? "✔ curl est disponible sur ce PC (fourni avec Windows) : rien à installer."
    : "curl est introuvable sur ce PC : le mode automatique utilisera seulement le moteur intégré."));
  $("#pDetecte").textContent = "";
  majProxyManuel();
}

const nombre = (s) => Math.max(0, parseInt($(s).value, 10) || 0);

// Débrideur : où trouver la clé API du service choisi
const pagesCle = {
  torbox: "https://torbox.app/settings",
  realdebrid: "https://real-debrid.com/apitoken",
  alldebrid: "https://alldebrid.com/apikeys/",
};
// Une clé par service : changer de service garde la clé saisie et affiche celle du nouveau
let clesDebrideur = {};
let serviceAffiche = "";
function memoriserCle() {
  if (serviceAffiche) clesDebrideur[serviceAffiche] = $("#pDebrideurCle").value.trim();
}
function majDebrideur() {
  const s = $("#pDebrideur").value;
  $("#pDebrideurCle").disabled = !s;
  $("#pDebrideurAide").innerHTML = s ? `Ta clé API se trouve sur <a href="#" id="pDebrideurLien">${pagesCle[s]}</a> une fois connecté.` : "";
  const l = $("#pDebrideurLien");
  if (l) l.addEventListener("click", (e) => { e.preventDefault(); App().OuvrirLien(pagesCle[s]); });
}
$("#pDebrideur").addEventListener("change", () => {
  memoriserCle();
  serviceAffiche = $("#pDebrideur").value;
  $("#pDebrideurCle").value = clesDebrideur[serviceAffiche] || "";
  majDebrideur();
});

// État « application par défaut pour les torrents »
async function majEtatDefaut() {
  const e = await App().EtatParDefaut();
  $("#pDefautEtat").textContent = e.message;
  $("#pDefaut").textContent = e.torrent && e.magnet ? "✔ Déjà l'application par défaut — refaire l'association" : "Ouvrir les .torrent et les liens magnet avec Turbo-Downloader";
}

function lirePrefs() {
  const val = (n) => ($(`[name="${n}"]:checked`) || {}).value;
  const port = (s) => s.replace(/\D/g, "").slice(0, 5);
  return Object.assign({}, reglages, {
    dossier: $("#pDossier").value.trim(),
    maxSimultanes: Math.max(1, Math.min(10, parseInt($("#pSimultanes").value, 10) || 3)),
    fichierExiste: val("pExiste"),
    notifications: $("#pNotif").checked, notifErreurs: $("#pNotifErr").checked,
    son: $("#pSon").checked, empecherVeille: $("#pVeille").checked,
    modeVitesse: val("pMode"), moteur: val("pMoteur"), connexions: parseInt($("#pConnexions").value, 10),
    vitesseBasKo: nombre("#pVBas"), vitesseMoyenKo: nombre("#pVMoyen"), vitesseHautKo: nombre("#pVHaut"),
    btDht: $("#pDht").checked, btPex: $("#pPex").checked, btUpnp: $("#pUpnp").checked,
    debrideur: $("#pDebrideur").value, debrideurCles: (memoriserCle(), clesDebrideur),
    btPartager: $("#pPartager").checked, btChiffrement: $("#pChiffrement").value,
    btPort: Math.min(65535, nombre("#pPort")),
    antivirus: $("#pAntivirus").checked, antivirusChemin: $("#pAvChemin").value.trim(), antivirusArgs: $("#pAvArgs").value.trim() || "%path%",
    automatisation: $("#pAuto").checked, autoChemin: $("#pAutoChemin").value.trim(), autoArgs: $("#pAutoArgs").value.trim() || "%path%",
    palette: val("pPalette"),
    proxyMode: val("pProxy"),
    proxyHttpHote: $("#pHttpHote").value.trim(), proxyHttpPort: port($("#pHttpPort").value),
    proxySocksHote: $("#pSocksHote").value.trim(), proxySocksPort: port($("#pSocksPort").value),
    proxyUser: $("#pUser").value.trim(), proxyMdp: $("#pMdp").value,
    capture: $("#pCapture").checked, captureConfirmer: $("#pConfirmer").checked,
    captureTailleMinMo: Math.max(0, parseInt($("#pTailleMin").value, 10) || 0),
    captureIgnorer: $("#pIgnorer").value.trim(),
    theme: val("pTheme"),
    langue: $("#pLangue").value, ranger: $("#pRanger").checked, zoneNotif: $("#pZone").checked, majAuto: $("#pMajAuto").checked,
    progActive: $("#pProg").checked, progDebut: $("#pProgDebut").value || "23:00", progFin: $("#pProgFin").value || "06:00",
    plafondActif: $("#pPlafond").checked, plafondMo: Math.max(1, nombre("#pPlafondMo")),
    finAction: val("pFin") || "rien",
    pressePapiers: $("#pPresse").checked, telephone: $("#pTelephone").checked,
    aboHeures: parseInt($("#pAboHeures").value, 10) || 6,
  });
}

function majProxyManuel() {
  $("#pManuel").classList.toggle("inactif", ($('[name="pProxy"]:checked') || {}).value !== "manuel");
}
$$('[name="pProxy"]').forEach((x) => x.addEventListener("change", majProxyManuel));
// Aperçu immédiat du thème et de la palette pendant le choix
const apercu = () => appliquerTheme(($('[name="pTheme"]:checked') || {}).value, ($('[name="pPalette"]:checked') || {}).value);
$$('[name="pTheme"], [name="pPalette"]').forEach((x) => x.addEventListener("change", apercu));
$("#pDefaut").addEventListener("click", async () => {
  const e = await App().DefinirParDefaut();
  $("#pDefautEtat").textContent = e.message;
  toast(e.message, e.torrent && e.magnet ? "succes" : "info");
});
$("#pAvParcourir").addEventListener("click", async () => { const f = await App().ChoisirProgramme(); if (f) $("#pAvChemin").value = f; });
$("#pAutoParcourir").addEventListener("click", async () => { const f = await App().ChoisirProgramme(); if (f) $("#pAutoChemin").value = f; });

$("#btnPrefs").addEventListener("click", () => { remplirPrefs(reglages); $("#dlgPrefs").showModal(); });
// Menu « Débrideur » : ouvre les préférences directement sur son onglet
$("#btnDebrideur").addEventListener("click", () => {
  remplirPrefs(reglages);
  $("#dlgPrefs").showModal();
  $('.onglet[data-o="debrideur"]').click();
});
$$(".onglet").forEach((o) => o.addEventListener("click", () => {
  $$(".onglet").forEach((x) => x.classList.toggle("actif", x === o));
  $$(".pages section").forEach((s) => (s.hidden = s.dataset.p !== o.dataset.o));
}));
$("#pParcourir").addEventListener("click", async () => {
  const d = await App().ChoisirDossier($("#pDossier").value);
  if (d) $("#pDossier").value = d;
});
$("#pDetecter").addEventListener("click", async () => {
  const r = await App().DetecterProxy();
  $("#pDetecte").textContent = r.message;
  if (r.hote) {
    $$('[name="pProxy"]').forEach((x) => (x.checked = x.value === "manuel"));
    $("#pHttpHote").value = r.hote;
    $("#pHttpPort").value = r.port;
    majProxyManuel();
  }
});
$("#pExtensions").addEventListener("click", () => App().OuvrirDossierExtensions());
// Prépare l'installation de l'extension : page des extensions ouverte + chemin copié
$$("[data-nav]").forEach((b) => b.addEventListener("click", () => App().PreparerExtension(b.dataset.nav)));
$("#pReinit").addEventListener("click", async () => {
  if (await confirmer("Réinitialiser les réglages ?", "Tous les réglages reviennent aux valeurs d'origine (la liste des téléchargements est conservée).")) {
    remplirPrefs(await App().ReglagesDefaut());
    toast("Valeurs d'origine chargées : clique sur Enregistrer pour les garder");
  }
});
$("#pValider").addEventListener("click", async () => {
  const r = lirePrefs();
  try {
    await App().EnregistrerReglages(r);
    const langueChangee = (r.langue || "") !== (reglages.langue || "");
    reglages = r;
    if (langueChangee) return location.reload(); // l'interface se redessine dans la nouvelle langue
    appliquerTheme(r.theme, r.palette);
    majBarreEtat();
    majMode();
    $("#selSimult").value = String(r.maxSimultanes);
    $("#dlgPrefs").close();
    toast("Préférences enregistrées", "succes");
  } catch (e) {
    toast("Enregistrement impossible : " + e, "erreur");
  }
});
// Annuler une fenêtre : on remet le thème enregistré
$("#dlgPrefs").addEventListener("close", () => appliquerTheme(reglages.theme, reglages.palette));

// ---------- Boutons généraux ----------
$$("[data-fermer]").forEach((b) => b.addEventListener("click", () => b.closest("dialog").close()));
$$(".filtre[data-f]").forEach((b) => b.addEventListener("click", () => {
  filtre = b.dataset.f;
  $$(".filtre[data-f]").forEach((x) => x.classList.toggle("actif", x === b));
  afficher();
}));
$("#recherche").addEventListener("input", afficher);
$("#btnToutPause").addEventListener("click", () => { App().ToutPause(); toast("Tout est en pause"); });
$("#btnToutReprendre").addEventListener("click", () => { App().ToutReprendre(); toast("Reprise de tous les téléchargements"); });
$("#btnVider").addEventListener("click", () => { App().ViderTermines(); toast("Téléchargements terminés retirés de la liste"); });

// Glisser-déposer : les fichiers (.torrent, listes de liens) sont traités par le moteur Go ;
// un lien glissé depuis le navigateur ouvre directement « Ajouter »
let profondeurDepot = 0;
// Active l'envoi des chemins déposés vers Go (sans cet appel, Wails n'écoute pas le dépôt) ;
// le traitement se fait dans deposerFichiers (app.go), d'où le rappel vide ici
window.runtime.OnFileDrop(() => {}, false);
document.addEventListener("dragenter", (e) => { e.preventDefault(); profondeurDepot++; $("#depot").classList.add("visible"); });
document.addEventListener("dragleave", () => { if (--profondeurDepot <= 0) { profondeurDepot = 0; $("#depot").classList.remove("visible"); } });
document.addEventListener("dragover", (e) => e.preventDefault());
document.addEventListener("drop", (e) => {
  e.preventDefault();
  profondeurDepot = 0;
  $("#depot").classList.remove("visible");
  if (e.dataTransfer.files && e.dataTransfer.files.length) return; // fichiers : géré côté Go
  const texte = e.dataTransfer.getData("text/uri-list") || e.dataTransfer.getData("text/plain");
  if (texte) ouvrirAjouter(texte.trim());
});

// Ctrl+V hors d'un champ : ouvre « Ajouter » avec le lien collé
document.addEventListener("paste", (e) => {
  if (e.target.closest("input, textarea") || $("dialog[open]")) return;
  const t = e.clipboardData.getData("text").trim();
  if (/^(https?:|magnet:)/i.test(t)) ouvrirAjouter(t);
});

// ---------- Mises à jour ----------
let infoMaj = null;
function afficherMaj(m) {
  infoMaj = m;
  // Bouton aussi dans l'onglet « Mises à jour » (le bandeau est caché derrière les préférences)
  $("#pMajInstaller").textContent = "Installer la version " + m.version;
  $("#pMajInstaller").hidden = false;
  $("#majTexte").textContent = `Turbo-Downloader ${m.version} est disponible.`;
  $("#majInstaller").disabled = false;
  const b = $("#bandeauMaj");
  b.classList.toggle("sortie", false);
  b.hidden = false;
}
function lancerMaj() {
  $("#majInstaller").disabled = $("#pMajInstaller").disabled = true;
  $("#majTexte").textContent = $("#pMajEtat").textContent = "Téléchargement de la mise à jour…";
  App().InstallerMiseAJour();
}
$("#majInstaller").addEventListener("click", lancerMaj);
$("#pMajInstaller").addEventListener("click", lancerMaj);
$("#majPlusTard").addEventListener("click", () => {
  const b = $("#bandeauMaj");
  b.classList.toggle("sortie", true);
  setTimeout(() => (b.hidden = true), 250);
});
$("#majSite").addEventListener("click", () => App().OuvrirLien("https://kutatherman.github.io/turbo-downloader/"));
$("#majNotes").addEventListener("click", () => App().OuvrirLien("https://github.com/kutatherman/turbo-downloader/releases/latest"));
$("#pMajVerifier").addEventListener("click", async () => {
  $("#pMajEtat").textContent = "Recherche…";
  try {
    const m = await App().VerifierMiseAJour();
    if (m) {
      $("#pMajEtat").textContent = `Version ${m.version} disponible.`;
      afficherMaj(m);
    } else {
      $("#pMajEtat").textContent = "✔ Tu as la dernière version.";
    }
  } catch (e) {
    $("#pMajEtat").textContent = "Recherche impossible : " + e;
  }
});
$("#pOutilsMaj").addEventListener("click", async () => {
  const b = $("#pOutilsMaj");
  b.disabled = true;
  $("#pOutilsEtat").textContent = "Vérification…";
  try {
    $("#pOutilsEtat").textContent = await App().MettreAJourOutils();
  } catch (e) {
    $("#pOutilsEtat").textContent = "Échec : " + e;
  } finally {
    b.disabled = false;
  }
});

// ---------- Données du jour, programmation, fin de file ----------
async function majConso() {
  const c = await App().Consommation();
  const plafond = reglages && reglages.plafondActif ? " / " + taille(reglages.plafondMo * 1048576) : "";
  $("#etatConso").textContent = "Aujourd'hui : " + taille(c.octets) + plafond;
}
$("#etatBlocage").addEventListener("click", () => {
  remplirPrefs(reglages);
  $("#dlgPrefs").showModal();
  $('.onglet[data-o="planning"]').click();
});

// Veille ou arrêt du PC : 60 s pour annuler
let minuteurFin = null;
function compteARebours(action) {
  let reste = 60;
  $("#finTitre").textContent = action === "veille" ? "Mise en veille du PC" : "Arrêt du PC";
  $("#finCompte").textContent = reste;
  $("#dlgFin").showModal();
  clearInterval(minuteurFin);
  minuteurFin = setInterval(() => {
    $("#finCompte").textContent = --reste;
    if (reste <= 0) clearInterval(minuteurFin);
  }, 1000);
}
$("#finAnnuler").addEventListener("click", () => {
  App().AnnulerFin();
  clearInterval(minuteurFin);
  $("#dlgFin").close();
  toast("Action annulée : le PC reste allumé", "succes");
});

// ---------- Lien copié ----------
let lienCopie = "";
function proposerLien(lien) {
  lienCopie = lien;
  $("#presseLien").textContent = lien;
  $("#presseLien").title = lien;
  const b = $("#bandeauPresse");
  b.classList.toggle("sortie", false);
  b.hidden = false;
}
function fermerPresse() {
  const b = $("#bandeauPresse");
  b.classList.toggle("sortie", true);
  setTimeout(() => (b.hidden = true), 250);
}
$("#presseOk").addEventListener("click", () => { fermerPresse(); ouvrirAjouter(lienCopie); });
$("#presseNon").addEventListener("click", fermerPresse);

// ---------- Abonnements ----------
function afficherAbos(liste) {
  const zone = $("#pAbos");
  zone.textContent = "";
  if (!liste || !liste.length) {
    const p = document.createElement("p");
    p.className = "aide";
    p.textContent = "Aucun abonnement pour l'instant.";
    return zone.appendChild(p);
  }
  liste.forEach((a) => {
    const ligne = document.createElement("div");
    ligne.className = "abo";
    const texte = document.createElement("div");
    const titre = document.createElement("b");
    titre.textContent = a.titre;
    const detail = document.createElement("small");
    detail.textContent = "Dernière vérification : " + date(a.verifie);
    texte.append(titre, detail);
    if (a.erreur) {
      const e = document.createElement("small");
      e.className = "erreur-abo";
      e.textContent = a.erreur;
      texte.appendChild(e);
    }
    const retirer = document.createElement("button");
    retirer.className = "btn petit";
    retirer.textContent = "Ne plus suivre";
    retirer.addEventListener("click", async () => {
      await App().NePlusSuivre(a.id);
      afficherAbos(await App().Abonnements());
      toast("Abonnement retiré : " + a.titre);
    });
    ligne.append(texte, retirer);
    zone.appendChild(ligne);
  });
}
$("#pAboVerifier").addEventListener("click", async () => {
  const b = $("#pAboVerifier");
  b.disabled = true;
  $("#pAboEtat").textContent = "Vérification…";
  try {
    const n = await App().VerifierAbonnements();
    $("#pAboEtat").textContent = n ? n + " nouvelle(s) vidéo(s) ajoutée(s)" : "Aucune nouvelle vidéo";
  } finally {
    b.disabled = false;
  }
});

// ---------- Téléphone ----------
async function majTelephone() {
  const i = await App().InfoTelephone();
  $("#pTelInfo").classList.toggle("inactif", !$("#pTelephone").checked);
  $("#pTelAdresses").textContent = (i.adresses || []).join("\n") || "Aucun réseau Wi-Fi trouvé";
  $("#pTelAdresses").style.whiteSpace = "pre-line";
  $("#pTelCode").textContent = i.code || "——————";
}
$("#pTelephone").addEventListener("change", async () => {
  // Activé tout de suite (sans attendre « Enregistrer ») pour pouvoir l'essayer
  await App().EnregistrerReglages(Object.assign({}, reglages, { telephone: $("#pTelephone").checked }));
  reglages = await App().Reglages();
  majTelephone();
});
$("#pTelNouveau").addEventListener("click", async () => {
  $("#pTelCode").textContent = await App().NouveauCodeTelephone();
  reglages = await App().Reglages();
  toast("Nouveau code : l'ancien ne marche plus", "succes");
});

// ---------- Sauvegarde des réglages ----------
$("#pExporter").addEventListener("click", async () => {
  try {
    const chemin = await App().ExporterReglages($("#pSecrets").checked);
    if (chemin) toast("Réglages enregistrés dans " + chemin, "succes");
  } catch (e) {
    toast("Enregistrement impossible : " + e, "erreur");
  }
});
$("#pImporter").addEventListener("click", async () => {
  try {
    const r = await App().ImporterReglages();
    if (!r) return;
    reglages = r;
    toast("Sauvegarde importée", "succes");
    setTimeout(() => location.reload(), 800); // toute l'interface reprend les réglages importés
  } catch (e) {
    toast("Import impossible : " + e, "erreur");
  }
});

// ---------- Démarrage ----------
async function demarrer() {
  definirLangue(await App().Langue());
  reglages = await App().Reglages();
  appliquerTheme(reglages.theme, reglages.palette);
  majBarreEtat();
  majMode();
  $("#selSimult").value = String(reglages.maxSimultanes);
  $("#version").textContent = "Version " + (await App().Version());
  donnees = await App().Liste();
  afficher();
  window.runtime.EventsOn("liste", (l) => { donnees = l || []; afficher(); });
  window.runtime.EventsOn("toast", (t) => {
    toast(t.msg, t.genre);
    if (t.genre === "succes" && reglages.son && t.msg.startsWith("Terminé")) jouerSon();
  });
  // Fichier déposé contenant des liens : on les propose dans « Ajouter »
  window.runtime.EventsOn("liens", (l) => ouvrirAjouter((l || []).join("\n")));
  // Page YouTube envoyée par l'extension (clic droit) : fenêtre « Vidéo »
  window.runtime.EventsOn("video", (lien) => ouvrirVideo(lien));
  // Torrent déposé ou ouvert alors qu'un débrideur est configuré : on demande la méthode
  window.runtime.EventsOn("torrentChoix", (t) => ouvrirTorrent(t.fichier || "", t.magnet || ""));
  window.runtime.EventsOn("analyse", (etape) => (etapeAnalyse = etape));
  // Progression de l'installation de yt-dlp / ffmpeg
  window.runtime.EventsOn("outils", (p) => {
    if (p.erreur) {
      $("#viInstaller").disabled = false;
      $("#viProgres").textContent = "Échec : " + p.erreur + " — clique à nouveau pour reprendre.";
      return toast("Installation des outils : " + p.erreur, "erreur");
    }
    if (p.fini) {
      $("#viBarre").hidden = true;
      $("#viProgres").textContent = "";
      toast("Outils vidéo installés", "succes");
      return ouvrirVideo($("#viLien").value.trim());
    }
    const pc = p.total > 0 ? Math.round((p.recu / p.total) * 100) : 0;
    $("#viBarre div").style.width = pc + "%";
    $("#viProgres").textContent = `${p.libelle} : ${taille(p.recu)} / ${taille(p.total)} (${pc} %)`;
  });
  // Nouvelle version sur GitHub : bandeau en haut de la liste
  window.runtime.EventsOn("majApp", afficherMaj);
  window.runtime.EventsOn("majProgres", (p) => {
    // Même texte dans le bandeau et dans l'onglet « Mises à jour »
    const ecrire = (t) => ($("#majTexte").textContent = $("#pMajEtat").textContent = t);
    if (p.erreur) {
      // Échec : on peut réessayer (la partie reçue est gardée) ou passer par le site
      $("#majInstaller").disabled = $("#pMajInstaller").disabled = false;
      $("#majInstaller").textContent = $("#pMajInstaller").textContent = "Réessayer";
      $("#majSite").hidden = false;
      ecrire("Échec : " + p.erreur);
      return toast("Mise à jour : " + p.erreur, "erreur");
    }
    if (p.fini) return ecrire("Installation de la nouvelle version…");
    if (p.etape) return ecrire("Mise à jour : " + p.etape);
    const pc = p.total > 0 ? Math.round((p.recu / p.total) * 100) : 0;
    ecrire(`Téléchargement de la mise à jour : ${taille(p.recu)} / ${taille(p.total)} (${pc} %)`);
  });
  window.runtime.EventsOn("outilsMaj", (p) => {
    const pc = p.total > 0 ? Math.round((p.recu / p.total) * 100) : 0;
    $("#pOutilsEtat").textContent = `${p.libelle} : ${pc} %`;
  });
  // Connexion perdue ou revenue
  window.runtime.EventsOn("reseau", (ok) => ($("#etatReseau").hidden = ok));
  // Programmation ou plafond : les téléchargements attendent
  window.runtime.EventsOn("blocage", (raison) => {
    $("#etatBlocage").hidden = !raison;
    $("#etatBlocage").textContent = "⏸ " + raison;
  });
  // Réglages changés par le moteur (action de fin remise à « rien »)
  window.runtime.EventsOn("reglages", (r) => (reglages = r));
  window.runtime.EventsOn("finFile", compteARebours);
  window.runtime.EventsOn("presse", proposerLien);
  window.runtime.EventsOn("abonnements", afficherAbos);
  majConso();
  setInterval(majConso, 5000);
  window.runtime.EventsOn("capture", (c) => {
    if ($("#dlgAjouter").open) {
      $("#ajLiens").value += "\n" + c.url; // plusieurs captures à la suite : on cumule
    } else {
      ouvrirAjouter(c.url, c);
    }
  });
}
document.addEventListener("DOMContentLoaded", demarrer);

// Œil des champs secrets (clés API, mot de passe du proxy) : afficher / masquer
$$(".oeil").forEach((b) => b.addEventListener("click", () => {
  const champ = b.previousElementSibling;
  const visible = champ.type === "password";
  champ.type = visible ? "text" : "password";
  b.classList.toggle("actif", visible);
  b.title = visible ? "Masquer" : "Afficher";
}));
// À la fermeture des préférences, les secrets redeviennent masqués
$("#dlgPrefs").addEventListener("close", () => {
  $$(".secret input").forEach((c) => (c.type = "password"));
  $$(".oeil").forEach((b) => { b.classList.remove("actif"); b.title = "Afficher"; });
});
