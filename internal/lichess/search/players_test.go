package search

import (
	"strings"
	"testing"
)

func TestIntersectPlayers(t *testing.T) {
	players := intersectPlayers([]string{"mekadh", "Roland9"}, []string{"Mekadh", "Other"})
	if got, want := strings.Join(players, ","), "Mekadh"; got != want {
		t.Fatalf("intersectPlayers() = %q, want %q", got, want)
	}
}
