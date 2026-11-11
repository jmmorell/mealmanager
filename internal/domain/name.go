package domain

import (
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// NameKey returns the form under which two names count as the same: lower
// case, without accents, and with single spaces. Ingredient names are unique by
// it, and searches by name match against it.
func NameKey(name string) string {
	stripAccents := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	key, _, err := transform.String(stripAccents, name)
	if err != nil {
		// The transformers only fail on invalid input sizes, which strings cannot have.
		key = name
	}
	return strings.Join(strings.Fields(strings.ToLower(key)), " ")
}
