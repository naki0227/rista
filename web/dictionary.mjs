// The 辞書 panel: the dictionary of a language pack, dist/packs/<id>.json,
// which tools/packgen writes from packs/<id>.tsv at build time. Every value
// of the data is set with textContent, never as markup, and only an https
// source becomes a link (packs.mjs sourceLink).
import { ADOPTIONS, ATTESTATIONS, cell, historicalForm, sourceLink } from "./packs.mjs";

const cache = new Map();

// loadDictionary fetches the dictionary of a pack once.
export function loadDictionary(id) {
  if (!cache.has(id)) {
    const url = new URL(`./packs/${encodeURIComponent(id)}.json`, import.meta.url);
    const got = fetch(url).then((response) => {
      if (!response.ok) throw new Error(`辞書を取得できません (HTTP ${response.status})`);
      return response.json();
    });
    got.catch(() => cache.delete(id));
    cache.set(id, got);
  }
  return cache.get(id);
}

function td(text, className) {
  const node = document.createElement("td");
  node.textContent = text;
  if (className) node.className = className;
  return node;
}

function formCell(row) {
  const node = td("", "form");
  const form = node.appendChild(document.createElement("span"));
  form.className = "runic";
  form.lang = "non-Runr";
  form.textContent = cell(row.form);
  if (row.translit && row.translit !== "-" && row.translit !== row.form) {
    const translit = node.appendChild(document.createElement("span"));
    translit.className = "translit";
    translit.textContent = row.translit;
  }
  return node;
}

function attestationCell(row) {
  const node = td("", "attestation");
  const known = ATTESTATIONS[row.attestation];
  const badge = node.appendChild(document.createElement("span"));
  badge.className = `badge ${known ? row.attestation : "unknown"}`;
  badge.textContent = known ? `${known.mark} ${known.text}` : cell(row.attestation);
  badge.title = row.attestation ?? "";
  return node;
}

function sourceCell(row) {
  const node = td("", "source");
  const href = sourceLink(row);
  if (href) {
    const a = node.appendChild(document.createElement("a"));
    a.href = href;
    a.rel = "noopener noreferrer";
    a.target = "_blank";
    a.textContent = href;
  } else {
    node.textContent = cell(row.source);
  }
  return node;
}

// renderDictionary fills table (with a thead) and caption from a dictionary.
export function renderDictionary(table, caption, dict) {
  caption.textContent = `${cell(dict.title_ja)} — ${dict.rows.length} 語${dict.status === "draft" ? "（試案。綴りは採用されていません）" : ""}`;
  const body = document.createElement("tbody");
  for (const row of dict.rows) {
    const tr = body.appendChild(document.createElement("tr"));
    tr.append(
      formCell(row),
      td(cell(row.meaning), "meaning"),
      td(cell(row.modern_is)),
      td(historicalForm(row), "historical"),
      td(cell(row.original_meaning)),
      td(cell(row.period)),
      attestationCell(row),
      sourceCell(row),
      td(ADOPTIONS[row.adoption] ?? cell(row.adoption), `adoption ${ADOPTIONS[row.adoption] ? row.adoption : ""}`.trim()),
    );
  }
  table.tBodies[0]?.remove();
  table.append(body);
}
