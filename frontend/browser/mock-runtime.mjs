import { readFileSync } from "node:fs";
import { createServer } from "node:http";
import { extname, join } from "node:path";

const root = join(import.meta.dirname, "..");
const dist = join(root, "dist");
const bindings = readFileSync(join(root, "bindings/github.com/bionis-labs/draft/drivers/desktop/pages.ts"), "utf8");
const names = new Map([...bindings.matchAll(/export function (\w+)\([^)]*\)[^{]*\{\s*return \$Call\.ByID\((\d+)/g)].map((found) => [Number(found[2]), found[1]]));

const types = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml" };

const formats = [
  { id: "upper", label: "Uppercase", keywords: "upper case", description: "Make the text capitals", scope: "text", effect: "replace" },
  { id: "bullet", label: "Bullet lines", keywords: "bullet", description: "Prefix the caret lines", scope: "caretlines", effect: "replace" },
];

const transform = {
  upper: (text) => text.toUpperCase(),
  bullet: (text) => text.replace(/^/gm, "- "),
};

export function startMock(options) {
  const { themes = [], more = [], ...initial } = options;
  const state = { pages: [{ id: "p1", syntax: "plain", look: "", pinned: false, file: "", link: "", unsaved: false, ...initial }], edits: [], calls: [], look: "obsidian", themes, summon: { center: "Alt+D", slab: "Alt+Shift+D" }, login: false };
  state.pages.push(...more.map((entry) => ({ syntax: "plain", look: "", pinned: false, file: "", link: "", unsaved: false, ...entry })));
  const page = () => state.pages[0];
  const summary = (entry) => ({ id: entry.id, title: entry.body.split("\n")[0] ?? "", pinned: entry.pinned, look: entry.look, syntax: entry.syntax, preview: entry.body.slice(0, 80), file: entry.file, link: entry.link });
  const answers = {
    DefaultLook: () => state.look,
    Formats: () => formats,
    List: () => state.pages.map(summary),
    Read: (id) => {
      const entry = state.pages.find((candidate) => candidate.id === id) ?? page();
      return { ...entry, title: summary(entry).title };
    },
    Edit: (id, body) => {
      page().body = body;
      state.edits.push(body);
      return { ...page(), title: summary(page()).title };
    },
    DetectLanguage: () => "go",
    RunFormat: (id, text) => ({ text: transform[id](text), note: "" }),
    SetDimmed: () => false,
    MovePage: (id, step) => {
      const at = state.pages.findIndex((entry) => entry.id === id);
      const [moved] = state.pages.splice(at, 1);
      state.pages.splice(at + step, 0, moved);
      state.calls.push(["MovePage", id, step]);
      return state.pages.map(summary);
    },
    SummonShortcuts: () => state.summon,
    SetSummonShortcut: (which, shortcut) => {
      state.summon = { ...state.summon, [which]: shortcut };
      return state.summon;
    },
    ResetSummonShortcuts: () => {
      state.summon = { center: "Alt+D", slab: "Alt+Shift+D" };
      return state.summon;
    },
    LaunchAtLogin: () => state.login,
    SetLaunchAtLogin: (on) => {
      state.login = on;
      return on;
    },
    Themes: () => ({ themes: state.themes, problems: [] }),
    SetLook: (id, look) => {
      page().look = look;
      return summary(page());
    },
    SetSyntax: (id, syntax) => {
      page().syntax = syntax;
      return summary(page());
    },
  };
  const server = createServer((request, response) => {
    if (request.method === "POST" && request.url === "/wails/runtime") {
      let body = "";
      request.on("data", (chunk) => (body += chunk));
      request.on("end", () => {
        const call = JSON.parse(body);
        state.calls.push(call.object);
        const method = names.get(call.args?.methodID);
        const answer = method !== undefined && answers[method] !== undefined ? answers[method](...(call.args.args ?? [])) : null;
        response.setHeader("Content-Type", "application/json");
        response.end(JSON.stringify(answer));
      });
      return;
    }
    const path = request.url === "/" ? "/index.html" : (request.url ?? "").split("?")[0];
    try {
      const file = readFileSync(join(dist, path));
      response.setHeader("Content-Type", types[extname(path)] ?? "application/octet-stream");
      response.end(file);
    } catch {
      response.statusCode = 404;
      response.end();
    }
  });
  return new Promise((resolve) => server.listen(0, "127.0.0.1", () => resolve({ state, url: `http://127.0.0.1:${server.address().port}/`, close: () => server.close() })));
}
