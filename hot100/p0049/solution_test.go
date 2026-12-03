package p0049

import (
	"reflect"
	"sort"
	"strings"
	"testing"
)

func TestGroupAnagrams(t *testing.T) {
	cases := []struct {
		name string
		strs []string
		want [][]string
	}{
		{name: "example1", strs: []string{"eat", "tea", "tan", "ate", "nat", "bat"}, want: [][]string{{"eat", "tea", "ate"}, {"tan", "nat"}, {"bat"}}},
		{name: "empty_string", strs: []string{""}, want: [][]string{{""}}},
		{name: "single", strs: []string{"a"}, want: [][]string{{"a"}}},
		{name: "duplicate", strs: []string{"a", "a", "b"}, want: [][]string{{"a", "a"}, {"b"}}},
		{name: "empty_input", strs: []string{}, want: [][]string{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := groupAnagrams(tc.strs)
			got = normalizeGroups(got)
			want := normalizeGroups(tc.want)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("want %v, got %v", want, got)
			}
		})
	}
}

func normalizeGroups(groups [][]string) [][]string {
	normalized := make([][]string, len(groups))
	for i, group := range groups {
		normalized[i] = append([]string(nil), group...)
		sort.Strings(normalized[i])
	}
	sort.Slice(normalized, func(i, j int) bool {
		return strings.Join(normalized[i], "\x00") < strings.Join(normalized[j], "\x00")
	})
	return normalized
}
