import { createServer } from "node:http";
import { readFile } from "node:fs/promises";
import { extname, resolve, sep } from "node:path";

// serveDist serves the files of a built DIST (an absolute path) on 127.0.0.1 for the browser checks
// (scripts/check-page-browser.mjs, scripts/check-debug-browser.mjs). Paths outside DIST are 404.
// It resolves to {origin, close()}.
const types = { ".html": "text/html", ".mjs": "text/javascript", ".js": "text/javascript", ".css": "text/css",
  ".json": "application/json", ".wasm": "application/wasm" };
export async function serveDist(dist) {
  const server = createServer(async (request, response) => {
    // Some browsers ask for an icon, and a 404 of it would be an error in their console.
    if (request.url === "/favicon.ico") return response.writeHead(204).end();
    const path = resolve(dist, "." + decodeURIComponent(new URL(request.url, "http://x").pathname).replace(/\/$/, "/index.html"));
    try {
      if (!path.startsWith(dist + sep)) throw new Error("outside");
      const body = await readFile(path);
      response.writeHead(200, { "content-type": types[extname(path)] ?? "application/octet-stream" });
      response.end(body);
    } catch {
      response.writeHead(404).end();
    }
  });
  await new Promise((done) => server.listen(0, "127.0.0.1", done));
  return { origin: `http://127.0.0.1:${server.address().port}`, close: () => server.close() };
}
