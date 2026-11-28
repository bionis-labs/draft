package domain

import "strings"

var accentFolds = strings.NewReplacer(
	"á", "a", "à", "a", "ä", "a", "â", "a", "ã", "a",
	"é", "e", "è", "e", "ë", "e", "ê", "e",
	"í", "i", "ì", "i", "ï", "i", "î", "i",
	"ó", "o", "ò", "o", "ö", "o", "ô", "o", "õ", "o",
	"ú", "u", "ù", "u", "ü", "u", "û", "u",
	"ñ", "n", "ç", "c",
)

func Fold(text string) string {
	return accentFolds.Replace(strings.ToLower(text))
}

func (p Page) Matches(query string) bool {
	words := strings.Fields(Fold(query))
	if len(words) == 0 {
		return true
	}
	haystack := Fold(p.Title() + "\n" + p.body.text + "\n" + p.file.String())
	for _, word := range words {
		if !strings.Contains(haystack, word) {
			return false
		}
	}
	return true
}
