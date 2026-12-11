package audit

import (
	"reflect"
	"testing"
)

func TestRedact(t *testing.T) {
	keys := []string{"password", "token"}
	tests := []struct {
		name string
		args map[string]any
		keys []string
		want map[string]any
	}{
		{
			name: "flat",
			args: map[string]any{"user": "ada", "password": "hunter2", "port": 5432.0},
			keys: keys,
			want: map[string]any{"user": "ada", "password": redacted, "port": 5432.0},
		},
		{
			name: "nested maps",
			args: map[string]any{"db": map[string]any{"host": "h", "auth": map[string]any{"token": "t", "kind": "bearer"}}},
			keys: keys,
			want: map[string]any{"db": map[string]any{"host": "h", "auth": map[string]any{"token": redacted, "kind": "bearer"}}},
		},
		{
			name: "maps inside slices",
			args: map[string]any{"accounts": []any{
				map[string]any{"name": "a", "password": "p1"},
				"plain",
				[]any{map[string]any{"token": "t2"}},
			}},
			keys: keys,
			want: map[string]any{"accounts": []any{
				map[string]any{"name": "a", "password": redacted},
				"plain",
				[]any{map[string]any{"token": redacted}},
			}},
		},
		{
			name: "typed slice of maps",
			args: map[string]any{"rows": []map[string]any{{"token": "t", "id": 1.0}, nil}},
			keys: keys,
			want: map[string]any{"rows": []map[string]any{{"token": redacted, "id": 1.0}, nil}},
		},
		{
			name: "mixed case keys",
			args: map[string]any{"Password": "a", "PASSWORD": "b", "Token": "c", "passwords": "kept"},
			keys: keys,
			want: map[string]any{"Password": redacted, "PASSWORD": redacted, "Token": redacted, "passwords": "kept"},
		},
		{
			name: "mixed case key list",
			args: map[string]any{"api_key": "k"},
			keys: []string{"API_Key"},
			want: map[string]any{"api_key": redacted},
		},
		{
			name: "matching key holding a map",
			args: map[string]any{"token": map[string]any{"value": "t", "expires": "soon"}},
			keys: keys,
			want: map[string]any{"token": redacted},
		},
		{
			name: "matching key holding a slice or nil",
			args: map[string]any{"password": []any{"a", "b"}, "token": nil},
			keys: keys,
			want: map[string]any{"password": redacted, "token": redacted},
		},
		{
			name: "empty key list",
			args: map[string]any{"password": "hunter2", "nested": map[string]any{"token": "t"}},
			keys: nil,
			want: map[string]any{"password": "hunter2", "nested": map[string]any{"token": "t"}},
		},
		{
			name: "empty map",
			args: map[string]any{},
			keys: keys,
			want: map[string]any{},
		},
		{
			name: "nil map",
			args: nil,
			keys: keys,
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := deepCopyForTest(tt.args)
			got := Redact(tt.args, tt.keys)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Redact = %#v, want %#v", got, tt.want)
			}
			if !reflect.DeepEqual(tt.args, before) {
				t.Errorf("Redact changed its input: %#v, was %#v", tt.args, before)
			}
		})
	}
}

func TestRedactReturnsACopy(t *testing.T) {
	inner := map[string]any{"name": "x"}
	list := []any{"a"}
	args := map[string]any{"inner": inner, "list": list}
	got := Redact(args, nil)
	got["inner"].(map[string]any)["name"] = "changed"
	got["list"].([]any)[0] = "changed"
	if inner["name"] != "x" || list[0] != "a" {
		t.Fatalf("the copy shares memory with the input: inner %v, list %v", inner, list)
	}
}

// deepCopyForTest copies the maps and slices Redact walks, independently of Redact.
func deepCopyForTest(v map[string]any) map[string]any {
	if v == nil {
		return nil
	}
	out := make(map[string]any, len(v))
	for k, e := range v {
		out[k] = copyValueForTest(e)
	}
	return out
}

func copyValueForTest(v any) any {
	switch v := v.(type) {
	case map[string]any:
		return deepCopyForTest(v)
	case []any:
		out := make([]any, len(v))
		for i, e := range v {
			out[i] = copyValueForTest(e)
		}
		return out
	case []map[string]any:
		out := make([]map[string]any, len(v))
		for i, e := range v {
			out[i] = deepCopyForTest(e)
		}
		return out
	default:
		return v
	}
}
