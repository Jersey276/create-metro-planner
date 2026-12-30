// Interface du planificateur : du JavaScript sans cadriciel ni étape de
// construction. Tout texte venu de la base passe par textContent, jamais par
// innerHTML : un nom de gare est saisi en jeu par n'importe qui.
"use strict";

const $ = (id) => document.getElementById(id);

const plural = (n, word) => `${n} ${word}${n > 1 ? "s" : ""}`;

// h construit un élément : h("p", {class: "x"}, "texte", enfant…).
function h(tag, attrs, ...children) {
  const el = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs || {})) {
    if (k.startsWith("on")) el.addEventListener(k.slice(2), v);
    else if (v !== false && v != null) el.setAttribute(k, v === true ? "" : v);
  }
  for (const c of children.flat()) {
    if (c != null && c !== false) el.append(c);
  }
  return el;
}

async function api(path, body) {
  const opts = body === undefined ? {} : {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  };
  const resp = await fetch(path, opts);
  if (!resp.ok) {
    const err = new Error((await resp.text()).trim() || resp.statusText);
    err.status = resp.status;
    throw err;
  }
  return resp.status === 204 ? null : resp.json();
}

// Les dates du schéma sont en RFC 3339, UTC : affichées dans l'heure locale.
function date(s) {
  if (!s) return "jamais";
  const d = new Date(s);
  return isNaN(d) ? s : d.toLocaleString("fr-FR", { dateStyle: "short", timeStyle: "short" });
}

const types = {
  station: ["quai", "quais"],
  line: ["ligne", "lignes"],
  train: ["train", "trains"],
};
const verbes = { added: "ajouté", removed: "supprimé", modified: "modifié" };
const signes = { added: "+", removed: "−", modified: "~" };
const champs = {
  name: "nom", raw_name: "nom", raw_color: "couleur", category: "catégorie", status: "statut",
  graph_uuid: "graphe", block_x: "x", block_y: "y", block_z: "z",
  line_uuid: "ligne", carriage_count: "wagons",
};
const etats = { active: "actif", declared: "déclaré, sans données", absent: "absent" };
const raisons = {
  station_removed: "a disparu de la map, mais porte des données que vous aviez saisies",
  line_removed: "a disparu de la map, mais porte un nom ou une couleur que vous aviez saisis",
  train_removed: "a disparu de la map, mais porte des rôles de wagons que vous aviez forcés",
};

// entite donne le nom d'un type d'entité au singulier, sa marque du féminin et son article.
function entite(type) {
  const [un, plusieurs] = types[type] || [type, type];
  const e = type === "line" ? "e" : "";
  return { un, plusieurs, e, le: e ? "la" : "le" };
}

function accord(n, type, change) {
  const { un, plusieurs, e } = entite(type);
  return `${n} ${n > 1 ? plusieurs : un} ${verbes[change]}${e}${n > 1 ? "s" : ""}`;
}

// --- Bandeau -----------------------------------------------------------------

async function loadState() {
  const s = await api("/api/state");
  const sel = $("projets");
  sel.replaceChildren(
    ...(s.current ? [] : [h("option", { value: "" }, "— aucun —")]),
    ...s.projects.map((p) => h("option", { value: p, selected: p === s.current }, p)),
  );
  sel.disabled = s.projects.length === 0;
  $("dossier").textContent = s.folder;
  return s;
}

$("projets").addEventListener("change", async (e) => {
  try {
    await api("/api/project", { name: e.target.value });
    await refresh();
  } catch (err) {
    alert(err.message);
    await loadState();
  }
});

// --- Accueil -----------------------------------------------------------------

async function refresh() {
  const s = await loadState();
  const main = $("accueil");
  if (!s.current) {
    main.replaceChildren(
      h("section", { class: "vide" },
        h("h2", {}, "Aucun projet ouvert"),
        h("p", {}, "Un projet se crée en important une sauvegarde : un fichier par map, dans ",
          h("code", {}, s.folder), "."),
        h("button", { class: "principal", onclick: openImport }, "Importer une map")));
    return;
  }
  let sum, ex;
  try {
    [sum, ex] = await Promise.all([api("/api/summary"), api("/api/exchange")]);
  } catch (err) {
    main.replaceChildren(h("p", { class: "erreur" }, err.message));
    return;
  }
  main.replaceChildren(summaryView(sum, ex));
}

