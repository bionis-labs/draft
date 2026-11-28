export type TokenKind = "plain" | "prop" | "str" | "num" | "kw" | "op" | "com" | "fn" | "type" | "var";

export interface Span {
  kind: TokenKind;
  text: string;
}

export const LANGUAGES = ["json", "go", "javascript", "shell", "python", "yaml", "plain"] as const;

export type Language = (typeof LANGUAGES)[number];

export const HIGHLIGHT_LIMIT = 80000;

type Rule = readonly [Exclude<TokenKind, "plain">, RegExp];

const double = /"(?:\\.|[^"\\\n])*"/;
const single = /'(?:\\.|[^'\\\n])*'/;
const backtick = /`[^`]*`/;
const number = /\b0x[0-9a-fA-F]+\b|\b\d[\d_]*(?:\.\d+)?(?:[eE][+-]?\d+)?\b/;
const slash = /\/\/[^\n]*/;
const block = /\/\*[\s\S]*?\*\//;
const hash = /#[^\n]*/;
const call = /\b[A-Za-z_]\w*(?=\()/;
const capital = /\b[A-Z]\w*\b/;

function words(list: string): RegExp {
  return new RegExp(`\\b(?:${list})\\b`);
}

interface Lexer {
  rules: readonly Rule[];
  combined: RegExp;
}

function lexer(rules: readonly Rule[]): Lexer {
  return { rules, combined: new RegExp(rules.map(([, pattern]) => `(${pattern.source})`).join("|"), "gm") };
}

const LEXERS: Record<Language, Lexer> = {
  json: lexer([
    ["prop", /"(?:\\.|[^"\\\n])*"(?=\s*:)/],
    ["str", double],
    ["num", number],
    ["kw", words("true|false|null")],
    ["op", /[{}[\],:]/],
  ]),
  go: lexer([
    ["com", slash],
    ["com", block],
    ["str", double],
    ["str", backtick],
    ["str", single],
    ["num", number],
    ["kw", words("break|default|func|interface|select|case|defer|go|map|struct|chan|else|goto|package|switch|const|fallthrough|if|range|type|continue|for|import|return|var|nil|true|false")],
    ["fn", call],
    ["type", capital],
  ]),
  javascript: lexer([
    ["com", slash],
    ["com", block],
    ["str", double],
    ["str", single],
    ["str", backtick],
    ["num", number],
    ["kw", words("const|let|var|function|return|if|else|for|while|switch|case|break|continue|new|class|extends|import|from|export|default|async|await|try|catch|finally|throw|typeof|instanceof|in|of|this|null|undefined|true|false")],
    ["fn", call],
    ["type", capital],
  ]),
  shell: lexer([
    ["com", hash],
    ["str", double],
    ["str", single],
    ["var", /\$\{[^}\n]*\}|\$\(|\$[A-Za-z_]\w*|\$[0-9?#@*!]/],
    ["kw", words("if|then|else|elif|fi|for|do|done|while|case|esac|function|export|alias|setopt|eval|local|return|in|source")],
    ["num", number],
    ["op", /(?<=\s)-{1,2}[A-Za-z][\w-]*|[|&;<>]+/],
  ]),
  python: lexer([
    ["com", hash],
    ["str", /"""[\s\S]*?"""|'''[\s\S]*?'''/],
    ["str", double],
    ["str", single],
    ["fn", /@[A-Za-z_][\w.]*/],
    ["kw", words("def|class|return|if|elif|else|for|while|in|not|and|or|is|import|from|as|with|try|except|finally|raise|yield|lambda|pass|break|continue|None|True|False|async|await|global")],
    ["num", number],
    ["fn", call],
    ["type", capital],
  ]),
  yaml: lexer([
    ["com", hash],
    ["prop", /^[ \t]*(?:-[ \t]+)?[A-Za-z_][\w.\-/]*(?=[ \t]*:(?:[ \t]|$))/],
    ["str", double],
    ["str", single],
    ["num", number],
    ["kw", words("true|false|null|yes|no")],
    ["type", /[&*][A-Za-z_][\w-]*/],
    ["op", /^[ \t]*-(?=[ \t])|[[\]{},]/],
  ]),
  plain: lexer([
    ["com", slash],
    ["com", hash],
    ["str", double],
    ["str", single],
    ["num", number],
  ]),
};

export function isLanguage(value: string): value is Language {
  return (LANGUAGES as readonly string[]).includes(value);
}

export function tokenize(text: string, language: string): Span[] {
  if (text === "") return [];
  if (text.length > HIGHLIGHT_LIMIT) return [{ kind: "plain", text }];
  const { rules, combined } = LEXERS[isLanguage(language) ? language : "plain"];
  const spans: Span[] = [];
  let last = 0;
  combined.lastIndex = 0;
  for (let match = combined.exec(text); match !== null; match = combined.exec(text)) {
    if (match[0] === "") {
      combined.lastIndex += 1;
      continue;
    }
    if (match.index > last) spans.push({ kind: "plain", text: text.slice(last, match.index) });
    const group = match.findIndex((part, index) => index > 0 && part !== undefined);
    spans.push({ kind: rules[group - 1][0], text: match[0] });
    last = match.index + match[0].length;
  }
  if (last < text.length) spans.push({ kind: "plain", text: text.slice(last) });
  return spans;
}

const ESCAPES: Record<string, string> = { "&": "&amp;", "<": "&lt;", ">": "&gt;" };

export function escapeHtml(text: string): string {
  return text.replace(/[&<>]/g, (char) => ESCAPES[char]);
}

export function toHtml(spans: readonly Span[]): string {
  return spans
    .map((span) => (span.kind === "plain" ? escapeHtml(span.text) : `<span class="t-${span.kind}">${escapeHtml(span.text)}</span>`))
    .join("");
}

const NAMES: Record<Language, string> = {
  json: "JSON",
  go: "Go",
  javascript: "JavaScript",
  shell: "Shell",
  python: "Python",
  yaml: "YAML",
  plain: "Code",
};

export function languageName(language: string): string {
  return isLanguage(language) ? NAMES[language] : NAMES.plain;
}
