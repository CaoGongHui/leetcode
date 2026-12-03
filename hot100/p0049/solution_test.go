package p0049

import "testing"

func TestGroupAnagrams(t *testing.T) {
	cases := []struct {
		name string
		strs []string
		want int
	}{
		{name: "example1", strs: []string{"eat", "tea", "tan", "ate", "nat", "bat"}, want: 3},
		{name: "empty_string", strs: []string{""}, want: 1},
		{name: "single", strs: []string{"a"}, want: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := groupAnagrams(tc.strs)
			if len(got) != tc.want {
				t.Fatalf("want %d groups, got %d: %v", tc.want, len(got), got)
			}
		})
	}
}