function summaryView(s, ex) {
  const imported = s.imports.length > 0;
  return h("div", { class: "grille" },
    h("section", { class: "carte-info" },
      h("h2", {}, s.project),
      h("dl", {},
        h("dt", {}, "Sauvegarde"), h("dd", {}, s.savePath || "—"),
        h("dt", {}, "Dernier import"), h("dd", {}, date(s.lastImport)),
        h("dt", {}, "Version de l'outil"), h("dd", {}, s.toolVersion || "—")),
      !imported && h("p", {}, "Ce projet n'a encore jamais été importé.")),

    s.conflicts.length > 0 && conflictsView(s.conflicts),

    h("section", {},
      h("h3", {}, "Contenu"),
      h("table", { class: "compte" },
        h("tbody", {}, s.counts.map((c) =>
          h("tr", {}, h("th", {}, c.label), h("td", { class: "nombre" }, String(c.value)),
            h("td", { class: "discret" }, c.detail || "")))))),

    h("section", {},
      h("h3", {}, "Mods"),
      modsView(s.mods)),

    h("section", {},
      h("h3", {}, "Imports"),
      imported ? h("table", { class: "compte" },
        h("tbody", {}, s.imports.map((i) =>
          h("tr", {},
            h("td", { class: "date" }, date(i.at)),
            h("td", {}, i.status === "ok" ? plural(i.changes, "changement") : i.status),
            h("td", {}, i.conflicts ? `⚠ ${i.conflicts}` : ""),
            h("td", {}, i.status === "ok" &&
              h("a", { href: "#", onclick: (e) => { e.preventDefault(); showReport(i.id); } }, "rapport"))))))
        : h("p", { class: "discret" }, "Aucun.")),

    exchangeView(ex));
}

// --- Données saisies ---------------------------------------------------------

const sens = { export: "Export", import: "Réimport" };
const gravites = { error: "erreur", warning: "avertissement" };

function exchangeView(ex) {
  return h("section", {},
    h("h3", {}, "Données saisies"),
    h("p", {}, "Fichier d'échange : ", h("code", {}, ex.path)),
    ex.edited && h("p", { class: "alerte" },
      "⚠ Le fichier a été modifié depuis le dernier échange : réimportez-le pour garder ces modifications."),
    h("div", { class: "ligne" },
      h("button", { type: "button", onclick: exportEntered }, "Exporter"),
      h("button", { type: "button", disabled: !ex.exists, onclick: openReimport }, "Réimporter")),
    ex.history.length > 0 ? h("table", { class: "compte" },
      h("tbody", {}, ex.history.map((e) =>
        h("tr", {},
          h("td", { class: "date" }, date(e.at)),
          h("td", {}, sens[e.direction] || e.direction),
          h("td", {}, e.status === "ok" ? "✓" : `refusé${e.issues ? ` (${plural(e.issues, "anomalie")})` : ""}`)))))
      : h("p", { class: "discret" }, "Aucun échange."));
}

// ask shows a confirmation in the page: a window.confirm n'est pas garanti dans
// la vue web de chaque système.
function ask(text, label) {
  const d = $("confirmation");
  $("confirmation-texte").textContent = text;
  $("confirmation-oui").textContent = label;
  d.returnValue = "";
  d.showModal();
  return new Promise((resolve) => d.addEventListener("close", () => resolve(d.returnValue === "oui"), { once: true }));
}

// exportEntered lets the server tell an edited file apart: la carte affichée a
// pu être dessinée avant que le joueur retouche le fichier.
async function exportEntered() {
  try {
    try {
      await api("/api/export", {});
    } catch (err) {
      if (err.status !== 412) throw err;
      if (!await ask(err.message, "Écraser")) return;
      await api("/api/export", { overwrite: true });
    }
    await refresh();
  } catch (err) {
    alert(err.message);
  }
}

let checkedDigest = "";

async function openReimport() {
  const body = $("reimport-corps");
  const apply = $("reimport-appliquer");
  apply.disabled = true;
  checkedDigest = "";
  body.replaceChildren(h("p", { class: "attente" }, "Vérification du fichier…"));
  $("reimport").showModal();
  let c;
  try {
    c = await api("/api/reimport/check", {});
  } catch (err) {
    body.replaceChildren(h("p", { class: "erreur" }, err.message));
    return;
  }
  body.replaceChildren(
    c.issues.length > 0
      ? h("ul", { class: "anomalies" }, c.issues.map((i) => h("li", { class: i.severity },
        h("strong", {}, gravites[i.severity] || i.severity), " ",
        i.line ? `ligne ${i.line}, colonne ${i.column}` : "", i.location ? ` (${i.location})` : "",
        " : ", i.message)))
      : h("p", { class: "ok" }, "✓ Fichier valide."),
    c.fatal
      ? h("p", { class: "erreur" }, "Rien ne sera appliqué : corrigez le fichier, puis vérifiez-le de nouveau.")
      : h("div", {},
        h("table", { class: "compte" },
          h("thead", {}, h("tr", {}, h("th", {}, ""), h("th", {}, "Dans le projet"), h("th", {}, "Dans le fichier"))),
          h("tbody", {}, c.file.map((f, k) =>
            h("tr", {}, h("th", {}, f.label),
              h("td", { class: "nombre" }, String(c.current[k].value)),
              h("td", { class: "nombre" }, String(f.value)))))),
        h("p", {}, "Le fichier remplace toutes les données saisies du projet : ce qui en a été retiré disparaît.")));
  checkedDigest = c.digest;
  apply.disabled = c.fatal;
}


