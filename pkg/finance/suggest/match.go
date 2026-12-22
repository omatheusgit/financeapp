// Package suggest guesses the category of a new entry from how the user filed entries with
// the same description before. Read-only, no table.
package suggest

import (
	"strings"
	"unicode"
)

// Entry is one past transaction.
type Entry struct {
	Comment    string
	CategoryId int64
	Time       int64 // unix seconds
	AccountId  int64
	Amount     int64 // centavos
}

// minLetters is the shortest description worth matching.
const minLetters = 3

// normalize keeps lower case letters only, with single spaces.
func normalize(text string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) }), " ")
}

// startsWithWords reports whether text begins with the whole words of prefix.
func startsWithWords(text, prefix string) bool {
	return len([]rune(prefix)) >= minLetters && (text == prefix || strings.HasPrefix(text, prefix+" "))
}

// Match returns the category most used for this description among the entries whose
// category is allowed. Entries with the same description win; without any, entries where one
// description begins with the words of the other do ("padaria" and "padaria do ze"). Ties go
// to the category used most recently.
func Match(comment string, entries []Entry, allowed map[int64]bool) (int64, bool) {
	wanted := normalize(comment)
	if len([]rune(wanted)) < minLetters {
		return 0, false
	}

	type score struct {
		count int
		last  int64
	}

	exact, partial := map[int64]*score{}, map[int64]*score{}

	for _, e := range entries {
		if !allowed[e.CategoryId] {
			continue
		}

		name := normalize(e.Comment)

		var target map[int64]*score

		switch {
		case name == wanted:
			target = exact
		case startsWithWords(name, wanted) || startsWithWords(wanted, name):
			target = partial
		default:
			continue
		}

		s := target[e.CategoryId]
		if s == nil {
			s = &score{}
			target[e.CategoryId] = s
		}

		s.count++
		s.last = max(s.last, e.Time)
	}

	scores := exact
	if len(scores) == 0 {
		scores = partial
	}

	var best int64
	var bestScore score

	for id, s := range scores {
		if s.count > bestScore.count || (s.count == bestScore.count && (s.last > bestScore.last || (s.last == bestScore.last && id < best))) {
			best, bestScore = id, *s
		}
	}

	return best, best != 0
}
