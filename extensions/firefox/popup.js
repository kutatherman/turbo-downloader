// Fenêtre de l'extension : interrupteur de capture + état de l'application
const api = globalThis.browser || globalThis.chrome;
const caseActive = document.getElementById("active");
const etat = document.getElementById("etat");

api.storage.local.get("active").then((r) => { caseActive.checked = r.active !== false; });
caseActive.addEventListener("change", () => api.storage.local.set({ active: caseActive.checked }));

fetch("http://127.0.0.1:47120/ping", { headers: { "X-Telechargeur": "1" }, signal: AbortSignal.timeout(1500) })
  .then((r) => r.json())
  .then((j) => {
    etat.textContent = j.capture ? "Application connectée ✔" : "Capture désactivée dans les préférences de l'application";
    etat.classList.toggle("ko", !j.capture);
  })
  .catch(() => {
    etat.textContent = "Application fermée : le navigateur télécharge normalement.";
    etat.classList.add("ko");
  });
