package textengine_test

import (
	"slices"
	"testing"

	"github.com/nikonor/nrog/internal/textengine"
)

func TestUniversalWrapper(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		text     string
		width    int
		expected []string
	}{
		{"words", "Вы падаете в яму", 10, []string{"Вы падаете", "в яму"}},
		{"long word", "aaaaaaaaaa", 4, []string{"aaaa", "aaaa", "aa"}},
		{"cjk", "日本語", 4, []string{"日本", "語"}},
		{"zwj family", "a👨‍👩‍👧‍👦b", 3, []string{"a👨‍👩‍👧‍👦", "b"}},
		{"combining", "e\u0301x", 1, []string{"e\u0301", "x"}},
		{"exact fit", "ab cd", 5, []string{"ab cd"}},
		{"double space", "ab  cd", 3, []string{"ab", "cd"}},
		{"newline", "a\nbb", 5, []string{"a", "bb"}},
		{"empty", "", 5, []string{""}},
		{"wide grapheme", "日本", 1, []string{"日", "本"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := textengine.UniversalWrapper{}.Wrap(tc.text, tc.width)
			if !slices.Equal(got, tc.expected) {
				t.Fatalf("Wrap(%q, %d) = %q, want %q", tc.text, tc.width, got, tc.expected)
			}
		})
	}
}