$("reimport-appliquer").addEventListener("click", async () => {
  $("reimport-appliquer").disabled = true;
  try {
    await api("/api/reimport", { digest: checkedDigest });
    $("reimport").close();
    await refresh();
  } catch (err) {
    $("reimport-corps").append(h("p", { class: "erreur" }, err.message));
  }
});

// Un mod s'affiche avec ce qui a permis de trancher : « déclaré sans données »
// est un état normal, qu'il ne faut pas prendre pour une lecture ratée.
// Avant l'import, seuls les mods déclarés sont connus : « sans données » serait faux.
function modsView(mods, beforeImport) {
  if (mods.length === 0) return h("p", { class: "discret" }, "Aucun mod relevé.");
  const used = mods.filter((m) => m.used);
  const others = mods.filter((m) => !m.used);
  return h("div", {},
    h("ul", { class: "mods" }, used.map((m) => modItem(m, beforeImport))),
    others.length > 0 && h("details", {},
      h("summary", { class: "discret" }, `${others.length} autres mods déclarés, sans usage pour l'outil`),
      h("ul", { class: "mods" }, others.map((m) =>
        h("li", {}, h("span", { class: "puce" }, "○"), m.id, " ",
          h("span", { class: "discret" }, m.version || ""))))));
}

function modItem(m, beforeImport) {
  return h("li", { class: m.state },
    h("span", { class: "puce" }, m.state === "active" ? "●" : "○"),
    h("strong", {}, m.id), " ", h("span", { class: "discret" }, m.version || ""),
    h("span", { class: "etat" }, beforeImport ? "déclaré" : etats[m.state] || m.state),
    m.evidence && h("div", { class: "preuve" }, m.evidence));
}

// --- Conflits ----------------------------------------------------------------

const libelles = {
  type: "type forcé", notes: "notes", group: "groupe", network: "réseau",
  name: "nom", color: "couleur", line_network: "réseau",
};
const roles = {
  locomotive: "locomotive", driving_trailer: "voiture pilote", passenger: "voyageurs",
  baggage: "bagages", freight: "fret", technical: "technique",
};
const typesGare = { commercial: "commerciale", turnback: "retournement", waypoint: "point de passage", technical: "technique" };

function conflictText(k) {
  const { un, le } = entite(k.type);
  return [`${le[0].toUpperCase()}${le.slice(1)} ${un} « `, h("strong", {}, k.name || k.uuid), ` » ${raisons[k.reason] || k.reason}.`];
}

function conflictsView(list) {
  return h("section", {},
    h("h3", { class: "alerte" }, `⚠ ${plural(list.length, "conflit")} à résoudre`),
    h("ul", { class: "conflits" }, list.map((k) => h("li", {},
      h("p", {}, conflictText(k)),
      h("div", { class: "ligne" },
        h("button", { type: "button", onclick: () => resolve(k, "kept") }, "Garder"),
        h("button", { type: "button", onclick: () => openReassign(k) }, "Rattacher ailleurs…"),
        h("button", { type: "button", onclick: () => deleteEntered(k) }, "Supprimer"))))),
    h("p", { class: "discret" },
      "Garder laisse la saisie en l'état ; rattacher la reporte sur une autre entité de la sauvegarde ; supprimer l'efface."));
}

// resolve tranche le conflit k et dit s'il y est parvenu ; onError reçoit l'échec.
async function resolve(k, resolution, target, onError = (err) => alert(err.message)) {
  try {
    await api(`/api/conflicts/${k.id}/resolve`, { resolution, target: target || "" });
    await refresh();
    return true;
  } catch (err) {
    onError(err);
    return false;
  }
}

async function deleteEntered(k) {
  const { un, le } = entite(k.type);
  if (await ask(`Effacer ce que vous aviez saisi sur ${le} ${un} « ${k.name || k.uuid} » ? Rien ne pourra être récupéré.`, "Supprimer")) {
    await resolve(k, "deleted");
  }
}

