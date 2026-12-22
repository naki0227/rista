import { spawn } from "node:child_process";

// Run a check that must end: after SECONDS it fails, and tells where in the code it was, also when it was in a
// loop. Without this a check that hangs takes the time of the whole job and says nothing.
// Usage: node scripts/limited.mjs SECONDS SCRIPT [argument...]
const [seconds, ...script] = process.argv.slice(2);
if (!(Number(seconds) > 0) || script.length === 0) throw new Error("usage: node scripts/limited.mjs SECONDS SCRIPT [argument...]");

// The debugger of Node, on a free port of this machine only, can stop a loop and name its place.
const child = spawn(process.execPath, ["--inspect=127.0.0.1:0", ...script], { stdio: ["inherit", "inherit", "pipe"] });
let address = null;
child.stderr.setEncoding("utf8").on("data", (text) => {
  address ??= text.match(/ws:\/\/127\.0\.0\.1:\S+/)?.[0] ?? null;
  process.stderr.write(text);
});
const ended = new Promise((done) => child.on("close", (code) => done(code ?? 1)));

// place asks the debugger where the script is. A script that only waits is never paused: then there is no place.
function place() {
  return new Promise((done) => {
    setTimeout(() => done("it waits, and runs nothing"), 5000);
    const socket = new WebSocket(address);
    const files = new Map(); // the debugger names the scripts first, then the frames by their numbers
    socket.onerror = () => done("the debugger did not answer");
    socket.onopen = () => ["Debugger.enable", "Debugger.pause"].forEach((method, i) => socket.send(JSON.stringify({ id: i + 1, method })));
    socket.onmessage = ({ data }) => {
      const { method, params } = JSON.parse(data);
      if (method === "Debugger.scriptParsed") files.set(params.scriptId, params.url);
      if (method !== "Debugger.paused") return;
      done(params.callFrames.map((f) => `${f.functionName || "(anonymous)"} ${files.get(f.location.scriptId)}:${f.location.lineNumber + 1}:${f.location.columnNumber + 1}`).join("\n  "));
    };
  });
}

const late = await Promise.race([ended.then(() => false), new Promise((done) => setTimeout(done, Number(seconds) * 1000, true))]);
if (late) {
  console.error(`${script.join(" ")} did not end in ${seconds} s. It was at:\n  ${await place()}`);
  child.kill("SIGKILL");
}
const code = await ended;
process.exit(late ? 1 : code);
