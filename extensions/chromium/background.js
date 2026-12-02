// Intercepte les téléchargements du navigateur et les confie à l'application Turbo-Downloader.
// Si l'application n'est pas lancée, le navigateur télécharge normalement (rien n'est perdu).
// Ce fichier sert à la fois pour Chrome/Edge (chromium) et Firefox (copie identique).
const api = globalThis.browser || globalThis.chrome;
const BASE = "http://127.0.0.1:47120";

// Capture activée par défaut ; l'utilisateur la coupe depuis la fenêtre de l'extension
async function captureActive() {
  const r = await api.storage.local.get("active");
  return r.active !== false;
}

// L'application répond-elle ? (attente maximale 800 ms)
async function appliDisponible() {
  try {
    const r = await fetch(BASE + "/ping", { headers: { "X-Telechargeur": "1" }, signal: AbortSignal.timeout(1500) });
    if (!r.ok) return false;
    const j = await r.json();
    return j.ok && j.capture;
  } catch (e) {
    return false;
  }
}

// Cookies du site : nécessaires pour les liens protégés par une connexion
async function cookiesPour(url) {
  try {
    const liste = await api.cookies.getAll({ url });
    return liste.map((c) => c.name + "=" + c.value).join("; ");
  } catch (e) {
    return "";
  }
}

// video = true : l'adresse est celle d'une page contenant une vidéo (l'application propose le format)
async function envoyer(url, nom, referrer, taille, video = false) {
  const r = await fetch(BASE + "/ajouter", {
    method: "POST",
    headers: { "Content-Type": "application/json", "X-Telechargeur": "1" },
    body: JSON.stringify({
      url, nom, referrer: referrer || "", taille: taille || 0, video,
      cookie: await cookiesPour(url), userAgent: navigator.userAgent,
    }),
  });
  if (!r.ok) return false;
  const j = await r.json();
  return j.ok === true;
}

api.downloads.onCreated.addListener(async (item) => {
  const url = item.finalUrl || item.url || "";
  if (!/^https?:/i.test(url)) return; // blob:, data:, file: restent au navigateur
  if (!(await captureActive()) || !(await appliDisponible())) return;
  const nom = (item.filename || "").split(/[\\/]/).pop();
  try {
    if (await envoyer(url, nom, item.referrer, item.totalBytes > 0 ? item.totalBytes : 0)) {
      await api.downloads.cancel(item.id);
      await api.downloads.erase({ id: item.id });
    }
  } catch (e) {
    // En cas de problème on laisse le navigateur continuer
  }
});

// Menu clic droit : « Télécharger avec Turbo-Downloader » sur un lien
api.runtime.onInstalled.addListener(() => {
  api.contextMenus.create({ id: "telechargeur", title: "Télécharger avec Turbo-Downloader", contexts: ["link", "video", "audio", "image"] });
  // Vidéo de la page en cours : l'application propose qualité, format et audio seul
  api.contextMenus.create({
    id: "td-video", title: "▶ Télécharger la vidéo de cette page avec Turbo-Downloader",
    contexts: ["page", "video"],
  });
});

api.contextMenus.onClicked.addListener(async (info, tab) => {
  // Un lecteur vidéo a souvent une adresse blob: illisible : on envoie l'adresse de la page
  const video = info.menuItemId === "td-video";
  const url = video ? info.pageUrl : info.linkUrl || info.srcUrl;
  if (!url) return;
  if (!(await appliDisponible())) return;
  envoyer(url, "", tab ? tab.url : "", 0, video);
});
