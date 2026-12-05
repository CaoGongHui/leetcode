package p0015

import (
	"reflect"
	"sort"
	"testing"
)

func TestThreeSum(t *testing.T) {
	cases := []struct {
		name string
		nums []int
		want [][]int
	}{
		{name: "example1", nums: []int{-1, 0, 1, 2, -1, -4}, want: [][]int{{-1, -1, 2}, {-1, 0, 1}}},
		{name: "example2", nums: []int{0, 1, 1}, want: [][]int{}},
		{name: "example3", nums: []int{0, 0, 0}, want: [][]int{{0, 0, 0}}},
		{name: "all_zeros", nums: []int{0, 0, 0, 0}, want: [][]int{{0, 0, 0}}},
		{name: "duplicate_pairs", nums: []int{-2, 0, 0, 2, 2}, want: [][]int{{-2, 0, 2}}},
		{name: "too_short", nums: []int{1, -1}, want: [][]int{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := append([]int(nil), tc.nums...)
			got := normalizeTriplets(threeSum(in))
			want := normalizeTriplets(tc.want)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("nums=%v: want %v, got %v", tc.nums, want, got)
			}
		})
	}
}

func normalizeTriplets(triplets [][]int) [][]int {
	normalized := make([][]int, len(triplets))
	for i, tri := range triplets {
		normalized[i] = append([]int(nil), tri...)
		sort.Ints(normalized[i])
	}
	sort.Slice(normalized, func(i, j int) bool {
		for k := 0; k < len(normalized[i]) && k < len(normalized[j]); k++ {
			if normalized[i][k] != normalized[j][k] {
				return normalized[i][k] < normalized[j][k]
			}
		}
		return len(normalized[i]) < len(normalized[j])
	})
	return normalized
}
