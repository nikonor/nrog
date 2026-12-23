package console_test

import (
	"testing"

	"github.com/nikonor/nrog/internal/client/console"
)

func TestComputeLayout(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name            string
		w, h            int
		expectedStub    bool
		expectedMapH    int
		expectedStatusY int
		expectedLogY    int
		expectedLogH    int
	}{
		{"exact", 80, 24, false, 15, 15, 16, 8},
		{"taller", 80, 25, false, 15, 15, 16, 9},
		{"much taller", 80, 40, false, 15, 15, 16, 24},
		{"narrow", 79, 24, true, 0, 0, 0, 0},
		{"short", 80, 23, true, 0, 0, 0, 0},
		{"both small", 79, 23, true, 0, 0, 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := console.ComputeLayout(tc.w, tc.h)
			if got.Stub != tc.expectedStub {
				t.Fatalf("Stub = %v, want %v", got.Stub, tc.expectedStub)
			}
			if got.Stub {
				return
			}
			if got.MapH != tc.expectedMapH || got.StatusY != tc.expectedStatusY ||
				got.LogY != tc.expectedLogY || got.LogH != tc.expectedLogH {
				t.Fatalf("layout = %+v, want mapH=%d statusY=%d logY=%d logH=%d",
					got, tc.expectedMapH, tc.expectedStatusY, tc.expectedLogY, tc.expectedLogH)
			}
		})
	}
}

func TestHeadlessScreen(t *testing.T) {
	t.Parallel()
	s := console.NewHeadlessScreen(80, 24, []console.Key{{Kind: console.KeyRune, Rune: 'q'}})
	s.SetCell(0, 0, '@', console.Style{})
	if got := s.Cells()[0][0].Ch; got != '@' {
		t.Fatalf("cell(0,0) = %q, want @", got)
	}
	if k := s.Poll(); k.Kind != console.KeyRune || k.Rune != 'q' {
		t.Fatalf("Poll = %+v, want rune q", k)
	}
	if k := s.Poll(); k.Kind != console.KeyEOF {
		t.Fatalf("Poll after script = %+v, want EOF", k)
	}
}

func TestHeadlessScreenResize(t *testing.T) {
	t.Parallel()
	s := console.NewHeadlessScreen(80, 24, nil)
	s.SetSize(80, 30)
	w, h := s.Size()
	if w != 80 || h != 30 {
		t.Fatalf("Size = %d×%d, want 80×30", w, h)
	}
	if k := s.Poll(); k.Kind != console.KeyResize {
		t.Fatalf("Poll after SetSize = %+v, want Resize", k)
	}
	if rows := len(s.Cells()); rows != 30 {
		t.Fatalf("buffer rows = %d, want 30", rows)
	}
}
