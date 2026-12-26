package sub

import (
	"slices"
	"testing"
)

func TestRankedOrder(t *testing.T) {
	tags := []string{"slow", "", "unknown", "fast", "fast", "similar"}
	scores := map[string]int{"slow": 67, "fast": 94, "similar": 99}
	if got := rankedOrder(tags, scores); !slices.Equal(got, []int{3, 1, 2, 4, 5, 0}) {
		t.Fatal(got)
	}
	if got := rankedOrder(tags, nil); !slices.Equal(got, []int{0, 1, 2, 3, 4, 5}) {
		t.Fatal(got)
	}
}
