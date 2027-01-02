package transformers

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/johnkerl/miller/v6/pkg/mlrval"
)

func TestFindAsofMatch(t *testing.T) {
	numbers := []string{"1", "4", "5", "5", "7"}
	allEqual := []string{"3", "3", "3"}
	dates := []string{"2023-01-01", "2023-01-03", "2023-01-03"}
	mixed := []string{"1", "4", "abc", "xyz"}

	const none = -1
	cases := []struct {
		name      string
		lefts     []string
		right     string
		strict    bool
		tolerance string
		backward  int // Expected index into lefts
		forward   int
		nearest   int
	}{
		{"no left records", nil, "3", false, "", none, none, none},
		{"before the first", numbers, "0", false, "", none, 0, 0},
		{"at the first", numbers, "1", false, "", 0, 0, 0},
		{"between", numbers, "2", false, "", 0, 1, 0},
		{"last of duplicates", numbers, "5", false, "", 3, 3, 3},
		{"last of duplicates when not equal", numbers, "4.9", false, "", 1, 3, 3},
		{"tie goes backward", numbers, "6", false, "", 3, 4, 3},
		{"at the last", numbers, "7", false, "", 4, 4, 4},
		{"after the last", numbers, "8", false, "", 4, none, 4},
		{"int equals float", numbers, "4.0", false, "", 1, 1, 1},

		{"all equal", allEqual, "3", false, "", 2, 2, 2},
		{"strict all equal", allEqual, "3", true, "", none, none, none},
		{"strict at the first", numbers, "1", true, "", none, 1, 1},
		{"strict at duplicates", numbers, "5", true, "", 1, 4, 1},
		{"strict at the last", numbers, "7", true, "", 3, none, 3},

		{"at the tolerance", numbers, "2", false, "1", 0, none, 0},
		{"beyond the tolerance", numbers, "2.5", false, "1", none, none, none},
		{"zero tolerance", numbers, "4", false, "0", 1, 1, 1},
		{"zero tolerance and no equal", numbers, "3", false, "0", none, none, none},
		{"strict with tolerance", numbers, "5", true, "1", 1, none, 1},

		{"strings", dates, "2023-01-02", false, "", 0, 2, none},
		{"strings with tolerance", dates, "2023-01-01", false, "1", none, none, none},
		{"number among strings", mixed, "9", false, "", 1, none, 1},
		{"string among numbers", mixed, "aaa", false, "", none, 2, none},

		// These are large enough that they are not distinct as floats
		{"large ints", []string{"1700000000000000001", "1700000000000000004"}, "1700000000000000003",
			false, "1", none, 1, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lefts := make([]*asofLeftRecord, len(tc.lefts))
			for i, left := range tc.lefts {
				lefts[i] = &asofLeftRecord{key: mlrval.FromInferredType(left)}
			}
			var tolerance *mlrval.Mlrval
			if tc.tolerance != "" {
				tolerance = mlrval.FromInferredType(tc.tolerance)
			}
			for direction, want := range map[string]int{
				asofDirectionBackward: tc.backward,
				asofDirectionForward:  tc.forward,
				asofDirectionNearest:  tc.nearest,
			} {
				match := findAsofMatch(lefts, mlrval.FromInferredType(tc.right), direction, tc.strict, tolerance)
				got := none
				if match != nil {
					got = slices.Index(lefts, match)
				}
				assert.Equal(t, want, got, direction)
			}
		})
	}
}
