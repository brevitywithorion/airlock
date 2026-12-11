package config

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// varRef matches ${NAME} with no default. FuzzExpand treats a match as a name that must be set.
var varRef = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

// expandRef matches ${NAME} and ${NAME:-default}. Group 2 is ":-" plus the default,
// empty when there is no default. The default ends at the next }.
var expandRef = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)(:-([^}]*))?\}`)

// Expand replaces each ${NAME} in s with its value from lookup.
// ${NAME:-default} uses default when NAME is unset or empty. An unset
// ${NAME} with no default is an error, which names every such variable once,
// in the order they first appear. The default may be empty and ends at the next }.
func Expand(s string, lookup func(string) (string, bool)) (string, error) {
	var missing []string
	out := expandRef.ReplaceAllStringFunc(s, func(ref string) string {
		body := ref[2 : len(ref)-1]
		name, def, hasDefault := strings.Cut(body, ":-")
		v, ok := lookup(name)
		if hasDefault && (!ok || v == "") {
			return def
		}
		if !ok && !slices.Contains(missing, name) {
			missing = append(missing, name)
		}
		return v
	})
	switch len(missing) {
	case 0:
	case 1:
		return "", fmt.Errorf("variable %s is not set", missing[0])
	default:
		return "", fmt.Errorf("variables %s are not set", strings.Join(missing, ", "))
	}
	return out, nil
}
