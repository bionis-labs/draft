package transform

type Scope string

const (
	ScopeText      Scope = "text"
	ScopeLines     Scope = "lines"
	ScopeCaretLine Scope = "caretlines"
	ScopeNone      Scope = "none"
)

type Effect string

const (
	EffectReplace Effect = "replace"
	EffectInsert  Effect = "insert"
	EffectCopy    Effect = "copy"
	EffectReport  Effect = "report"
)

type Format struct {
	ID          string
	Label       string
	Keywords    string
	Description string
	Scope       Scope
	Effect      Effect
}

var catalog = []Format{
	{"format-json", "Format JSON", "pretty print indent", "Indents JSON with two spaces and keeps the key order.", ScopeText, EffectReplace},
	{"minify-json", "Minify JSON", "compact compress", "Removes every space and line break.", ScopeText, EffectReplace},
	{"sort-lines", "Sort lines", "order alphabetical", "Alphabetical, ignoring case and accents.", ScopeLines, EffectReplace},
	{"dedupe-lines", "Remove duplicate lines", "unique dedupe", "Keeps the first of every repeated line.", ScopeLines, EffectReplace},
	{"trim-trailing", "Trim trailing spaces", "whitespace clean", "Strips spaces and tabs at the end of each line.", ScopeLines, EffectReplace},
	{"uppercase", "Uppercase", "capitals caps", "Every letter to capitals.", ScopeText, EffectReplace},
	{"lowercase", "Lowercase", "small", "Every letter to small letters.", ScopeText, EffectReplace},
	{"code-fence", "Wrap in code fence", "markdown backticks code block", "Adds a fence, with json when the text parses as JSON.", ScopeText, EffectReplace},
	{"toggle-checklist", "Toggle checklist on lines", "todo checkbox task", "Cycles each line: plain, unchecked, checked.", ScopeCaretLine, EffectReplace},
	{"insert-date", "Insert today's date", "now day", "Writes the date as 2026-11-26 at the caret.", ScopeNone, EffectInsert},
	{"insert-id", "Insert a unique ID", "uuid guid random id", "A time-ordered UUID at the caret.", ScopeNone, EffectInsert},
	{"count", "Count words", "characters lines length", "Words, characters and lines.", ScopeText, EffectReport},
	{"copy-markdown", "Copy as markdown", "clipboard export", "Copies the text with its first line as a heading.", ScopeText, EffectCopy},
}
