// The language packs of the page (docs/adr/0016-language-packs.md, 決定 8).
// Everything here is plain logic without the DOM, so scripts/check-page.mjs
// tests it in Node; app.mjs and dictionary.mjs draw it.

export const DEFAULT_PACK = "latin";

// packLabel is the text of a pack in the selector; a draft is marked 試案.
export function packLabel(pack) {
  return pack.draft ? `${pack.id}（試案）` : pack.id;
}

// switchPack converts the editor text to another pack. convert is
// rista.convert. It returns {pack, text, note} on success, and {pack: from,
// text, error} with the text unchanged when the conversion is refused, so
// the page keeps the old pack. Blank text has nothing to convert.
export function switchPack(convert, text, from, to) {
  if (from === to) return { pack: to, text, note: "" };
  if (text.trim() === "") return { pack: to, text, note: `${to} に切り替えました` };
  const got = convert(text, from, to);
  if (got.error !== undefined || typeof got.text !== "string") {
    return { pack: from, text, error: `${to} に変換できません — ${got.error ?? "結果がありません"}（${from} のままです）` };
  }
  return { pack: to, text: got.text, note: `${to} に変換しました（レイアウトを整え直しました）` };
}

// exampleIn returns an example, which is written in latin, in pack:
// {text} or {error}.
export function exampleIn(convert, latin, pack) {
  if (pack === DEFAULT_PACK) return { text: latin };
  const got = convert(latin, DEFAULT_PACK, pack);
  if (got.error !== undefined || typeof got.text !== "string") {
    return { error: `例を ${pack} に変換できません — ${got.error ?? "結果がありません"}` };
  }
  return { text: got.text };
}

// included reports whether a dictionary row's spelling is the one the
// pack reads: adopted rows, and candidate rows of a draft pack (the rule
// of tools/packgen, packdata.Pack.Included).
export function included(dict, row) {
  return row.adoption === "adopted" || (row.adoption === "candidate" && dict.status === "draft");
}

// spelling returns the form of a meaning (such as "IF") in a dictionary,
// or undefined.
export function spelling(dict, meaning) {
  return dict?.rows?.find((row) => row.meaning === meaning && included(dict, row))?.form;
}

const escapeRegExp = (s) => s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

// headerPattern matches a statement that heads a block in the magic
// circle (IF, ELSE, FOR) in the spellings of a dictionary; latin without one.
export function headerPattern(dict) {
  const words = ["IF", "ELSE", "FOR"].map((m) => spelling(dict, m) ?? m);
  return new RegExp(`^\\s*(${words.map(escapeRegExp).join("|")})(?![\\p{L}\\p{N}_])`, "u");
}

export const ATTESTATIONS = {
  attested: { text: "史料あり", mark: "✓" },
  reconstructed: { text: "再建形", mark: "*" },
  coined: { text: "新造", mark: "+" },
};

export const ADOPTIONS = { adopted: "採用", candidate: "候補", rejected: "不採用", pending: "未定" };

// cell is how a column shows: "-" does not apply, "" is not filled in yet.
export function cell(value) {
  if (value === "-") return "—";
  if (value === "" || value === undefined || value === null) return "未記入";
  return String(value);
}

// historicalForm marks a reconstructed form with *, unless the value
// already marks one itself, such as "skila < *skulōną" (an attested word
// from a reconstructed one): then the star stays where the data puts it.
export function historicalForm(row) {
  const text = cell(row.historical);
  if (row.attestation !== "reconstructed" || row.historical === "-" || !row.historical) return text;
  return text.includes("*") ? text : `*${text}`;
}

// The form of a linkable source, the same as sourceURLPattern and
// dotSegment of internal/lexicon/packdata (dict.go): canonical ASCII https
// with a lower-case host, no user or port, and a path. The cases of
// internal/lexicon/packdata/testdata/source-urls.tsv test both.
const pchar = "[A-Za-z0-9._~!$&()*+,;=:@/-]|%[0-9A-Fa-f]{2}";
const qchar = "[A-Za-z0-9._~!$&()*+,;=:@/?-]|%[0-9A-Fa-f]{2}";
const sourceURLPattern = new RegExp("^https://(?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\\.)*[a-z](?:[a-z0-9-]*[a-z0-9])?" +
  `/(?:${pchar})*(?:\\?(?:${qchar})+)?(?:#(?:${qchar})+)?$`);
const dotSegment = /\/(?:\.|%2e){1,2}(?:[/?#]|$)/i;

// sourceLink returns the URL to link for a row, or null. tools/packgen puts
// a linkable source in source_url; the page checks it again with the same
// rule, and that the browser keeps it as it is.
export function sourceLink(row) {
  const href = row.source_url;
  if (typeof href !== "string" || href !== row.source) return null;
  if (!sourceURLPattern.test(href) || dotSegment.test(href.slice("https://".length))) return null;
  try {
    const url = new URL(href);
    return url.protocol === "https:" && url.username === "" && url.password === "" && url.href === href ? href : null;
  } catch {
    return null;
  }
}
