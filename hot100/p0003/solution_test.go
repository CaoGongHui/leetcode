package p0003

import "testing"

func TestLengthOfLongestSubstring(t *testing.T) {
	cases := []struct {
		name string
		s    string
		want int
	}{
		{name: "example1", s: "abcabcbb", want: 3},
		{name: "example2", s: "bbbbb", want: 1},
		{name: "example3", s: "pwwkew", want: 3},
		{name: "empty", s: "", want: 0},
		{name: "single", s: "a", want: 1},
		{name: "abba_left_monotonic", s: "abba", want: 2},
		{name: "with_spaces_and_symbols", s: "a b!a", want: 4},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := lengthOfLongestSubstring(tc.s); got != tc.want {
				t.Fatalf("s=%q: want %d, got %d", tc.s, tc.want, got)
			}
		})
	}
}
