package p0011

import "testing"

func TestMaxArea(t *testing.T) {
	cases := []struct {
		name   string
		height []int
		want   int
	}{
		{name: "example1", height: []int{1, 8, 6, 2, 5, 4, 8, 3, 7}, want: 49},
		{name: "example2", height: []int{1, 1}, want: 1},
		{name: "zeros", height: []int{0, 0}, want: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := maxArea(tc.height); got != tc.want {
				t.Fatalf("want %d, got %d", tc.want, got)
			}
		})
	}
}
