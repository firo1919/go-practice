package main

import (
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
)

func normalizeGroups(groups [][]string) [][]string {
	res := make([][]string, len(groups))
	for i, g := range groups {
		cp := slices.Clone(g)
		sort.Strings(cp)
		res[i] = cp
	}
	sort.Slice(res, func(i, j int) bool {
		return strings.Join(res[i], ",") < strings.Join(res[j], ",")
	})
	return res
}

func TestGroupAnagrams(t *testing.T) {
	tests := []struct {
		name string
		strs []string
		want [][]string
	}{
		{
			"classic example",
			[]string{"eat", "tea", "tan", "ate", "nat", "bat"},
			[][]string{{"bat"}, {"nat", "tan"}, {"ate", "eat", "tea"}},
		},
		{
			"empty slice",
			[]string{},
			[][]string{},
		},
		{
			"single empty string",
			[]string{""},
			[][]string{{""}},
		},
		{
			"single word",
			[]string{"a"},
			[][]string{{"a"}},
		},
		{
			"all anagrams",
			[]string{"abc", "bca", "cab"},
			[][]string{{"abc", "bca", "cab"}},
		},
		{
			"no anagrams",
			[]string{"abc", "def", "ghi"},
			[][]string{{"abc"}, {"def"}, {"ghi"}},
		},
		{
			"duplicate words",
			[]string{"ab", "ba", "ab"},
			[][]string{{"ab", "ab", "ba"}},
		},
		{
			"different lengths same letters",
			[]string{"a", "aa", "aaa"},
			[][]string{{"a"}, {"aa"}, {"aaa"}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := groupAnagrams(tc.strs)

			if !reflect.DeepEqual(normalizeGroups(got), normalizeGroups(tc.want)) {
				t.Errorf("groupAnagrams(%v) = %v, want %v", tc.strs, got, tc.want)
			}
		})
	}
}
