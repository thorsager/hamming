package hamming

import (
	"testing"
)

func TestSimhashDistance(t *testing.T) {
	testCases := []struct {
		name        string
		a, b        string
		wantZero    bool // True if we expect a distance of 0
		maxDistance int  // The maximum expected distance for similar strings
	}{
		{
			name:     "Identical strings",
			a:        "The quick brown fox jumps over the lazy dog",
			b:        "The quick brown fox jumps over the lazy dog",
			wantZero: true,
		},
		{
			name:        "One word changed",
			a:           "The quick brown fox jumps over the lazy dog",
			b:           "The quick brown fox jumps over the lazy cat", // dog -> cat
			wantZero:    false,
			maxDistance: 10, // Expect a small distance
		},
		{
			name:        "Completely different short strings",
			a:           "hello world",
			b:           "goodbye mars",
			wantZero:    false,
			maxDistance: 64, // No constraint, just checking it runs
		},
		{
			name:        "One string is a subset of the other",
			a:           "this is a test sentence",
			b:           "this is a test",
			wantZero:    false,
			maxDistance: 15, // Expect a small-ish distance
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			dist, err := StringDistance(tc.a, tc.b)
			if err != nil {
				t.Fatalf("SimhashDistance() returned an unexpected error: %v", err)
			}

			if tc.wantZero {
				if dist != 0 {
					t.Errorf("Expected distance to be 0 for identical strings, but got %d", dist)
				}
			} else {
				if dist == 0 {
					t.Errorf("Expected distance to be non-zero for different strings, but got 0")
				}
			}

			if tc.maxDistance > 0 && dist > tc.maxDistance {
				t.Errorf("Expected distance to be at most %d, but got %d", tc.maxDistance, dist)
			}

			// Log the distance for observation
			t.Logf("Distance between '%s' and '%s' is %d", tc.a, tc.b, dist)
		})
	}
}
