package transform

import (
	"encoding/json/jsontext"
	"errors"
	"strconv"
	"strings"

	"github.com/bionis-labs/draft/domain"
)

func formatJSON(text string) (string, error) {
	value := jsontext.Value(text)
	if err := value.Indent(jsontext.WithIndent("  ")); err != nil {
		return "", jsonError(text, err)
	}
	return strings.TrimSpace(string(value)), nil
}

func minifyJSON(text string) (string, error) {
	value := jsontext.Value(text)
	if err := value.Compact(); err != nil {
		return "", jsonError(text, err)
	}
	return strings.TrimSpace(string(value)), nil
}

func isJSON(text string) bool {
	return strings.TrimSpace(text) != "" && jsontext.Value(text).IsValid()
}

func jsonError(text string, err error) error {
	reason := "is not valid JSON"
	if syntax, ok := errors.AsType[*jsontext.SyntacticError](err); ok {
		line, column := position(text, int(syntax.ByteOffset))
		reason = "is not valid JSON near line " + strconv.Itoa(line) + ", column " + strconv.Itoa(column)
	}
	return domain.NewValidationError("text", reason)
}

func position(text string, offset int) (line, column int) {
	offset = min(max(offset, 0), len(text))
	before := text[:offset]
	line = strings.Count(before, "\n") + 1
	column = offset - strings.LastIndex(before, "\n")
	return line, column
}
