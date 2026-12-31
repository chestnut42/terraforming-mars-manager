package storage

import (
	"testing"

	"gotest.tools/v3/assert"
)

func TestEloResults_place(t *testing.T) {
	t.Parallel()

	type result struct {
		Place int64
		Tie   bool
	}
	pair := func(left, right string, leftScore float64) EloResultsPair {
		return EloResultsPair{LeftPlayerId: left, RightPlayerId: right, LeftPlayerScore: leftScore}
	}

	for _, tt := range []struct {
		name  string
		pairs []EloResultsPair
		want  map[string]result
	}{
		{
			name:  "no ties",
			pairs: []EloResultsPair{pair("a", "b", 0), pair("a", "c", 1), pair("b", "c", 1)},
			want:  map[string]result{"a": {Place: 2}, "b": {Place: 1}, "c": {Place: 3}},
		},
		{
			name:  "tie for the first place",
			pairs: []EloResultsPair{pair("a", "b", 0.5), pair("a", "c", 1), pair("b", "c", 1)},
			want:  map[string]result{"a": {Place: 1, Tie: true}, "b": {Place: 1, Tie: true}, "c": {Place: 3}},
		},
		{
			name:  "tie for the last place",
			pairs: []EloResultsPair{pair("a", "b", 0), pair("a", "c", 0.5), pair("b", "c", 1)},
			want:  map[string]result{"a": {Place: 2, Tie: true}, "b": {Place: 1}, "c": {Place: 2, Tie: true}},
		},
		{
			name:  "unknown player",
			pairs: []EloResultsPair{pair("a", "b", 1)},
			want:  map[string]result{"c": {}},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			results := EloResults{Pairs: tt.pairs}
			for playerId, want := range tt.want {
				place, tie := results.place(playerId)
				assert.Equal(t, want, result{Place: place, Tie: tie}, playerId)
			}
		})
	}
}
