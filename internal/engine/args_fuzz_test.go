package engine

import (
	"reflect"
	"testing"
	"unicode/utf8"
)

func FuzzCommandArgsRoundTrip(f *testing.F) {
	f.Add("-skill", "4", "path with spaces/EVITERNITY II.wad")
	f.Add("", "it's", `quote "and" \backslash\`)
	f.Add("-warp", "1", "1")
	f.Add("a\tb\nc", "plain_token-1.0", `trail\`)

	f.Fuzz(func(t *testing.T, a, b, c string) {
		_, _ = SplitCommandArgs(a)
		if !utf8.ValidString(a) || !utf8.ValidString(b) || !utf8.ValidString(c) {
			return
		}
		want := []string{a, b, c}
		joined := JoinCommandArgs(want)
		got, err := SplitCommandArgs(joined)
		if err != nil {
			t.Fatalf("SplitCommandArgs(JoinCommandArgs(%q)) error: %v (joined=%q)", want, err, joined)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("round-trip mismatch:\n  want: %q\n  join: %q\n  got:  %q", want, joined, got)
		}
	})
}