function valeur(field, v) {
  if (field === "role") return roles[v] || v;
  if (field === "type") return typesGare[v] || v;
  return v;
}

function itemText(i) {
  if (i.field === "role") return `wagon ${i.position + 1} : ${valeur(i.field, i.value)}`;
  if (i.field === "platform_label") return `quai dans le groupe « ${i.group} » : ${i.value}`;
  return `${libelles[i.field] || i.field} : ${valeur(i.field, i.value)}`;
}

let reassigning = null;
// asked numérote les requêtes de la boîte : une réponse arrivée après une
// requête plus récente (autre conflit, autre cible) est ignorée, erreur comprise.
let asked = 0;

async function openReassign(k) {
  reassigning = k;
  const ticket = ++asked;
  const sel = $("cible");
  const out = $("rattacher-apercu");
  const { un, e: fem } = entite(k.type);
  $("rattacher-confirmer").disabled = true;
  $("rattacher-sujet").replaceChildren(...conflictText(k));
  sel.replaceChildren();
  sel.disabled = true;
  out.replaceChildren(h("p", { class: "attente" }, "Recherche des cibles…"));
  $("rattacher").showModal();
  let cands;
  try {
    cands = await api(`/api/conflicts/${k.id}/candidates`);
  } catch (err) {
    if (ticket === asked) out.replaceChildren(h("p", { class: "erreur" }, err.message));
    return;
  }
  if (ticket !== asked) return;
  if (cands.length === 0) {
    out.replaceChildren(h("p", { class: "discret" }, `Aucun${fem} autre ${un} dans la sauvegarde.`));
    return;
  }
  const hint = (c) => [c.sameName && "même nom", c.appeared && `apparu${fem} au même import`].filter(Boolean).join(", ");
  const opt = (c) => h("option", { value: c.uuid }, (c.name || c.uuid) + (hint(c) ? ` — ${hint(c)}` : ""));
  const likely = cands.filter((c) => c.likely);
  const others = cands.filter((c) => !c.likely);
  sel.replaceChildren(
    h("option", { value: "" }, "— choisir —"),
    likely.length > 0 && h("optgroup", { label: "Probables" }, likely.map(opt)),
    others.length > 0 && h("optgroup", { label: likely.length > 0 ? "Autres" : "Toutes" }, others.map(opt)));
  sel.disabled = false;
  if (likely.length > 0) sel.value = likely[0].uuid;
  await preview();
}

// preview montre ce qui sera reporté et ce qui sera abandonné, avant tout rattachement.
async function preview() {
  const target = $("cible").value;
  const out = $("rattacher-apercu");
  const apply = $("rattacher-confirmer");
  const ticket = ++asked;
  apply.disabled = true;
  if (!target) {
    out.replaceChildren();
    return;
  }
  out.replaceChildren(h("p", { class: "attente" }, "Calcul du rattachement…"));
  let tr;
  try {
    tr = await api(`/api/conflicts/${reassigning.id}/preview`, { target });
  } catch (err) {
    if (ticket === asked) out.replaceChildren(h("p", { class: "erreur" }, err.message));
    return;
  }
  if (ticket !== asked) return;
  out.replaceChildren(h("div", {},
    h("h3", {}, "Reporté sur la cible"),
    tr.moved.length > 0
      ? h("ul", {}, tr.moved.map((i) => h("li", {}, itemText(i))))
      : h("p", { class: "discret" }, "Rien : la cible porte déjà tout ce qui avait été saisi."),
    tr.dropped.length > 0 && h("h3", { class: "alerte" }, "Abandonné"),
    tr.dropped.length > 0 && h("ul", { class: "abandons" }, tr.dropped.map((i) => h("li", {},
      itemText(i), " — ",
      i.kept ? `la cible garde « ${valeur(i.field, i.kept)} »` : "au-delà de la longueur de la rame cible"))),
    h("p", { class: "discret" }, "La saisie de l'entité disparue est ensuite effacée.")));
  apply.disabled = false;
}

$("cible").addEventListener("change", preview);

$("rattacher-confirmer").addEventListener("click", async () => {
  $("rattacher-confirmer").disabled = true;
  const done = await resolve(reassigning, "reassigned", $("cible").value,
    (err) => $("rattacher-apercu").append(h("p", { class: "erreur" }, err.message)));
  if (done) $("rattacher").close();
});

// --- Import ------------------------------------------------------------------

let checkedPath = "";

function importing(on) {
  $("import-choix").hidden = on;
  $("import-cours").hidden = !on;
}

