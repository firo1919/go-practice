package main

import "testing"

func TestNumberOfIslands(t *testing.T) {
	tests := []struct {
		name string
		grid [][]rune
		want int
	}{
		{
			"empty grid",
			[][]rune{},
			0,
		},
		{
			"single land",
			[][]rune{{'1'}},
			1,
		},
		{
			"single water",
			[][]rune{{'0'}},
			0,
		},
		{
			"all water",
			[][]rune{
				{'0', '0', '0'},
				{'0', '0', '0'},
			},
			0,
		},
		{
			"all land",
			[][]rune{
				{'1', '1'},
				{'1', '1'},
			},
			1,
		},
		{
			"one large island",
			[][]rune{
				{'1', '1', '1', '1', '0'},
				{'1', '1', '0', '1', '0'},
				{'1', '1', '0', '0', '0'},
				{'0', '0', '0', '0', '0'},
			},
			1,
		},
		{
			"three islands",
			[][]rune{
				{'1', '1', '0', '0', '0'},
				{'1', '1', '0', '0', '0'},
				{'0', '0', '1', '0', '0'},
				{'0', '0', '0', '1', '1'},
			},
			3,
		},
		{
			"diagonal only not connected",
			[][]rune{
				{'1', '0', '1'},
				{'0', '1', '0'},
				{'1', '0', '1'},
			},
			5,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := numberOfIslands(tc.grid)

			if tc.want != got {
				t.Errorf("numberOfIslands() = %v, want %v", got, tc.want)
			}
		})
	}
}
