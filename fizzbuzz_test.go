package main

import (
	"slices"
	"testing"
)

func TestFizzbuzz(t *testing.T) {
	tests := []struct {
		name    string
		n       int
		want    []string
		wantErr bool
	}{
		{"one", 1, []string{"1"}, false},
		{"up to five", 5, []string{"1", "2", "Fizz", "4", "Buzz"}, false},
		{
			"includes fizzbuzz",
			15,
			[]string{"1", "2", "Fizz", "4", "Buzz", "Fizz", "7", "8", "Fizz", "Buzz", "11", "Fizz", "13", "14", "FizzBuzz"},
			false,
		},
		{"zero", 0, nil, true},
		{"negative", -3, nil, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fizzbuzz(tc.n)

			if (err != nil) != tc.wantErr {
				t.Fatalf("fizzbuzz(%d) error = %v, wantErr %v", tc.n, err, tc.wantErr)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("fizzbuzz(%d) = %v, want %v", tc.n, got, tc.want)
			}
		})
	}
}
