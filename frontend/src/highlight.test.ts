import assert from "node:assert/strict";
import { test } from "node:test";
import { escapeHtml, HIGHLIGHT_LIMIT, languageName, LANGUAGES, tokenize, toHtml, type TokenKind } from "./highlight.ts";

const samples: Record<string, string> = {
  json: '{\n  "name": "draft", "count": 12.5e3, "ok": true, "none": null, "list": [1, 2]\n}\n',
  go: 'package main\n\n// run it\nfunc Main(x int) Thing {\n\ts := `raw` + "a\\"b" + \'c\'\n\treturn fmt.Sprint(0x1F, nil)\n}\n/* block */\n',
  javascript: 'const a = async (x) => { /* c */ return new Map(`t`, "s", 1_000, undefined); };\n// end\n',
  shell: '#!/bin/sh\nexport PATH=$HOME/bin:${PATH}\nif [ -f x ]; then ls -la | grep $(whoami) && echo \'hi\'; fi\n',
  python: '@app.route("/")\ndef main(self):\n    """doc\nstring"""\n    return None  # done\nclass Thing: pass\n',
  yaml: '# top\nname: draft\nlist:\n  - one: "1"\n  - &anchor yes\n  - [a, b]\nref: *anchor\n',
  plain: '// slash\n# hash\n"dq" \'sq\' 42\nrest\n',
};

const kinds = (text: string, language: string, only: TokenKind): string[] =>
  tokenize(text, language)
    .filter((span) => span.kind === only)
    .map((span) => span.text);

test("every language rebuilds the exact text from its spans", () => {
  for (const language of LANGUAGES) {
    const text = samples[language];
    assert.equal(tokenize(text, language).map((span) => span.text).join(""), text, language);
  }
});

test("empty text has no spans and an unknown language falls back to the generic lexer", () => {
  assert.deepEqual(tokenize("", "go"), []);
  assert.deepEqual(kinds("// x", "klingon", "com"), ["// x"]);
});

test("json marks keys, strings, numbers, keywords and punctuation", () => {
  assert.deepEqual(kinds(samples.json, "json", "prop"), ['"name"', '"count"', '"ok"', '"none"', '"list"']);
  assert.deepEqual(kinds(samples.json, "json", "str"), ['"draft"']);
  assert.deepEqual(kinds(samples.json, "json", "num"), ["12.5e3", "1", "2"]);
  assert.deepEqual(kinds(samples.json, "json", "kw"), ["true", "null"]);
  assert.ok(kinds(samples.json, "json", "op").includes("{"));
});

test("go marks comments, strings, numbers, keywords, calls and types", () => {
  assert.deepEqual(kinds(samples.go, "go", "com"), ["// run it", "/* block */"]);
  assert.deepEqual(kinds(samples.go, "go", "str"), ["`raw`", '"a\\"b"', "'c'"]);
  assert.deepEqual(kinds(samples.go, "go", "num"), ["0x1F"]);
  assert.deepEqual(kinds(samples.go, "go", "kw"), ["package", "func", "return", "nil"]);
  assert.deepEqual(kinds(samples.go, "go", "fn"), ["Main", "Sprint"]);
  assert.deepEqual(kinds(samples.go, "go", "type"), ["Thing"]);
});

test("javascript marks keywords, template strings and numbers with separators", () => {
  assert.deepEqual(kinds(samples.javascript, "javascript", "kw"), ["const", "async", "return", "new", "undefined"]);
  assert.deepEqual(kinds(samples.javascript, "javascript", "str"), ["`t`", '"s"']);
  assert.deepEqual(kinds(samples.javascript, "javascript", "num"), ["1_000"]);
  assert.deepEqual(kinds(samples.javascript, "javascript", "com"), ["/* c */", "// end"]);
  assert.deepEqual(kinds(samples.javascript, "javascript", "fn"), ["Map"]);
});

test("shell marks variables, flags, operators, keywords and comments", () => {
  assert.deepEqual(kinds(samples.shell, "shell", "var"), ["$HOME", "${PATH}", "$("]);
  assert.deepEqual(kinds(samples.shell, "shell", "kw"), ["export", "if", "then", "fi"]);
  assert.ok(kinds(samples.shell, "shell", "op").includes("-la"));
  assert.ok(kinds(samples.shell, "shell", "op").includes("&&"));
  assert.deepEqual(kinds(samples.shell, "shell", "com"), ["#!/bin/sh"]);
});

test("python marks decorators, triple quoted strings, keywords and trailing comments", () => {
  assert.deepEqual(kinds(samples.python, "python", "fn"), ["@app.route", "main"]);
  assert.deepEqual(kinds(samples.python, "python", "str").slice(-1), ['"""doc\nstring"""']);
  assert.deepEqual(kinds(samples.python, "python", "kw"), ["def", "return", "None", "class", "pass"]);
  assert.deepEqual(kinds(samples.python, "python", "com"), ["# done"]);
  assert.deepEqual(kinds(samples.python, "python", "type"), ["Thing"]);
});

test("yaml marks keys, strings, anchors, keywords and list dashes", () => {
  assert.deepEqual(kinds(samples.yaml, "yaml", "prop"), ["name", "list", "  - one", "ref"]);
  assert.deepEqual(kinds(samples.yaml, "yaml", "str"), ['"1"']);
  assert.deepEqual(kinds(samples.yaml, "yaml", "type"), ["&anchor", "*anchor"]);
  assert.deepEqual(kinds(samples.yaml, "yaml", "kw"), ["yes"]);
  assert.deepEqual(kinds(samples.yaml, "yaml", "com"), ["# top"]);
});

test("the generic lexer only knows comments, strings and numbers", () => {
  assert.deepEqual(kinds(samples.plain, "plain", "com"), ["// slash", "# hash"]);
  assert.deepEqual(kinds(samples.plain, "plain", "str"), ['"dq"', "'sq'"]);
  assert.deepEqual(kinds(samples.plain, "plain", "num"), ["42"]);
});

test("a very large page stays one plain span", () => {
  const huge = "x".repeat(HIGHLIGHT_LIMIT + 1);
  assert.deepEqual(tokenize(huge, "go"), [{ kind: "plain", text: huge }]);
  assert.ok(tokenize("x".repeat(HIGHLIGHT_LIMIT), "go").length >= 1);
});

test("html escapes markup in plain and highlighted text", () => {
  assert.equal(escapeHtml("<a & b>"), "&lt;a &amp; b&gt;");
  assert.equal(toHtml(tokenize('"<b>" x < 1', "go")), '<span class="t-str">"&lt;b&gt;"</span> x &lt; <span class="t-num">1</span>');
});

test("language names read the way the strip shows them", () => {
  assert.deepEqual(
    ["json", "go", "javascript", "shell", "python", "yaml", "plain", "other"].map(languageName),
    ["JSON", "Go", "JavaScript", "Shell", "Python", "YAML", "Code", "Code"],
  );
});
