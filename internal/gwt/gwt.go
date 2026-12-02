package gwt

import (
	"regexp"
	"strings"
)

const (
	given = "given"
	when  = "when"
	then  = "then"
)

// DefaultPattern matches a comment text that starts with given, when or then.
const DefaultPattern = `^(given|when|then)\b`

var (
	leadingWord = regexp.MustCompile(DefaultPattern)
	separator   = regexp.MustCompile(`^\s*[,/]\s*`)
)

// Words returns the given, when and then words of a comment text that marker matches:
// the leading word and the words chained to it with "," or "/", in lower case.
// It returns nil if marker does not match or no word leads the text.
func Words(text string, marker *regexp.Regexp) []string {
	if !marker.MatchString(text) {
		return nil
	}

	var words []string

	rest := strings.ToLower(text)
	for {
		word := leadingWord.FindString(rest)
		if word == "" {
			return words
		}

		words = append(words, word)
		rest = rest[len(word):]

		sep := separator.FindString(rest)
		if sep == "" {
			return words
		}

		rest = rest[len(sep):]
	}
}

// InOrder reports whether words contain given, when and then in this order.
func InOrder(words []string) bool {
	order := []string{given, when, then}
	for _, w := range words {
		if len(order) > 0 && w == order[0] {
			order = order[1:]
		}
	}

	return len(order) == 0
}
