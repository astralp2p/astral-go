package user

import (
	"fmt"
	"slices"
	"strings"
)

// ParsePowers splits list, a comma-separated list of power words (PowerRole), and returns the words sorted, the
// canonical order. It refuses a word that is no power and a power named twice. The empty list holds no power.
func ParsePowers(list string) ([]string, error) {
	if list == "" {
		return nil, nil
	}

	words := strings.Split(list, ",")
	slices.Sort(words)
	for i, w := range words {
		if _, ok := PowerRole(w); !ok {
			return nil, fmt.Errorf("%q is not a power", w)
		}
		if i > 0 && w == words[i-1] {
			return nil, fmt.Errorf("power %q named twice", w)
		}
	}
	return words, nil
}
