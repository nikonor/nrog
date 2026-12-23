package console_test

import (
	"testing"

	"github.com/nikonor/nrog/internal/client/console"
)

func TestCameraY(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name                 string
		playerY, mapH, viewH int
		expected             int
	}{
		{"centered", 10, 21, 15, 3},
		{"top clamp", 0, 21, 15, 0},
		{"bottom clamp", 20, 21, 15, 6},
		{"map smaller than view", 5, 10, 15, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := console.CameraY(tc.playerY, tc.mapH, tc.viewH); got != tc.expected {
				t.Fatalf("CameraY(%d,%d,%d) = %d, want %d",
					tc.playerY, tc.mapH, tc.viewH, got, tc.expected)
			}
		})
	}
}