async function openImport() {
  importing(false);
  $("verification").replaceChildren();
  $("lancer").disabled = true;
  checkedPath = "";
  $("import").showModal();
  try {
    const s = await api("/api/saves");
    $("racine").textContent = s.root
      ? (s.saves.length ? `Sauvegardes trouvées dans ${s.root} :` : `Aucune sauvegarde dans ${s.root}.`)
      : "Dossier des sauvegardes inconnu : saisissez un chemin.";
    $("trouvees").replaceChildren(...s.saves.map((sv) =>
      h("li", {}, h("button", { type: "button", class: "lien", onclick: () => pick(sv.path) }, sv.name))));
  } catch (err) {
    $("racine").textContent = err.message;
  }
}

function pick(path) {
  $("chemin").value = path;
  inspect();
}

async function inspect() {
  const path = $("chemin").value.trim();
  if (!path) return;
  const out = $("verification");
  $("lancer").disabled = true;
  out.replaceChildren(h("p", { class: "attente" }, "Vérification…"));
  try {
    const r = await api("/api/inspect", { path });
    checkedPath = path;
    out.replaceChildren(
      h("p", { class: "ok" }, `✓ Sauvegarde reconnue · ${plural(r.mods.length, "mod")} relevés`),
      h("p", {}, r.exists
        ? `Le projet « ${r.project} » existe : il sera mis à jour, les données saisies conservées.`
        : `Un projet « ${r.project} » sera créé.`),
      modsView(r.mods, true));
    $("lancer").disabled = false;
  } catch (err) {
    out.replaceChildren(h("p", { class: "erreur" }, err.message));
  }
}

$("importer").addEventListener("click", openImport);
$("verifier").addEventListener("click", inspect);
$("chemin").addEventListener("keydown", (e) => { if (e.key === "Enter") inspect(); });
$("chemin").addEventListener("input", () => { $("lancer").disabled = $("chemin").value.trim() !== checkedPath; });
$("annuler").addEventListener("click", () => $("import").close());

// L'import tient la requête jusqu'à sa fin : la boîte ne se ferme pas entre-temps.
$("import").addEventListener("cancel", (e) => { if (!$("import-cours").hidden) e.preventDefault(); });

$("lancer").addEventListener("click", async () => {
  importing(true);
  try {
    const rep = await api("/api/import", { path: checkedPath });
    $("import").close();
    await refresh();
    renderReport(rep);
  } catch (err) {
    importing(false);
    $("verification").replaceChildren(h("p", { class: "erreur" }, err.message));
  }
});

// --- Rapport -----------------------------------------------------------------

async function showReport(id) {
  try {
    renderReport(await api(`/api/report${id ? `?id=${id}` : ""}`));
  } catch (err) {
    alert(err.message);
  }
}

function renderReport(r) {
  $("rapport-titre").textContent = `Import du ${date(r.at)}`;
  const body = $("rapport-corps");
  body.replaceChildren();

  if (r.first) {
    body.append(h("p", {}, "Premier import de ce projet : tout ce qui suit est nouveau."));
  }

  body.append(h("h3", {}, "Changements"));
  if (r.changes.length === 0) {
    body.append(h("p", { class: "discret" }, "Aucun changement depuis l'import précédent."));
  }
  const groups = new Map();
  for (const c of r.changes) {
    const k = `${c.type}/${c.change}`;
    if (!groups.has(k)) groups.set(k, []);
    groups.get(k).push(c);
  }
  for (const [k, list] of groups) {
    const [type, change] = k.split("/");
    body.append(h("details", { class: change },
      h("summary", {}, `${signes[change]} ${accord(list.length, type, change)}`),
      h("ul", {}, list.map((c) => h("li", {},
        c.name || h("span", { class: "discret" }, "(sans nom) " + c.uuid),
        c.fields && h("ul", { class: "champs" }, c.fields.map((f) =>
          h("li", {}, `${champs[f.name] || f.name} : `,
            h("del", {}, f.old || "—"), " → ", h("ins", {}, f.new || "—")))))))));
  }

  if (r.conflicts.length > 0) {
    body.append(
      h("h3", { class: "alerte" }, `⚠ ${plural(r.conflicts.length, "conflit")} à résoudre`),
      h("ul", { class: "conflits" }, r.conflicts.map((k) => h("li", {}, conflictText(k)))),
      h("p", { class: "discret" },
        "Tant qu'un conflit n'est pas résolu, la donnée saisie est conservée. Il se tranche depuis l'accueil."));
  }
  $("rapport").showModal();
}

refresh().catch((err) => {
  $("accueil").replaceChildren(h("p", { class: "erreur" }, err.message));
});
