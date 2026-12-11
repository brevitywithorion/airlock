package audit

import "strings"

// redacted replaces the value of a key that Redact matches.
const redacted = "[redacted]"

// Redact returns a deep copy of args with the values of matching keys replaced by "[redacted]".
// Keys match without regard to case, in nested maps and slices at any depth, and a matching
// key's value is replaced whatever its type. args itself is never changed, and nil gives nil.
func Redact(args map[string]any, keys []string) map[string]any {
	if args == nil {
		return nil
	}
	match := make(map[string]bool, len(keys))
	for _, k := range keys {
		match[strings.ToLower(k)] = true
	}
	return redactMap(args, match)
}

func redactMap(m map[string]any, match map[string]bool) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		if match[strings.ToLower(k)] {
			out[k] = redacted
			continue
		}
		out[k] = redactValue(v, match)
	}
	return out
}

func redactValue(v any, match map[string]bool) any {
	switch v := v.(type) {
	case map[string]any:
		if v == nil {
			return v
		}
		return redactMap(v, match)
	case []any:
		if v == nil {
			return v
		}
		out := make([]any, len(v))
		for i, e := range v {
			out[i] = redactValue(e, match)
		}
		return out
	case []map[string]any:
		if v == nil {
			return v
		}
		out := make([]map[string]any, len(v))
		for i, e := range v {
			if e != nil {
				e = redactMap(e, match)
			}
			out[i] = e
		}
		return out
	default:
		return v
	}
}
